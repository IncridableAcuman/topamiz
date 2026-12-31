package messaging

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/topamiz/topamiz/backend/internal/claims"
	"github.com/topamiz/topamiz/backend/internal/platform/audit"
	"github.com/topamiz/topamiz/backend/internal/platform/database/sqlc"
	"github.com/topamiz/topamiz/backend/internal/platform/realtime"
)

// Claims calls these inside its transaction (claims.DecisionHook).
var _ claims.DecisionHook = (*Service)(nil)

// ClaimApproved opens (or reopens) the conversation of the claim.
func (s *Service) ClaimApproved(ctx context.Context, q *sqlc.Queries, claimID uuid.UUID) error {
	c, err := s.Claims.PartiesTx(ctx, q, claimID)
	if err != nil {
		return err
	}
	if err := q.CreateConversation(ctx, sqlc.CreateConversationParams{ClaimID: c.ID, ListingID: c.ListingID, OwnerID: c.ClaimantID, FinderID: c.FinderID}); err != nil {
		return err
	}
	conv, err := q.GetConversationByClaim(ctx, c.ID)
	if err != nil {
		return err
	}
	if err := s.system(ctx, q, conv, SysOpened); err != nil {
		return err
	}
	return realtime.Publish(ctx, q, parties(conv), realtime.TypeConversation, map[string]any{"conversation_id": conv.ID, "claim_id": c.ID})
}

// ClaimReversed: the approval was overturned. The conversation becomes
// read-only (it stays as a record for moderators) and an unfinished
// handover is cancelled.
func (s *Service) ClaimReversed(ctx context.Context, q *sqlc.Queries, claimID uuid.UUID) error {
	conv, err := q.GetConversationByClaim(ctx, claimID)
	switch {
	case err == nil:
		if err := q.SetConversationStatus(ctx, sqlc.SetConversationStatusParams{ClaimID: claimID, Status: Closed}); err != nil {
			return err
		}
		if err := s.system(ctx, q, conv, SysClosed); err != nil {
			return err
		}
		if err := realtime.Publish(ctx, q, parties(conv), realtime.TypeConversation, map[string]any{"conversation_id": conv.ID, "claim_id": claimID}); err != nil {
			return err
		}
	case !errors.Is(err, pgx.ErrNoRows):
		return err
	}
	h, err := q.GetHandoverByClaimForUpdate(ctx, claimID)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil
	}
	if err != nil {
		return err
	}
	if h.Status != HandoverPending && h.Status != HandoverHandedOver {
		return nil // a completed handover stays on record
	}
	if _, err := q.SetHandoverCancelled(ctx, h.ID); err != nil {
		return err
	}
	if err := realtime.Publish(ctx, q, []uuid.UUID{h.OwnerID, h.FinderID}, realtime.TypeHandover, map[string]any{"claim_id": claimID}); err != nil {
		return err
	}
	return s.Audit.Record(ctx, q, audit.Entry{Action: audit.HandoverCancelled, TargetType: "handover", TargetID: h.ID.String(),
		Metadata: map[string]any{"claim_id": claimID, "status_before": h.Status, "reason": "claim_reversed"}})
}

func (s *Service) DisputeOpened(context.Context, *sqlc.Queries, uuid.UUID) error { return nil }
func (s *Service) DisputeClosed(context.Context, *sqlc.Queries, uuid.UUID) error { return nil }
