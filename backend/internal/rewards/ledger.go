package rewards

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/topamiz/topamiz/backend/internal/claims"
	"github.com/topamiz/topamiz/backend/internal/payments"
	"github.com/topamiz/topamiz/backend/internal/platform/audit"
	"github.com/topamiz/topamiz/backend/internal/platform/database/sqlc"
)

// Ledger records provider outcomes (payments.Ledger). Each method runs in
// the provider adapter's transaction.
type Ledger struct{ s *Service }

func (s *Service) Ledger() payments.Ledger { return Ledger{s} }

var _ payments.Ledger = Ledger{}

func (l Ledger) lock(ctx context.Context, q *sqlc.Queries, id uuid.UUID) (sqlc.Payment, sqlc.RewardAgreement, error) {
	pay, err := q.GetPaymentForUpdate(ctx, id)
	if errors.Is(err, pgx.ErrNoRows) {
		return pay, sqlc.RewardAgreement{}, payments.ErrUnknownPayment
	}
	if err != nil {
		return pay, sqlc.RewardAgreement{}, err
	}
	a, err := q.GetAgreementForUpdate(ctx, pay.AgreementID)
	return pay, a, err
}

func (l Ledger) Payable(ctx context.Context, q *sqlc.Queries, id uuid.UUID) (int64, error) {
	pay, a, err := l.lock(ctx, q, id)
	if err != nil {
		return 0, err
	}
	if pay.Status != PayPending || a.Status != StatusAgreed {
		return 0, payments.ErrNotPayable
	}
	return pay.Amount, nil
}

func (l Ledger) parties(ctx context.Context, q *sqlc.Queries, a sqlc.RewardAgreement) claims.Parties {
	c, err := l.s.Claims.PartiesTx(ctx, q, a.ClaimID)
	if err != nil {
		return claims.Parties{ID: a.ClaimID, ClaimantID: a.OwnerID, FinderID: a.FinderID}
	}
	return c
}

func (l Ledger) Paid(ctx context.Context, q *sqlc.Queries, id uuid.UUID, provider string, at time.Time) error {
	pay, a, err := l.lock(ctx, q, id)
	if err != nil {
		return err
	}
	if pay.Status != PayPending || a.Status != StatusAgreed {
		return payments.ErrNotPayable
	}
	if pay, err = q.SetPaymentStatus(ctx, sqlc.SetPaymentStatusParams{ID: pay.ID, Status: PayPaid, PayoutStatus: PayoutPending, PaidAt: &at}); err != nil {
		return err
	}
	if _, err := q.SetAgreementStatus(ctx, sqlc.SetAgreementStatusParams{ID: a.ID, Status: StatusPaid}); err != nil {
		return err
	}
	if err := l.s.event(ctx, q, a.ID, RoleProvider, "paid", &pay.Amount, ""); err != nil {
		return err
	}
	c := l.parties(ctx, q, a)
	for _, to := range []uuid.UUID{a.OwnerID, a.FinderID} {
		if err := l.s.notify(ctx, q, to, KindPaid, c, &pay.Amount); err != nil {
			return err
		}
	}
	return l.s.Audit.Record(ctx, q, audit.Entry{Action: audit.PaymentPaid, TargetType: "payment", TargetID: pay.ID.String(),
		Metadata: map[string]any{"provider": provider, "amount": pay.Amount, "commission": pay.Commission, "finder_amount": pay.FinderAmount, "payout_status": PayoutPending}})
}

func (l Ledger) Cancelled(ctx context.Context, q *sqlc.Queries, id uuid.UUID, provider string, _ time.Time) error {
	pay, a, err := l.lock(ctx, q, id)
	if err != nil {
		return err
	}
	if pay.Status != PayPending {
		return nil // already closed on our side (e.g. the owner withdrew)
	}
	if _, err := q.SetPaymentStatus(ctx, sqlc.SetPaymentStatusParams{ID: pay.ID, Status: PayCancelled, PayoutStatus: PayoutNone}); err != nil {
		return err
	}
	if err := l.s.event(ctx, q, a.ID, RoleProvider, "payment_cancelled", &pay.Amount, ""); err != nil {
		return err
	}
	return l.s.Audit.Record(ctx, q, audit.Entry{Action: audit.PaymentCancelled, TargetType: "payment", TargetID: pay.ID.String(),
		Metadata: map[string]any{"provider": provider}})
}

func (l Ledger) Refunded(ctx context.Context, q *sqlc.Queries, id uuid.UUID, provider string, at time.Time) error {
	pay, a, err := l.lock(ctx, q, id)
	if err != nil {
		return err
	}
	// No payout is ever made yet (D6); once one is, a paid-out payment
	// will not be refundable here.
	if pay.Status != PayPaid && pay.Status != PayRefundRequested {
		return payments.ErrNotRefundable
	}
	if pay, err = q.SetPaymentStatus(ctx, sqlc.SetPaymentStatusParams{ID: pay.ID, Status: PayRefunded, PayoutStatus: PayoutCancelled, RefundedAt: &at}); err != nil {
		return err
	}
	if _, err := q.SetAgreementStatus(ctx, sqlc.SetAgreementStatusParams{ID: a.ID, Status: StatusRefunded}); err != nil {
		return err
	}
	if err := l.s.event(ctx, q, a.ID, RoleProvider, "refunded", &pay.Amount, ""); err != nil {
		return err
	}
	c := l.parties(ctx, q, a)
	for _, to := range []uuid.UUID{a.OwnerID, a.FinderID} {
		if err := l.s.notify(ctx, q, to, KindRefunded, c, &pay.Amount); err != nil {
			return err
		}
	}
	return l.s.Audit.Record(ctx, q, audit.Entry{Action: audit.PaymentRefunded, TargetType: "payment", TargetID: pay.ID.String(),
		Metadata: map[string]any{"provider": provider, "amount": pay.Amount}})
}

// Receipt stores the fiscal receipt link of a payment the provider took.
func (l Ledger) Receipt(ctx context.Context, q *sqlc.Queries, id uuid.UUID, url string) error {
	pay, _, err := l.lock(ctx, q, id)
	if err != nil {
		return err
	}
	return q.SetPaymentReceiptURL(ctx, sqlc.SetPaymentReceiptURLParams{ID: pay.ID, ReceiptUrl: &url})
}
