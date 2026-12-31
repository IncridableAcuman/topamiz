package rewards

import (
	"context"

	"github.com/google/uuid"

	"github.com/topamiz/topamiz/backend/internal/platform/auth"
	"github.com/topamiz/topamiz/backend/internal/platform/database/sqlc"
)

// AccountDeleting refuses deletion while money is in flight or owed. The
// payment rows themselves are never deleted (financial records).
func (s *Service) AccountDeleting(ctx context.Context, q *sqlc.Queries, userID uuid.UUID) (func(), error) {
	n, err := q.CountOpenPaymentsForUser(ctx, userID)
	if err != nil {
		return nil, err
	}
	if n > 0 {
		return nil, auth.ErrDeleteBlocked
	}
	return nil, nil
}
