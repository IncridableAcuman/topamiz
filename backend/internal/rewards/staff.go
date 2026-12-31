package rewards

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/topamiz/topamiz/backend/internal/platform/audit"
	"github.com/topamiz/topamiz/backend/internal/platform/auth"
	"github.com/topamiz/topamiz/backend/internal/platform/database"
	"github.com/topamiz/topamiz/backend/internal/platform/database/sqlc"
	"github.com/topamiz/topamiz/backend/internal/platform/validate"
)

// requestRefund marks taken money for refund and holds the payout.
func (s *Service) requestRefund(ctx context.Context, q *sqlc.Queries, pay sqlc.Payment, a sqlc.RewardAgreement, actor *uuid.UUID, reason string) error {
	if pay.Status != PayPaid {
		return ErrNotRefundable
	}
	pay, err := q.GetPaymentForUpdate(ctx, pay.ID)
	if err != nil {
		return err
	}
	if _, err := q.SetPaymentStatus(ctx, sqlc.SetPaymentStatusParams{ID: pay.ID, Status: PayRefundRequested, PayoutStatus: PayoutOnHold}); err != nil {
		return err
	}
	role := RoleSystem
	if actor != nil {
		role = RoleStaff
	}
	if err := s.event(ctx, q, a.ID, role, "refund_requested", &pay.Amount, ""); err != nil {
		return err
	}
	c := Ledger{s}.parties(ctx, q, a)
	for _, to := range []uuid.UUID{a.OwnerID, a.FinderID} {
		if err := s.notify(ctx, q, to, KindRefundRequested, c, &pay.Amount); err != nil {
			return err
		}
	}
	return s.Audit.Record(ctx, q, audit.Entry{ActorID: actor, Action: audit.PaymentRefundRequested, TargetType: "payment", TargetID: pay.ID.String(),
		Metadata: map[string]any{"reason": reason, "amount": pay.Amount}})
}

// RequestRefund: staff decide money must go back (e.g. fraud found outside
// a dispute). The refund itself is made in the provider's cabinet.
func (s *Service) RequestRefund(ctx context.Context, p auth.Principal, id uuid.UUID, reason string) (PaymentView, error) {
	v := validate.New()
	v.Length("reason", reason, 10, 500)
	if err := v.Err(); err != nil {
		return PaymentView{}, err
	}
	err := database.WithTx(ctx, s.Pool, func(q *sqlc.Queries) error {
		pay, err := q.GetPaymentForUpdate(ctx, id)
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrPaymentNotFound
		}
		if err != nil {
			return err
		}
		if pay.PayerID == p.UserID || pay.PayeeID == p.UserID {
			return auth.ErrOwnCase
		}
		a, err := q.GetAgreementForUpdate(ctx, pay.AgreementID)
		if err != nil {
			return err
		}
		return s.requestRefund(ctx, q, pay, a, &p.UserID, reason)
	})
	if err != nil {
		return PaymentView{}, err
	}
	return s.staffPayment(ctx, id)
}

func (s *Service) staffPayment(ctx context.Context, id uuid.UUID) (PaymentView, error) {
	pay, err := s.q.GetPayment(ctx, id)
	if errors.Is(err, pgx.ErrNoRows) {
		return PaymentView{}, ErrPaymentNotFound
	}
	if err != nil {
		return PaymentView{}, err
	}
	out, err := s.paymentViews(ctx, []sqlc.Payment{pay}, nil)
	if err != nil || len(out) == 0 {
		return PaymentView{}, err
	}
	return out[0], nil
}

// StaffPayments lists payments for finance review (status "" = all).
func (s *Service) StaffPayments(ctx context.Context, status string, page int) ([]PaymentView, bool, error) {
	statuses := []string{}
	switch status {
	case "":
	case PayPending, PayPaid, PayCancelled, PayRefundRequested, PayRefunded:
		statuses = []string{status}
	default:
		v := validate.New()
		v.Fail("status", "Noto'g'ri qiymat")
		return nil, false, v.Err()
	}
	page = max(page, 1)
	const size = 30
	rows, err := s.q.ListPaymentsByStatus(ctx, sqlc.ListPaymentsByStatusParams{Statuses: statuses, Lim: size + 1, Off: int32((page - 1) * size)})
	if err != nil {
		return nil, false, err
	}
	more := len(rows) > size
	if more {
		rows = rows[:size]
	}
	out, err := s.paymentViews(ctx, rows, nil)
	return out, more, err
}
