package listings

import (
	"context"

	"github.com/google/uuid"

	"github.com/topamiz/topamiz/backend/internal/platform/database/sqlc"
)

// AccountDeleting removes the owner's listings and erases their private
// verification details.
func (s *Service) AccountDeleting(ctx context.Context, q *sqlc.Queries, userID uuid.UUID) (func(), error) {
	_, err := q.DeleteListingsOfUser(ctx, userID)
	return nil, err
}
