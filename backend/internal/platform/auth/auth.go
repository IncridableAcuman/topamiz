// Package auth authenticates requests carrying a Bearer access token and
// enforces role-based access control.
package auth

import (
	"context"
	"errors"
	"net/http"
	"slices"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/topamiz/topamiz/backend/internal/platform/database/sqlc"
	"github.com/topamiz/topamiz/backend/internal/platform/httpx"
	"github.com/topamiz/topamiz/backend/internal/platform/token"
)

type Role string

const (
	RoleUser      Role = "user"
	RoleModerator Role = "moderator"
	RoleAdmin     Role = "admin"
)

func (r Role) Valid() bool { return r == RoleUser || r == RoleModerator || r == RoleAdmin }

const (
	StatusActive    = "active"
	StatusSuspended = "suspended"
	StatusBlocked   = "blocked"
)

// Principal is the authenticated caller.
type Principal struct {
	UserID    uuid.UUID
	SessionID uuid.UUID
	Role      Role
}

var (
	ErrUnauthenticated = httpx.NewError(http.StatusUnauthorized, "unauthenticated", "Tizimga kiring")
	ErrForbidden       = httpx.NewError(http.StatusForbidden, "forbidden", "Bu amal uchun ruxsat yo'q")
)

type ctxKey struct{}

func WithPrincipal(ctx context.Context, p Principal) context.Context {
	return context.WithValue(ctx, ctxKey{}, p)
}

func PrincipalFrom(ctx context.Context) (Principal, bool) {
	p, ok := ctx.Value(ctxKey{}).(Principal)
	return p, ok
}

// MustPrincipal is for handlers mounted behind Required.
func MustPrincipal(ctx context.Context) Principal {
	p, ok := PrincipalFrom(ctx)
	if !ok {
		panic("auth: no principal in context (route not behind auth.Required)")
	}
	return p
}

type principalLookup interface {
	GetSessionPrincipal(ctx context.Context, arg sqlc.GetSessionPrincipalParams) (sqlc.GetSessionPrincipalRow, error)
}

type Authenticator struct {
	issuer *token.Issuer
	q      principalLookup
	now    func() time.Time
}

func NewAuthenticator(issuer *token.Issuer, q principalLookup) *Authenticator {
	return &Authenticator{issuer: issuer, q: q, now: time.Now}
}

// Required rejects requests without a valid access token. Besides the JWT
// signature it checks that the session is still live and the user active,
// so logout, session revocation and suspension take effect immediately.
// The role comes from the database, not the token, for the same reason.
func (a *Authenticator) Required(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		p, err := a.authenticate(r)
		if err != nil {
			w.Header().Set("WWW-Authenticate", `Bearer realm="topamiz"`)
			httpx.WriteError(w, r, err)
			return
		}
		next.ServeHTTP(w, r.WithContext(WithPrincipal(r.Context(), p)))
	})
}

// Optional attaches the principal when a valid bearer token is present and
// otherwise continues anonymously (public pages that show owners more).
func (a *Authenticator) Optional(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "" {
			if p, err := a.authenticate(r); err == nil {
				r = r.WithContext(WithPrincipal(r.Context(), p))
			}
		}
		next.ServeHTTP(w, r)
	})
}

var ErrAccountInactive = httpx.NewError(http.StatusForbidden, "account_inactive", "Hisobingiz vaqtincha cheklangan")

func (a *Authenticator) authenticate(r *http.Request) (Principal, error) {
	h := r.Header.Get("Authorization")
	raw, ok := strings.CutPrefix(h, "Bearer ")
	if !ok || raw == "" {
		return Principal{}, ErrUnauthenticated
	}
	c, err := a.issuer.Parse(raw)
	if err != nil {
		return Principal{}, ErrUnauthenticated
	}
	return a.Session(r.Context(), c.UserID, c.SessionID)
}

// Session checks that a session is live and its user active, and returns the
// principal (for credentials other than a bearer token, e.g. WebSocket tickets).
func (a *Authenticator) Session(ctx context.Context, userID, sessionID uuid.UUID) (Principal, error) {
	row, err := a.q.GetSessionPrincipal(ctx, sqlc.GetSessionPrincipalParams{ID: sessionID, UserID: userID})
	if errors.Is(err, pgx.ErrNoRows) {
		return Principal{}, ErrUnauthenticated
	}
	if err != nil {
		return Principal{}, err
	}
	if row.RevokedAt != nil || !row.ExpiresAt.After(a.now()) {
		return Principal{}, ErrUnauthenticated
	}
	if row.Status != StatusActive {
		return Principal{}, ErrAccountInactive
	}
	return Principal{UserID: row.UserID, SessionID: row.SessionID, Role: Role(row.Role)}, nil
}

// RequireRole allows only the listed roles. Mount after Required.
func RequireRole(roles ...Role) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			p, ok := PrincipalFrom(r.Context())
			if !ok {
				httpx.WriteError(w, r, ErrUnauthenticated)
				return
			}
			if !slices.Contains(roles, p.Role) {
				httpx.WriteError(w, r, ErrForbidden)
				return
			}
			next.ServeHTTP(w, r)
		})
	}
}

// ErrOwnCase: staff may not review or decide a case they take part in
// (their own claim, listing, conversation or payment).
var ErrOwnCase = httpx.NewError(http.StatusForbidden, "own_case", "O'zingiz ishtirok etgan ishni ko'rib chiqa olmaysiz")

// ErrDeleteBlocked: the account still takes part in something another
// person depends on (an undecided claim, a dispute, a handover, money).
var ErrDeleteBlocked = httpx.NewError(http.StatusConflict, "account_busy", "Hisobni o'chirishdan oldin ochiq arizalar, nizolar, topshirishlar va to'lovlarni yakunlang")
