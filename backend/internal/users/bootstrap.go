package users

import (
	"context"
	"errors"
	"slices"

	"github.com/jackc/pgx/v5"

	"github.com/topamiz/topamiz/backend/internal/platform/audit"
	"github.com/topamiz/topamiz/backend/internal/platform/auth"
	"github.com/topamiz/topamiz/backend/internal/platform/database"
	"github.com/topamiz/topamiz/backend/internal/platform/database/sqlc"
	"github.com/topamiz/topamiz/backend/internal/platform/validate"
)

// SetBootstrapAdmins sets the emails (BOOTSTRAP_ADMIN_EMAILS) that become
// admins once verified. Public registration alone never grants a role: the
// address must be proven by the email-verification link first.
func (s *Service) SetBootstrapAdmins(emails []string) {
	s.bootstrap = nil
	for _, e := range emails {
		s.bootstrap = append(s.bootstrap, validate.NormalizeEmail(e))
	}
}

// PromoteIfBootstrap runs in the email-verification transaction.
func (s *Service) PromoteIfBootstrap(ctx context.Context, q *sqlc.Queries, u sqlc.User) error {
	if u.EmailVerifiedAt == nil || u.Role == string(auth.RoleAdmin) || !slices.Contains(s.bootstrap, u.Email) {
		return nil
	}
	if _, err := q.UpdateUserRole(ctx, sqlc.UpdateUserRoleParams{ID: u.ID, Role: string(auth.RoleAdmin)}); err != nil {
		return err
	}
	return s.audit.Record(ctx, q, audit.Entry{Action: audit.AdminUserRoleChanged, TargetType: "user", TargetID: u.ID.String(),
		Metadata: map[string]any{"from": u.Role, "to": auth.RoleAdmin, "via": "bootstrap"}})
}

// PromoteBootstrapAdmins promotes listed accounts that are already verified
// (run at startup). Returns how many were promoted.
func (s *Service) PromoteBootstrapAdmins(ctx context.Context) (int, error) {
	n := 0
	for _, email := range s.bootstrap {
		err := database.WithTx(ctx, s.pool, func(q *sqlc.Queries) error {
			u, err := q.GetUserByEmail(ctx, email)
			if errors.Is(err, pgx.ErrNoRows) {
				return nil
			}
			if err != nil {
				return err
			}
			if u.EmailVerifiedAt != nil && u.Role != string(auth.RoleAdmin) {
				n++
			}
			return s.PromoteIfBootstrap(ctx, q, u)
		})
		if err != nil {
			return n, err
		}
	}
	return n, nil
}
