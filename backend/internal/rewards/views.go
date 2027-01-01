package rewards

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/topamiz/topamiz/backend/internal/claims"
	"github.com/topamiz/topamiz/backend/internal/platform/auth"
	"github.com/topamiz/topamiz/backend/internal/platform/database/sqlc"
)

type Event struct {
	Kind      string    `json:"kind"`
	ActorRole string    `json:"actor_role"`
	Amount    *int64    `json:"amount"`
	Note      *string   `json:"note"`
	CreatedAt time.Time `json:"created_at"`
}

type Actions struct {
	Offer  bool `json:"offer"`
	Accept bool `json:"accept"`
	Waive  bool `json:"waive"`
	Cancel bool `json:"cancel"`
	Pay    bool `json:"pay"`
}

// View is one party's view of a claim's reward. Commission fields preview
// the current rate while negotiating and show the agreed snapshot after.
type View struct {
	ID              *uuid.UUID   `json:"id"`
	ClaimID         uuid.UUID    `json:"claim_id"`
	Role            string       `json:"role"`
	Status          string       `json:"status"`
	Amount          *int64       `json:"amount"`
	ProposedBy      *string      `json:"proposed_by"`
	Rounds          int          `json:"rounds"`
	MaxRounds       int          `json:"max_rounds"`
	CommissionBps   int          `json:"commission_bps"`
	Commission      *int64       `json:"commission"`
	FinderAmount    *int64       `json:"finder_amount"`
	AgreedAt        *time.Time   `json:"agreed_at"`
	Events          []Event      `json:"events"`
	Payment         *PaymentView `json:"payment"`
	Can             Actions      `json:"can"`
	PaymentsEnabled bool         `json:"payments_enabled"`
	PaymentsSandbox bool         `json:"payments_sandbox"`
	MinAmount       int64        `json:"min_amount"`
	MaxAmount       int64        `json:"max_amount"`
}

func (s *Service) view(ctx context.Context, c claims.Parties, role string) (View, error) {
	v := View{ClaimID: c.ID, Role: role, Status: StatusNone, MaxRounds: MaxRounds, Events: []Event{},
		PaymentsEnabled: s.PaymentsEnabled(), PaymentsSandbox: s.PaymentsEnabled() && s.Provider.Sandbox(), MinAmount: MinAmount, MaxAmount: MaxAmount}
	bps, err := s.q.GetCommissionBps(ctx)
	if err != nil {
		return v, err
	}
	v.CommissionBps = int(bps)
	approved := c.Status == claims.Approved
	a, err := s.q.GetAgreementByClaim(ctx, c.ID)
	if errors.Is(err, pgx.ErrNoRows) {
		v.Can = Actions{Offer: approved && role == RoleOwner, Waive: approved && role == RoleFinder}
		return v, nil
	}
	if err != nil {
		return v, err
	}
	v.ID, v.Status, v.Amount, v.ProposedBy, v.Rounds, v.AgreedAt = &a.ID, a.Status, a.Amount, a.ProposedBy, int(a.Rounds), a.AgreedAt
	if a.CommissionBps != nil {
		v.CommissionBps, v.Commission, v.FinderAmount = int(*a.CommissionBps), a.Commission, a.FinderAmount
	} else if a.Amount != nil {
		cm, f := Commission(*a.Amount, v.CommissionBps)
		v.Commission, v.FinderAmount = &cm, &f
	}
	evs, err := s.q.ListRewardEvents(ctx, a.ID)
	if err != nil {
		return v, err
	}
	for _, e := range evs {
		v.Events = append(v.Events, Event{Kind: e.Kind, ActorRole: e.ActorRole, Amount: e.Amount, Note: e.Note, CreatedAt: e.CreatedAt})
	}
	pays, err := s.q.ListPaymentsForAgreement(ctx, a.ID)
	if err != nil {
		return v, err
	}
	payRole := RolePayee
	if role == RoleOwner {
		payRole = RolePayer
	}
	if len(pays) > 0 {
		pv := paymentView(pays[0], payRole, c.ID, c.ListingTitle)
		v.Payment = &pv
	}
	if !approved {
		return v, nil
	}
	mine := a.ProposedBy != nil && *a.ProposedBy == role
	paid := v.Payment != nil && v.Payment.Status != PayPending && v.Payment.Status != PayCancelled
	switch a.Status {
	case StatusNegotiating:
		canPropose := a.Rounds < MaxRounds && (role == RoleOwner || a.ProposedBy != nil)
		v.Can = Actions{Offer: canPropose, Accept: a.ProposedBy != nil && !mine, Waive: role == RoleFinder, Cancel: role == RoleOwner}
	case StatusAgreed:
		v.Can = Actions{Pay: role == RoleOwner && s.PaymentsEnabled() && !paid, Waive: role == RoleFinder && !paid, Cancel: role == RoleOwner && !paid}
	case StatusCancelled:
		v.Can = Actions{Offer: role == RoleOwner && a.Rounds < MaxRounds, Waive: role == RoleFinder}
	}
	return v, nil
}

// Payment roles.
const (
	RolePayer = "payer"
	RolePayee = "payee"
)

type PaymentView struct {
	ID           uuid.UUID  `json:"id"`
	ClaimID      uuid.UUID  `json:"claim_id"`
	ListingTitle string     `json:"listing_title"`
	Role         string     `json:"role"` // payer | payee | staff
	Provider     string     `json:"provider"`
	Status       string     `json:"status"`
	Amount       int64      `json:"amount"`
	Commission   int64      `json:"commission"`
	FinderAmount int64      `json:"finder_amount"`
	PayoutStatus string     `json:"payout_status"`
	PaidAt       *time.Time `json:"paid_at"`
	RefundedAt   *time.Time `json:"refunded_at"`
	ReceiptURL   *string    `json:"receipt_url"`
	CreatedAt    time.Time  `json:"created_at"`
	UpdatedAt    time.Time  `json:"updated_at"`
}

func paymentView(p sqlc.Payment, role string, claimID uuid.UUID, title string) PaymentView {
	if role == RolePayee {
		p.ReceiptUrl = nil // the fiscal receipt is the payer's
	}
	return PaymentView{ID: p.ID, ClaimID: claimID, ListingTitle: title, Role: role, Provider: p.Provider, Status: p.Status, Amount: p.Amount,
		Commission: p.Commission, FinderAmount: p.FinderAmount, PayoutStatus: p.PayoutStatus, PaidAt: p.PaidAt, RefundedAt: p.RefundedAt,
		ReceiptURL: p.ReceiptUrl, CreatedAt: p.CreatedAt, UpdatedAt: p.UpdatedAt}
}

// paymentViews resolves each payment's claim; viewer nil means staff.
func (s *Service) paymentViews(ctx context.Context, rows []sqlc.Payment, viewer *auth.Principal) ([]PaymentView, error) {
	out := make([]PaymentView, 0, len(rows))
	cache := map[uuid.UUID]claims.Parties{}
	for _, p := range rows {
		a, err := s.q.GetAgreement(ctx, p.AgreementID)
		if err != nil {
			return nil, err
		}
		c, ok := cache[a.ClaimID]
		if !ok {
			if c, err = s.Claims.Parties(ctx, a.ClaimID); err != nil {
				return nil, err
			}
			cache[a.ClaimID] = c
		}
		role := RoleStaff
		if viewer != nil {
			role = RolePayee
			if viewer.UserID == p.PayerID {
				role = RolePayer
			}
		}
		out = append(out, paymentView(p, role, a.ClaimID, c.ListingTitle))
	}
	return out, nil
}

// Payment returns one payment to its payer or payee.
func (s *Service) Payment(ctx context.Context, p auth.Principal, id uuid.UUID) (PaymentView, error) {
	pay, err := s.q.GetPayment(ctx, id)
	if errors.Is(err, pgx.ErrNoRows) || (err == nil && pay.PayerID != p.UserID && pay.PayeeID != p.UserID) {
		return PaymentView{}, ErrPaymentNotFound
	}
	if err != nil {
		return PaymentView{}, err
	}
	out, err := s.paymentViews(ctx, []sqlc.Payment{pay}, &p)
	if err != nil {
		return PaymentView{}, err
	}
	return out[0], nil
}

// History lists p's payments, as payer and as payee.
func (s *Service) History(ctx context.Context, p auth.Principal) ([]PaymentView, error) {
	rows, err := s.q.ListPaymentsForUser(ctx, p.UserID)
	if err != nil {
		return nil, err
	}
	return s.paymentViews(ctx, rows, &p)
}
