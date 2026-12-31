package identity

import (
	"context"

	"github.com/google/uuid"

	"github.com/topamiz/topamiz/backend/internal/platform/audit"
	"github.com/topamiz/topamiz/backend/internal/platform/auth"
	"github.com/topamiz/topamiz/backend/internal/platform/database"
	"github.com/topamiz/topamiz/backend/internal/platform/database/sqlc"
	"github.com/topamiz/topamiz/backend/internal/platform/validate"
)

// AccountHook lets each module refuse an account deletion (open work
// another person depends on) or clean up its own data, inside the deletion
// transaction. after, if set, runs once the deletion is committed (e.g.
// removing a stored file).
type AccountHook interface {
	AccountDeleting(ctx context.Context, q *sqlc.Queries, userID uuid.UUID) (after func(), err error)
}

// AddAccountHook must be called before serving requests.
func (s *Service) AddAccountHook(h AccountHook) { s.accountHooks = append(s.accountHooks, h) }

// DeleteAccount anonymizes the signed-in user's account after re-checking
// the password. Claims, chats, payments and audit records stay for the
// other party and for disputes; name, email, phone, avatar and listings go.
// Every session ends. The email can be registered again afterwards.
func (s *Service) DeleteAccount(ctx context.Context, p auth.Principal, password string) error {
	u, err := s.q.GetUserByID(ctx, p.UserID)
	if err != nil {
		return err
	}
	if _, err := s.hasher.Verify(password, u.PasswordHash); err != nil {
		v := validate.New()
		v.Fail("password", "Joriy parol noto'g'ri")
		return v.Err()
	}
	var after []func()
	err = database.WithTx(ctx, s.pool, func(q *sqlc.Queries) error {
		for _, h := range s.accountHooks {
			f, err := h.AccountDeleting(ctx, q, u.ID)
			if err != nil {
				return err
			}
			if f != nil {
				after = append(after, f)
			}
		}
		if _, err := q.AnonymizeUser(ctx, u.ID); err != nil {
			return err
		}
		if _, err := q.RevokeUserSessions(ctx, sqlc.RevokeUserSessionsParams{UserID: u.ID, RevokeReason: ptr("account_deleted")}); err != nil {
			return err
		}
		for _, purpose := range []string{purposeVerify, purposeReset} {
			if err := q.InvalidateOneTimeTokens(ctx, sqlc.InvalidateOneTimeTokensParams{UserID: u.ID, Purpose: purpose}); err != nil {
				return err
			}
		}
		// The audit keeps the user ID only: the email is gone with the account.
		return s.audit.Record(ctx, q, audit.Entry{ActorID: audit.Ptr(u.ID), Action: audit.AuthAccountDeleted, TargetType: "user", TargetID: u.ID.String()})
	})
	if err != nil {
		return err
	}
	for _, f := range after {
		f()
	}
	return nil
}
