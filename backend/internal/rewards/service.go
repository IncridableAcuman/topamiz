// Package rewards handles the optional reward for returning a found item
// (D2, D3): the owner offers an amount, the finder accepts, counters or
// waives it; an agreed reward is paid through a provider (D4), the platform
// commission is deducted from it (D5) and the finder's share is held until a
// legal payout model exists (D6).
package rewards

import (
	"context"
	"errors"
	"log/slog"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/topamiz/topamiz/backend/internal/claims"
	"github.com/topamiz/topamiz/backend/internal/payments"
	"github.com/topamiz/topamiz/backend/internal/platform/audit"
	"github.com/topamiz/topamiz/backend/internal/platform/auth"
	"github.com/topamiz/topamiz/backend/internal/platform/database"
	"github.com/topamiz/topamiz/backend/internal/platform/database/sqlc"
	"github.com/topamiz/topamiz/backend/internal/platform/validate"
)

// Agreement statuses.
const (
	StatusNone        = "none" // no agreement yet (view only)
	StatusNegotiating = "negotiating"
	StatusAgreed      = "agreed"
	StatusPaid        = "paid"
	StatusFree        = "free"
	StatusCancelled   = "cancelled"
	StatusRefunded    = "refunded"
)

// Payment statuses and payout states.
const (
	PayPending         = "pending"
	PayPaid            = "paid"
	PayCancelled       = "cancelled"
	PayRefundRequested = "refund_requested"
	PayRefunded        = "refunded"

	PayoutNone      = "none"
	PayoutPending   = "pending_payout" // waiting for an approved payout model (D6)
	PayoutOnHold    = "on_hold"        // a dispute or refund request is open
	PayoutCancelled = "cancelled"
)

// Roles in an agreement.
const (
	RoleOwner    = "owner"  // the claimant: pays
	RoleFinder   = "finder" // receives
	RoleStaff    = "staff"
	RoleSystem   = "system"
	RoleProvider = "provider"
)

// Notification kinds.
const (
	KindOffered         = "reward.offered"
	KindAgreed          = "reward.agreed"
	KindWaived          = "reward.waived"
	KindCancelled       = "reward.cancelled"
	KindPaid            = "payment.paid"
	KindRefundRequested = "payment.refund_requested"
	KindRefunded        = "payment.refunded"
)

const (
	MinAmount     int64 = 1_000 * 100      // 1 000 so'm in tiyin
	MaxAmount     int64 = 50_000_000 * 100 // 50 mln so'm
	MaxRounds           = 10               // proposals per agreement
	MaxCommission       = 3000             // basis points an admin may set (30%)
)

// Commission is the platform's share of amount at bps basis points, rounded
// half up to a whole tiyin; the finder receives the rest (D5).
func Commission(amount int64, bps int) (commission, finder int64) {
	commission = (amount*int64(bps) + 5000) / 10000
	return commission, amount - commission
}

type Claims interface {
	Parties(ctx context.Context, id uuid.UUID) (claims.Parties, error)
	PartiesTx(ctx context.Context, q *sqlc.Queries, id uuid.UUID) (claims.Parties, error)
}

type Notifier interface {
	Create(ctx context.Context, q *sqlc.Queries, userID uuid.UUID, kind string, data any) error
}

type Config struct {
	AppBaseURL string
}

type Deps struct {
	Pool     *pgxpool.Pool
	Claims   Claims
	Notifier Notifier
	// Provider is nil while online payments are disabled.
	Provider payments.Provider
	Audit    *audit.Recorder
	Log      *slog.Logger
	Config   Config
	Now      func() time.Time
}

type Service struct {
	Deps
	q *sqlc.Queries
}

func NewService(d Deps) *Service {
	if d.Now == nil {
		d.Now = time.Now
	}
	return &Service{Deps: d, q: sqlc.New(d.Pool)}
}

// PaymentsEnabled reports whether a provider is configured.
func (s *Service) PaymentsEnabled() bool { return s.Provider != nil }

// access returns the claim and p's role in it; anyone else gets ErrNotFound.
func (s *Service) access(ctx context.Context, p auth.Principal, claimID uuid.UUID) (claims.Parties, string, error) {
	c, err := s.Claims.Parties(ctx, claimID)
	if errors.Is(err, claims.ErrNotFound) {
		return c, "", ErrNotFound
	}
	if err != nil {
		return c, "", err
	}
	switch p.UserID {
	case c.ClaimantID:
		return c, RoleOwner, nil
	case c.FinderID:
		return c, RoleFinder, nil
	}
	return c, "", ErrNotFound
}

func (s *Service) Get(ctx context.Context, p auth.Principal, claimID uuid.UUID) (View, error) {
	c, role, err := s.access(ctx, p, claimID)
	if err != nil {
		return View{}, err
	}
	return s.view(ctx, c, role)
}

// mutate locks (creating if needed) the agreement of an approved claim p
// takes part in and runs f in one transaction.
func (s *Service) mutate(ctx context.Context, p auth.Principal, claimID uuid.UUID, create bool,
	f func(q *sqlc.Queries, c claims.Parties, role string, a sqlc.RewardAgreement) error) (View, error) {
	c, role, err := s.access(ctx, p, claimID)
	if err != nil {
		return View{}, err
	}
	if c.Status != claims.Approved {
		return View{}, ErrNotApproved
	}
	err = database.WithTx(ctx, s.Pool, func(q *sqlc.Queries) error {
		if err := claims.LockApproved(ctx, q, c.ID); err != nil {
			return err
		}
		if create {
			if _, err := q.CreateAgreement(ctx, sqlc.CreateAgreementParams{ClaimID: c.ID, OwnerID: c.ClaimantID, FinderID: c.FinderID}); err != nil && !errors.Is(err, pgx.ErrNoRows) {
				return err
			}
		}
		cur, err := q.GetAgreementByClaim(ctx, c.ID)
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrWrongState
		}
		if err != nil {
			return err
		}
		a, err := q.GetAgreementForUpdate(ctx, cur.ID)
		if err != nil {
			return err
		}
		return f(q, c, role, a)
	})
	if err != nil {
		return View{}, err
	}
	return s.view(ctx, c, role)
}

func (s *Service) event(ctx context.Context, q *sqlc.Queries, agreementID uuid.UUID, role, kind string, amount *int64, note string) error {
	return q.InsertRewardEvent(ctx, sqlc.InsertRewardEventParams{AgreementID: agreementID, ActorRole: role, Kind: kind, Amount: amount, Note: optional(note)})
}

func (s *Service) notify(ctx context.Context, q *sqlc.Queries, to uuid.UUID, kind string, c claims.Parties, amount *int64) error {
	data := map[string]any{"claim_id": c.ID, "listing_title": c.ListingTitle}
	if amount != nil {
		data["amount"] = *amount
	}
	return s.Notifier.Create(ctx, q, to, kind, data)
}

func optional(s string) *string {
	if s = strings.TrimSpace(s); s == "" {
		return nil
	}
	return &s
}

func other(c claims.Parties, role string) uuid.UUID {
	if role == RoleOwner {
		return c.FinderID
	}
	return c.ClaimantID
}

func validNote(v *validate.V, note string) {
	v.Length("note", note, 0, 300)
	v.NoContact("note", note)
}

// ------------------------------------------------------------ negotiation

// Propose makes an offer (owner) or a counter-offer (finder).
func (s *Service) Propose(ctx context.Context, p auth.Principal, claimID uuid.UUID, amount int64, note string) (View, error) {
	v := validate.New()
	v.Check(amount >= MinAmount && amount <= MaxAmount, "amount", "Summa 1 000 so'mdan 50 000 000 so'mgacha bo'lishi kerak")
	v.Check(amount%100 == 0, "amount", "Summa butun so'mda bo'lishi kerak")
	validNote(v, note)
	if err := v.Err(); err != nil {
		return View{}, err
	}
	return s.mutate(ctx, p, claimID, true, func(q *sqlc.Queries, c claims.Parties, role string, a sqlc.RewardAgreement) error {
		switch a.Status {
		case StatusNegotiating:
			if role == RoleFinder && a.ProposedBy == nil {
				return ErrNotYourTurn // the owner opens the negotiation (D2)
			}
		case StatusCancelled:
			if role != RoleOwner {
				return ErrWrongState
			}
		default:
			return ErrWrongState
		}
		if a.Rounds >= MaxRounds {
			return ErrTooManyRounds
		}
		kind := "offered"
		if role == RoleFinder {
			kind = "countered"
		}
		a, err := q.UpdateAgreement(ctx, sqlc.UpdateAgreementParams{ID: a.ID, Status: StatusNegotiating, Amount: &amount, ProposedBy: &role, Rounds: a.Rounds + 1})
		if err != nil {
			return err
		}
		if err := s.event(ctx, q, a.ID, role, kind, &amount, note); err != nil {
			return err
		}
		if err := s.notify(ctx, q, other(c, role), KindOffered, c, &amount); err != nil {
			return err
		}
		return s.Audit.Record(ctx, q, audit.Entry{ActorID: audit.Ptr(p.UserID), Action: audit.RewardOffered, TargetType: "reward", TargetID: a.ID.String(),
			Metadata: map[string]any{"claim_id": c.ID, "amount": amount, "role": role}})
	})
}

// Accept agrees to the other side's current proposal. amount must equal it,
// so a proposal changed in the meantime is never accepted by mistake.
func (s *Service) Accept(ctx context.Context, p auth.Principal, claimID uuid.UUID, amount int64) (View, error) {
	return s.mutate(ctx, p, claimID, false, func(q *sqlc.Queries, c claims.Parties, role string, a sqlc.RewardAgreement) error {
		if a.Status != StatusNegotiating || a.ProposedBy == nil || a.Amount == nil {
			return ErrWrongState
		}
		if *a.ProposedBy == role {
			return ErrNotYourTurn
		}
		if *a.Amount != amount {
			return ErrChanged
		}
		bps, err := q.GetCommissionBps(ctx)
		if err != nil {
			return err
		}
		commission, finder := Commission(amount, int(bps))
		now := s.Now()
		a, err = q.UpdateAgreement(ctx, sqlc.UpdateAgreementParams{ID: a.ID, Status: StatusAgreed, Amount: a.Amount, ProposedBy: a.ProposedBy, Rounds: a.Rounds,
			CommissionBps: &bps, Commission: &commission, FinderAmount: &finder, AgreedAt: &now})
		if err != nil {
			return err
		}
		if err := s.event(ctx, q, a.ID, role, "agreed", &amount, ""); err != nil {
			return err
		}
		if err := s.notify(ctx, q, other(c, role), KindAgreed, c, &amount); err != nil {
			return err
		}
		return s.Audit.Record(ctx, q, audit.Entry{ActorID: audit.Ptr(p.UserID), Action: audit.RewardAgreed, TargetType: "reward", TargetID: a.ID.String(),
			Metadata: map[string]any{"claim_id": c.ID, "amount": amount, "commission_bps": bps, "commission": commission, "finder_amount": finder}})
	})
}

// cancelPending withdraws a payment nobody has paid yet. A Payme
// transaction still waiting on it can then no longer be performed.
func (s *Service) cancelPending(ctx context.Context, q *sqlc.Queries, a sqlc.RewardAgreement) error {
	pay, err := q.LivePaymentForAgreement(ctx, a.ID)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil
	}
	if err != nil {
		return err
	}
	if pay.Status != PayPending {
		return ErrWrongState // money was taken: only a refund can undo it
	}
	pay, err = q.GetPaymentForUpdate(ctx, pay.ID)
	if err != nil {
		return err
	}
	if _, err := q.SetPaymentStatus(ctx, sqlc.SetPaymentStatusParams{ID: pay.ID, Status: PayCancelled, PayoutStatus: PayoutNone}); err != nil {
		return err
	}
	return s.Audit.Record(ctx, q, audit.Entry{Action: audit.PaymentCancelled, TargetType: "payment", TargetID: pay.ID.String(),
		Metadata: map[string]any{"reason": "agreement_closed"}})
}

// Waive: the finder returns the item for free (D3).
func (s *Service) Waive(ctx context.Context, p auth.Principal, claimID uuid.UUID, note string) (View, error) {
	v := validate.New()
	validNote(v, note)
	if err := v.Err(); err != nil {
		return View{}, err
	}
	return s.mutate(ctx, p, claimID, true, func(q *sqlc.Queries, c claims.Parties, role string, a sqlc.RewardAgreement) error {
		if role != RoleFinder {
			return ErrNotFound
		}
		if a.Status != StatusNegotiating && a.Status != StatusAgreed && a.Status != StatusCancelled {
			return ErrWrongState
		}
		if err := s.cancelPending(ctx, q, a); err != nil {
			return err
		}
		a, err := q.SetAgreementStatus(ctx, sqlc.SetAgreementStatusParams{ID: a.ID, Status: StatusFree})
		if err != nil {
			return err
		}
		if err := s.event(ctx, q, a.ID, role, "waived", nil, note); err != nil {
			return err
		}
		if err := s.notify(ctx, q, c.ClaimantID, KindWaived, c, nil); err != nil {
			return err
		}
		return s.Audit.Record(ctx, q, audit.Entry{ActorID: audit.Ptr(p.UserID), Action: audit.RewardWaived, TargetType: "reward", TargetID: a.ID.String(),
			Metadata: map[string]any{"claim_id": c.ID}})
	})
}

// Cancel: the owner withdraws an unpaid offer or agreement.
func (s *Service) Cancel(ctx context.Context, p auth.Principal, claimID uuid.UUID) (View, error) {
	return s.mutate(ctx, p, claimID, false, func(q *sqlc.Queries, c claims.Parties, role string, a sqlc.RewardAgreement) error {
		if role != RoleOwner {
			return ErrNotFound
		}
		if a.Status != StatusNegotiating && a.Status != StatusAgreed {
			return ErrWrongState
		}
		if err := s.cancelPending(ctx, q, a); err != nil {
			return err
		}
		a, err := q.SetAgreementStatus(ctx, sqlc.SetAgreementStatusParams{ID: a.ID, Status: StatusCancelled})
		if err != nil {
			return err
		}
		if err := s.event(ctx, q, a.ID, role, "cancelled", nil, ""); err != nil {
			return err
		}
		if err := s.notify(ctx, q, c.FinderID, KindCancelled, c, nil); err != nil {
			return err
		}
		return s.Audit.Record(ctx, q, audit.Entry{ActorID: audit.Ptr(p.UserID), Action: audit.RewardCancelled, TargetType: "reward", TargetID: a.ID.String(),
			Metadata: map[string]any{"claim_id": c.ID}})
	})
}

// ---------------------------------------------------------------- paying

type PaymentStart struct {
	Payment     PaymentView `json:"payment"`
	CheckoutURL string      `json:"checkout_url"`
}

// Pay starts (or resumes) paying an agreed reward (owner). The payment is
// marked paid only by the provider's callback.
func (s *Service) Pay(ctx context.Context, p auth.Principal, claimID uuid.UUID, lang string) (PaymentStart, error) {
	if s.Provider == nil {
		return PaymentStart{}, ErrPaymentsDisabled
	}
	var pay sqlc.Payment
	var title string
	_, err := s.mutate(ctx, p, claimID, false, func(q *sqlc.Queries, c claims.Parties, role string, a sqlc.RewardAgreement) error {
		title = c.ListingTitle
		if role != RoleOwner {
			return ErrNotFound
		}
		if a.Status != StatusAgreed || a.Commission == nil || a.FinderAmount == nil {
			return ErrWrongState
		}
		live, err := q.LivePaymentForAgreement(ctx, a.ID)
		if err == nil {
			if live.Status != PayPending {
				return ErrWrongState
			}
			pay = live
			return nil
		}
		if !errors.Is(err, pgx.ErrNoRows) {
			return err
		}
		pay, err = q.CreatePayment(ctx, sqlc.CreatePaymentParams{AgreementID: a.ID, PayerID: a.OwnerID, PayeeID: a.FinderID, Provider: s.Provider.Name(),
			Amount: *a.Amount, Commission: *a.Commission, FinderAmount: *a.FinderAmount})
		var pg *pgconn.PgError
		if errors.As(err, &pg) && pg.Code == "23505" {
			return ErrWrongState
		}
		if err != nil {
			return err
		}
		if err := s.event(ctx, q, a.ID, role, "payment_started", a.Amount, ""); err != nil {
			return err
		}
		return s.Audit.Record(ctx, q, audit.Entry{ActorID: audit.Ptr(p.UserID), Action: audit.PaymentCreated, TargetType: "payment", TargetID: pay.ID.String(),
			Metadata: map[string]any{"claim_id": c.ID, "provider": pay.Provider, "amount": pay.Amount, "commission": pay.Commission}})
	})
	if err != nil {
		return PaymentStart{}, err
	}
	url, err := s.Provider.CheckoutURL(payments.Checkout{PaymentID: pay.ID, Amount: pay.Amount, ReturnURL: s.Config.AppBaseURL + "/payments/" + pay.ID.String(), Lang: lang})
	if err != nil {
		return PaymentStart{}, err
	}
	return PaymentStart{Payment: paymentView(pay, RolePayer, claimID, title), CheckoutURL: url}, nil
}

// ------------------------------------------------------------- commission

func (s *Service) CommissionBps(ctx context.Context) (int, error) {
	bps, err := s.q.GetCommissionBps(ctx)
	return int(bps), err
}

// SetCommissionBps changes the rate for future agreements (admin, audited).
func (s *Service) SetCommissionBps(ctx context.Context, p auth.Principal, bps int) (int, error) {
	v := validate.New()
	v.Check(bps >= 0 && bps <= MaxCommission, "bps", "Komissiya 0% dan 30% gacha bo'lishi kerak")
	if err := v.Err(); err != nil {
		return 0, err
	}
	err := database.WithTx(ctx, s.Pool, func(q *sqlc.Queries) error {
		before, err := q.GetCommissionBps(ctx)
		if err != nil {
			return err
		}
		if err := q.SetCommissionBps(ctx, int32(bps)); err != nil {
			return err
		}
		return s.Audit.Record(ctx, q, audit.Entry{ActorID: audit.Ptr(p.UserID), Action: audit.CommissionChanged, TargetType: "setting", TargetID: "reward.commission_bps",
			Metadata: map[string]any{"before": before, "after": bps}})
	})
	return bps, err
}

// AgreementStatus is the reward state of a claim (StatusNone without an
// agreement), read with q so callers can use it inside their transaction.
func (s *Service) AgreementStatus(ctx context.Context, q *sqlc.Queries, claimID uuid.UUID) (string, error) {
	if q == nil {
		q = s.q
	}
	a, err := q.GetAgreementByClaim(ctx, claimID)
	if errors.Is(err, pgx.ErrNoRows) {
		return StatusNone, nil
	}
	return a.Status, err
}

// Stats sums payments for the admin dashboard (amounts in tiyin).
type Stats struct {
	Paid            int   `json:"paid"`
	PaidAmount      int64 `json:"paid_amount"`
	Commission      int64 `json:"commission"`
	PendingPayout   int64 `json:"pending_payout"`
	RefundRequested int   `json:"refund_requested"`
}

func (s *Service) Stats(ctx context.Context) (Stats, error) {
	r, err := s.q.PaymentStats(ctx)
	return Stats{Paid: int(r.Paid), PaidAmount: r.PaidAmount, Commission: r.Commission, PendingPayout: r.PendingPayout, RefundRequested: int(r.RefundRequested)}, err
}
