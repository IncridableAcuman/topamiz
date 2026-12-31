package users

import (
	"context"

	"github.com/google/uuid"

	"github.com/topamiz/topamiz/backend/internal/platform/database/sqlc"
)

// AccountDeleting removes the avatar file once the deletion is committed.
func (s *Service) AccountDeleting(ctx context.Context, q *sqlc.Queries, userID uuid.UUID) (func(), error) {
	u, err := q.GetUserByID(ctx, userID)
	if err != nil || u.AvatarKey == nil {
		return nil, err
	}
	key := *u.AvatarKey
	return func() {
		if err := s.store.Delete(context.WithoutCancel(ctx), key); err != nil {
			s.log.Warn("avatar of deleted account not removed", "err", err)
		}
	}, nil
}
