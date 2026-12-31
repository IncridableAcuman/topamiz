package rewards

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/topamiz/topamiz/backend/internal/claims"
	"github.com/topamiz/topamiz/backend/internal/platform/audit"
	"github.com/topamiz/topamiz/backend/internal/platform/database/sqlc"
)

// The claims module calls these inside its transaction (claims.DecisionHook).
var _ claims.DecisionHook = (*Service)(nil)

func (s *Service) agreementFor(ctx context.Context, q *sqlc.Queries, claimID uuid.UUID) (sqlc.RewardAgreement, bool, error) {
	a, err := q.GetAgreementByClaim(ctx, claimID)
	if errors.Is(err, pgx.ErrNoRows) {
		return a, false, nil
	}
	if err != nil {
		return a, false, err
	}
	a, err = q.GetAgreementForUpdate(ctx, a.ID)
	return a, err == nil, err
}

// ClaimApproved: nothing to do — the owner opens a negotiation when ready.
func (s *Service) ClaimApproved(context.Context, *sqlc.Queries, uuid.UUID) error { return nil }

// ClaimReversed: the approval was overturned, so the reward falls away. Money
// already taken is flagged for refund; staff complete it in the provider's
// cabinet and the provider's callback records it (no refund is simulated).
func (s *Service) ClaimReversed(ctx context.Context, q *sqlc.Queries, claimID uuid.UUID) error {
	a, ok, err := s.agreementFor(ctx, q, claimID)
	if !ok || err != nil {
		return err
	}
	switch a.Status {
	case StatusNegotiating, StatusAgreed:
		if err := s.cancelPending(ctx, q, a); err != nil {
			return err
		}
		if _, err := q.SetAgreementStatus(ctx, sqlc.SetAgreementStatusParams{ID: a.ID, Status: StatusCancelled}); err != nil {
			return err
		}
		return s.event(ctx, q, a.ID, RoleSystem, "cancelled", nil, "")
	case StatusPaid:
		pay, err := q.LivePaymentForAgreement(ctx, a.ID)
		if err != nil || pay.Status != PayPaid {
			return ignoreNoRows(err) // a refund is already requested
		}
		return s.requestRefund(ctx, q, pay, a, nil, "claim_reversed")
	}
	return nil
}

func (s *Service) setPayout(ctx context.Context, q *sqlc.Queries, claimID uuid.UUID, from, to, action string) error {
	a, ok, err := s.agreementFor(ctx, q, claimID)
	if !ok || err != nil || a.Status != StatusPaid {
		return err
	}
	pay, err := q.LivePaymentForAgreement(ctx, a.ID)
	if err != nil || pay.Status != PayPaid || pay.PayoutStatus != from {
		return ignoreNoRows(err)
	}
	if _, err := q.SetPaymentStatus(ctx, sqlc.SetPaymentStatusParams{ID: pay.ID, Status: pay.Status, PayoutStatus: to}); err != nil {
		return err
	}
	return s.Audit.Record(ctx, q, audit.Entry{Action: action, TargetType: "payment", TargetID: pay.ID.String(), Metadata: map[string]any{"claim_id": claimID}})
}

// DisputeOpened holds the finder's share while a dispute is open.
func (s *Service) DisputeOpened(ctx context.Context, q *sqlc.Queries, claimID uuid.UUID) error {
	return s.setPayout(ctx, q, claimID, PayoutPending, PayoutOnHold, audit.PayoutHeld)
}

// DisputeClosed releases the hold when the decision stands.
func (s *Service) DisputeClosed(ctx context.Context, q *sqlc.Queries, claimID uuid.UUID) error {
	return s.setPayout(ctx, q, claimID, PayoutOnHold, PayoutPending, audit.PayoutReleased)
}

func ignoreNoRows(err error) error {
	if errors.Is(err, pgx.ErrNoRows) {
		return nil
	}
	return err
}
