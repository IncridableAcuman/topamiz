package matching

import (
	"context"
	"time"

	"github.com/google/uuid"

	"github.com/topamiz/topamiz/backend/internal/platform/database/sqlc"
)

// Queue is the outbox the listings module writes to. It implements
// listings.ChangeHook: the job row commits (or rolls back) with the listing.
type Queue struct{ wake chan struct{} }

func NewQueue() *Queue { return &Queue{wake: make(chan struct{}, 1)} }

func (qu *Queue) ListingChanged(ctx context.Context, q *sqlc.Queries, id uuid.UUID) error {
	if err := q.EnqueueMatch(ctx, id); err != nil {
		return err
	}
	// The row is visible once the caller commits; wake the worker shortly after.
	time.AfterFunc(150*time.Millisecond, qu.nudge)
	return nil
}

func (qu *Queue) nudge() {
	select {
	case qu.wake <- struct{}{}:
	default:
	}
}
