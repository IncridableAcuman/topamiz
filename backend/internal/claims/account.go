package claims

import (
	"context"

	"github.com/google/uuid"

	"github.com/topamiz/topamiz/backend/internal/platform/auth"
	"github.com/topamiz/topamiz/backend/internal/platform/database/sqlc"
)

// AccountDeleting refuses deletion while the user is in an undecided claim
// or an unresolved dispute: the other side is waiting on them.
func (s *Service) AccountDeleting(ctx context.Context, q *sqlc.Queries, userID uuid.UUID) (func(), error) {
	n, err := q.CountOpenClaimsForUser(ctx, userID)
	if err != nil {
		return nil, err
	}
	if n > 0 {
		return nil, auth.ErrDeleteBlocked
	}
	return nil, nil
}
