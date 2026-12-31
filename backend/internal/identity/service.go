// Package identity implements registration, authentication, sessions with
// rotating refresh tokens, email verification and password recovery.
package identity

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"time"
	"unicode/utf8"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/topamiz/topamiz/backend/internal/platform/audit"
	"github.com/topamiz/topamiz/backend/internal/platform/auth"
	"github.com/topamiz/topamiz/backend/internal/platform/database"
	"github.com/topamiz/topamiz/backend/internal/platform/database/sqlc"
	"github.com/topamiz/topamiz/backend/internal/platform/httpx"
	"github.com/topamiz/topamiz/backend/internal/platform/i18n"
	"github.com/topamiz/topamiz/backend/internal/platform/mailer"
	"github.com/topamiz/topamiz/backend/internal/platform/password"
	"github.com/topamiz/topamiz/backend/internal/platform/ratelimit"
	"github.com/topamiz/topamiz/backend/internal/platform/token"
	"github.com/topamiz/topamiz/backend/internal/platform/validate"
)

const (
	purposeVerify = "email_verification"
	purposeReset  = "password_reset"
)

type Config struct {
	AppBaseURL       string
	RefreshTTL       time.Duration
	SessionMaxAge    time.Duration
	VerifyTTL        time.Duration
	ResetTTL         time.Duration
	MaxLoginFailures int64
	LockoutWindow    time.Duration
	// RefreshGrace is how long a just-rotated refresh token is answered with
	// 409 (concurrent refresh from another tab) instead of being treated as
	// a replay attack.
	RefreshGrace time.Duration
}

func DefaultConfig(appBaseURL string, refreshTTL, sessionMaxAge time.Duration) Config {
	return Config{
		AppBaseURL: appBaseURL, RefreshTTL: refreshTTL, SessionMaxAge: sessionMaxAge,
		VerifyTTL: 24 * time.Hour, ResetTTL: time.Hour,
		MaxLoginFailures: 5, LockoutWindow: 15 * time.Minute, RefreshGrace: 10 * time.Second,
	}
}

type Service struct {
	pool         *pgxpool.Pool
	q            *sqlc.Queries
	hasher       *password.Hasher
	issuer       *token.Issuer
	mail         mailer.Mailer
	limits       ratelimit.Store
	audit        *audit.Recorder
	cfg          Config
	log          *slog.Logger
	now          func() time.Time
	sendBg       func(func()) // runs email sends; synchronous in tests
	onVerified   func(ctx context.Context, q *sqlc.Queries, u sqlc.User) error
	accountHooks []AccountHook
}

type Deps struct {
	Pool   *pgxpool.Pool
	Hasher *password.Hasher
	Issuer *token.Issuer
	Mailer mailer.Mailer
	Limits ratelimit.Store
	Audit  *audit.Recorder
	Log    *slog.Logger
	Config Config
	// SyncEmail sends emails inline instead of in a goroutine (tests).
	SyncEmail bool
	// OnVerified runs inside the email-verification transaction (bootstrap admins).
	OnVerified func(ctx context.Context, q *sqlc.Queries, u sqlc.User) error
}

func NewService(d Deps) *Service {
	s := &Service{
		pool: d.Pool, q: sqlc.New(d.Pool), hasher: d.Hasher, issuer: d.Issuer, mail: d.Mailer,
		limits: d.Limits, audit: d.Audit, cfg: d.Config, log: d.Log, now: time.Now, onVerified: d.OnVerified,
	}
	if d.SyncEmail {
		s.sendBg = func(f func()) { f() }
	} else {
		s.sendBg = func(f func()) { go f() }
	}
	return s
}

// Tokens is the result of a successful login or refresh.
type Tokens struct {
	AccessToken      string
	AccessExpiresAt  time.Time
	RefreshToken     string
	RefreshExpiresAt time.Time
	User             sqlc.User
}

// ---------------------------------------------------------------- register

type RegisterInput struct {
	Email    string
	Password string
	FullName string
}

// Register always succeeds from the caller's point of view (202) so the
// endpoint cannot be used to discover registered emails. An existing
// account owner receives an email telling them they already have an account.
// Register creates an account and signs it in right away (email is verified
// later; unverified accounts cannot post). It returns nil tokens when the
// email is already registered: the owner is notified by email instead and
// no session is created.
func (s *Service) Register(ctx context.Context, in RegisterInput) (*Tokens, error) {
	in.Email = validate.NormalizeEmail(in.Email)
	v := validate.New()
	v.Required("full_name", in.FullName)
	v.Length("full_name", in.FullName, 2, 100)
	v.Email("email", in.Email)
	v.Password("password", in.Password)
	if err := v.Err(); err != nil {
		return nil, err
	}

	hash, err := s.hasher.Hash(in.Password)
	if err != nil {
		return nil, err
	}

	var (
		user     sqlc.User
		rawToken string
		existing bool
		t        *sessionTokens
	)
	err = database.WithTx(ctx, s.pool, func(q *sqlc.Queries) error {
		u, err := q.CreateUser(ctx, sqlc.CreateUserParams{Email: in.Email, PasswordHash: hash, FullName: trimName(in.FullName), Locale: string(i18n.From(ctx))})
		if errors.Is(err, pgx.ErrNoRows) {
			existing = true
			return nil
		}
		if err != nil {
			return err
		}
		user = u
		if rawToken, err = s.newOneTimeToken(ctx, q, u.ID, purposeVerify, s.cfg.VerifyTTL); err != nil {
			return err
		}
		if err := s.audit.Record(ctx, q, audit.Entry{ActorID: audit.Ptr(u.ID), Action: audit.AuthRegistered, TargetType: "user", TargetID: u.ID.String()}); err != nil {
			return err
		}
		if t, err = s.startSession(ctx, q, u); err != nil {
			return err
		}
		if err := q.UpdateUserLastLogin(ctx, u.ID); err != nil {
			return err
		}
		return s.audit.Record(ctx, q, audit.Entry{ActorID: audit.Ptr(u.ID), Action: audit.AuthLogin, TargetType: "session", TargetID: t.sessionID.String()})
	})
	if err != nil {
		return nil, err
	}

	if existing {
		if ok, _ := s.allowEmail(ctx, "register-existing:"+in.Email, 3, time.Hour); ok {
			s.send(ctx, emailAccountExists(i18n.From(ctx), in.Email, s.cfg.AppBaseURL))
		}
		return nil, nil
	}
	s.send(ctx, emailVerify(lang(user.Locale), user.Email, user.FullName, s.link("/verify-email", rawToken)))
	return &t.Tokens, nil
}

// ------------------------------------------------------------------- login

type LoginInput struct {
	Email    string
	Password string
}

func (s *Service) Login(ctx context.Context, in LoginInput) (*Tokens, error) {
	email := validate.NormalizeEmail(in.Email)
	if email == "" || in.Password == "" || utf8.RuneCountInString(in.Password) > validate.PasswordMax {
		return nil, ErrInvalidCredentials
	}

	// The lockout is per (email, IP): a stranger guessing from elsewhere
	// cannot lock the real owner out. A much higher per-email ceiling still
	// stops a distributed guess. Without the counter store, login is refused
	// rather than left unprotected.
	failKey := "login-fail:" + email + ":" + httpx.ClientFrom(ctx).IP
	globalKey := "login-fail:" + email
	n, _, err := s.limits.Count(ctx, failKey)
	if err != nil {
		return nil, ErrAuthUnavailable
	}
	g, _, err := s.limits.Count(ctx, globalKey)
	if err != nil {
		return nil, ErrAuthUnavailable
	}
	if n >= s.cfg.MaxLoginFailures || g >= s.cfg.MaxLoginFailures*globalLockoutFactor {
		return nil, ErrLoginLocked
	}

	u, err := s.q.GetUserByEmail(ctx, email)
	if errors.Is(err, pgx.ErrNoRows) {
		s.hasher.DummyVerify(in.Password)
		s.recordFailure(ctx, failKey, globalKey, nil)
		return nil, ErrInvalidCredentials
	}
	if err != nil {
		return nil, err
	}

	needsRehash, err := s.hasher.Verify(in.Password, u.PasswordHash)
	if err != nil {
		s.recordFailure(ctx, failKey, globalKey, &u.ID)
		return nil, ErrInvalidCredentials
	}
	// Status is revealed only after the password is proven, so it does not
	// leak which emails belong to suspended accounts.
	if u.Status != auth.StatusActive {
		return nil, ErrAccountSuspended
	}
	_ = s.limits.Reset(ctx, failKey)

	if needsRehash {
		if h, err := s.hasher.Hash(in.Password); err == nil {
			_ = s.q.RehashUserPassword(ctx, sqlc.RehashUserPasswordParams{ID: u.ID, PasswordHash: h})
		}
	}

	var t *sessionTokens
	err = database.WithTx(ctx, s.pool, func(q *sqlc.Queries) error {
		var err error
		if t, err = s.startSession(ctx, q, u); err != nil {
			return err
		}
		if err := q.UpdateUserLastLogin(ctx, u.ID); err != nil {
			return err
		}
		return s.audit.Record(ctx, q, audit.Entry{ActorID: audit.Ptr(u.ID), Action: audit.AuthLogin, TargetType: "session", TargetID: t.sessionID.String()})
	})
	if err != nil {
		return nil, err
	}
	return &t.Tokens, nil
}

// globalLockoutFactor: failures per email from all IPs before everyone is locked out.
const globalLockoutFactor = 10

func (s *Service) recordFailure(ctx context.Context, key, globalKey string, userID *uuid.UUID) {
	_, _, _ = s.limits.Hit(ctx, globalKey, s.cfg.LockoutWindow)
	n, _, err := s.limits.Hit(ctx, key, s.cfg.LockoutWindow)
	if err != nil {
		s.log.WarnContext(ctx, "login failure counter unavailable", "err", err)
	}
	e := audit.Entry{ActorID: userID, Action: audit.AuthLoginFailed, TargetType: "user", Metadata: map[string]any{"attempt": n}}
	if userID != nil {
		e.TargetID = userID.String()
	}
	if n == s.cfg.MaxLoginFailures {
		e.Action = audit.AuthLoginLocked
	}
	// Attempts against unknown emails are counted but the email itself is
	// not stored (it is personal data of someone who is not a user).
	s.audit.RecordBestEffort(ctx, s.q, e)
}

type sessionTokens struct {
	Tokens
	sessionID uuid.UUID
}

func (s *Service) startSession(ctx context.Context, q *sqlc.Queries, u sqlc.User) (*sessionTokens, error) {
	c := httpx.ClientFrom(ctx)
	now := s.now()
	sess, err := q.CreateSession(ctx, sqlc.CreateSessionParams{
		UserID: u.ID, UserAgent: c.UserAgent, Ip: c.IP, ExpiresAt: now.Add(s.cfg.SessionMaxAge),
	})
	if err != nil {
		return nil, err
	}
	raw, exp, err := s.newRefreshToken(ctx, q, sess.ID, sess.ExpiresAt)
	if err != nil {
		return nil, err
	}
	access, accessExp, err := s.issuer.Issue(u.ID, sess.ID, u.Role)
	if err != nil {
		return nil, err
	}
	return &sessionTokens{
		Tokens:    Tokens{AccessToken: access, AccessExpiresAt: accessExp, RefreshToken: raw, RefreshExpiresAt: exp, User: u},
		sessionID: sess.ID,
	}, nil
}

func (s *Service) newRefreshToken(ctx context.Context, q *sqlc.Queries, sessionID uuid.UUID, sessionExp time.Time) (string, time.Time, error) {
	raw, err := token.Opaque()
	if err != nil {
		return "", time.Time{}, err
	}
	exp := s.now().Add(s.cfg.RefreshTTL)
	if exp.After(sessionExp) {
		exp = sessionExp
	}
	if _, err := q.CreateRefreshToken(ctx, sqlc.CreateRefreshTokenParams{SessionID: sessionID, TokenHash: token.Hash(raw), ExpiresAt: exp}); err != nil {
		return "", time.Time{}, err
	}
	return raw, exp, nil
}

// ----------------------------------------------------------------- refresh

// Refresh rotates the refresh token. Presenting an already-rotated token
// (outside the short grace window) means it was stolen or replayed: the
// whole session is revoked.
func (s *Service) Refresh(ctx context.Context, raw string) (*Tokens, error) {
	if raw == "" {
		return nil, ErrInvalidRefresh
	}
	rt, err := s.q.GetRefreshToken(ctx, token.Hash(raw))
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrInvalidRefresh
	}
	if err != nil {
		return nil, err
	}
	now := s.now()

	if rt.UsedAt != nil {
		if now.Sub(*rt.UsedAt) < s.cfg.RefreshGrace && rt.SessionRevokedAt == nil {
			return nil, ErrRefreshRace
		}
		if rt.SessionRevokedAt == nil {
			_, _ = s.q.RevokeSession(ctx, sqlc.RevokeSessionParams{ID: rt.SessionID, UserID: rt.UserID, RevokeReason: ptr("refresh_token_reuse")})
			s.audit.RecordBestEffort(ctx, s.q, audit.Entry{ActorID: audit.Ptr(rt.UserID), Action: audit.AuthRefreshReuse, TargetType: "session", TargetID: rt.SessionID.String()})
		}
		return nil, ErrInvalidRefresh
	}
	if rt.SessionRevokedAt != nil || !rt.ExpiresAt.After(now) || !rt.SessionExpiresAt.After(now) {
		return nil, ErrInvalidRefresh
	}
	if rt.Status != auth.StatusActive {
		return nil, ErrAccountSuspended
	}

	var out *Tokens
	err = database.WithTx(ctx, s.pool, func(q *sqlc.Queries) error {
		n, err := q.MarkRefreshTokenUsed(ctx, rt.ID)
		if err != nil {
			return err
		}
		if n == 0 { // lost a race with a concurrent refresh
			return ErrRefreshRace
		}
		newRaw, exp, err := s.newRefreshToken(ctx, q, rt.SessionID, rt.SessionExpiresAt)
		if err != nil {
			return err
		}
		c := httpx.ClientFrom(ctx)
		if err := q.TouchSession(ctx, sqlc.TouchSessionParams{ID: rt.SessionID, Ip: c.IP, UserAgent: c.UserAgent}); err != nil {
			return err
		}
		u, err := q.GetUserByID(ctx, rt.UserID)
		if err != nil {
			return err
		}
		access, accessExp, err := s.issuer.Issue(u.ID, rt.SessionID, u.Role)
		if err != nil {
			return err
		}
		out = &Tokens{AccessToken: access, AccessExpiresAt: accessExp, RefreshToken: newRaw, RefreshExpiresAt: exp, User: u}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return out, nil
}

// ------------------------------------------------------------------ logout

// Logout revokes the session the refresh token belongs to. Unknown or
// already-revoked tokens are ignored so logout is idempotent.
func (s *Service) Logout(ctx context.Context, raw string) error {
	if raw == "" {
		return nil
	}
	rt, err := s.q.GetRefreshToken(ctx, token.Hash(raw))
	if errors.Is(err, pgx.ErrNoRows) {
		return nil
	}
	if err != nil {
		return err
	}
	n, err := s.q.RevokeSession(ctx, sqlc.RevokeSessionParams{ID: rt.SessionID, UserID: rt.UserID, RevokeReason: ptr("logout")})
	if err != nil {
		return err
	}
	if n > 0 {
		s.audit.RecordBestEffort(ctx, s.q, audit.Entry{ActorID: audit.Ptr(rt.UserID), Action: audit.AuthLogout, TargetType: "session", TargetID: rt.SessionID.String()})
	}
	return nil
}

// ------------------------------------------------------ email verification

func (s *Service) VerifyEmail(ctx context.Context, raw string) (sqlc.User, error) {
	if raw == "" {
		return sqlc.User{}, ErrInvalidToken
	}
	var u sqlc.User
	err := database.WithTx(ctx, s.pool, func(q *sqlc.Queries) error {
		uid, err := q.ConsumeOneTimeToken(ctx, sqlc.ConsumeOneTimeTokenParams{TokenHash: token.Hash(raw), Purpose: purposeVerify})
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrInvalidToken
		}
		if err != nil {
			return err
		}
		if u, err = q.MarkEmailVerified(ctx, uid); err != nil {
			return err
		}
		if err := s.audit.Record(ctx, q, audit.Entry{ActorID: audit.Ptr(uid), Action: audit.AuthEmailVerified, TargetType: "user", TargetID: uid.String()}); err != nil {
			return err
		}
		if s.onVerified != nil {
			return s.onVerified(ctx, q, u)
		}
		return nil
	})
	return u, err
}

func (s *Service) ResendVerification(ctx context.Context, userID uuid.UUID) error {
	u, err := s.q.GetUserByID(ctx, userID)
	if err != nil {
		return err
	}
	if u.EmailVerifiedAt != nil {
		return nil
	}
	ok, err := s.allowEmail(ctx, "verify-resend:"+userID.String(), 5, time.Hour)
	if err != nil {
		return err
	}
	if !ok {
		return ErrTooManyEmails
	}
	var raw string
	err = database.WithTx(ctx, s.pool, func(q *sqlc.Queries) error {
		if err := q.InvalidateOneTimeTokens(ctx, sqlc.InvalidateOneTimeTokensParams{UserID: userID, Purpose: purposeVerify}); err != nil {
			return err
		}
		raw, err = s.newOneTimeToken(ctx, q, userID, purposeVerify, s.cfg.VerifyTTL)
		return err
	})
	if err != nil {
		return err
	}
	s.send(ctx, emailVerify(lang(u.Locale), u.Email, u.FullName, s.link("/verify-email", raw)))
	return nil
}

// --------------------------------------------------------- password reset

// ForgotPassword never reveals whether the email is registered.
func (s *Service) ForgotPassword(ctx context.Context, email string) error {
	email = validate.NormalizeEmail(email)
	v := validate.New()
	v.Email("email", email)
	if err := v.Err(); err != nil {
		return err
	}
	u, err := s.q.GetUserByEmail(ctx, email)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil
	}
	if err != nil {
		return err
	}
	if u.Status != auth.StatusActive {
		return nil
	}
	if ok, _ := s.allowEmail(ctx, "reset:"+u.ID.String(), 3, time.Hour); !ok {
		return nil // silently drop to keep the response uniform
	}
	var raw string
	err = database.WithTx(ctx, s.pool, func(q *sqlc.Queries) error {
		if err := q.InvalidateOneTimeTokens(ctx, sqlc.InvalidateOneTimeTokensParams{UserID: u.ID, Purpose: purposeReset}); err != nil {
			return err
		}
		if raw, err = s.newOneTimeToken(ctx, q, u.ID, purposeReset, s.cfg.ResetTTL); err != nil {
			return err
		}
		return s.audit.Record(ctx, q, audit.Entry{ActorID: audit.Ptr(u.ID), Action: audit.AuthPasswordResetReq, TargetType: "user", TargetID: u.ID.String()})
	})
	if err != nil {
		return err
	}
	s.send(ctx, emailReset(lang(u.Locale), u.Email, u.FullName, s.link("/reset-password", raw)))
	return nil
}

// ResetPassword sets a new password and signs the user out everywhere.
// Following a reset link proves inbox ownership, so the email is marked verified.
func (s *Service) ResetPassword(ctx context.Context, raw, newPassword string) error {
	v := validate.New()
	v.Password("password", newPassword)
	if err := v.Err(); err != nil {
		return err
	}
	if raw == "" {
		return ErrInvalidToken
	}
	hash, err := s.hasher.Hash(newPassword)
	if err != nil {
		return err
	}
	var u sqlc.User
	err = database.WithTx(ctx, s.pool, func(q *sqlc.Queries) error {
		uid, err := q.ConsumeOneTimeToken(ctx, sqlc.ConsumeOneTimeTokenParams{TokenHash: token.Hash(raw), Purpose: purposeReset})
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrInvalidToken
		}
		if err != nil {
			return err
		}
		if err := q.UpdateUserPassword(ctx, sqlc.UpdateUserPasswordParams{ID: uid, PasswordHash: hash}); err != nil {
			return err
		}
		if u, err = q.MarkEmailVerified(ctx, uid); err != nil {
			return err
		}
		if _, err := q.RevokeUserSessions(ctx, sqlc.RevokeUserSessionsParams{UserID: uid, RevokeReason: ptr("password_reset")}); err != nil {
			return err
		}
		return s.audit.Record(ctx, q, audit.Entry{ActorID: audit.Ptr(uid), Action: audit.AuthPasswordReset, TargetType: "user", TargetID: uid.String()})
	})
	if err != nil {
		return err
	}
	_ = s.limits.Reset(ctx, "login-fail:"+u.Email)
	s.send(ctx, emailPasswordChanged(lang(u.Locale), u.Email, u.FullName, s.cfg.AppBaseURL))
	return nil
}

// ChangePassword requires the current password and signs out all other sessions.
func (s *Service) ChangePassword(ctx context.Context, p auth.Principal, current, next string) error {
	u, err := s.q.GetUserByID(ctx, p.UserID)
	if err != nil {
		return err
	}
	v := validate.New()
	if _, err := s.hasher.Verify(current, u.PasswordHash); err != nil {
		v.Fail("current_password", "Joriy parol noto'g'ri")
	}
	v.Password("new_password", next)
	v.Check(current != next, "new_password", "Yangi parol eskisidan farq qilishi kerak")
	if err := v.Err(); err != nil {
		return err
	}
	hash, err := s.hasher.Hash(next)
	if err != nil {
		return err
	}
	err = database.WithTx(ctx, s.pool, func(q *sqlc.Queries) error {
		if err := q.UpdateUserPassword(ctx, sqlc.UpdateUserPasswordParams{ID: u.ID, PasswordHash: hash}); err != nil {
			return err
		}
		if _, err := q.RevokeUserSessions(ctx, sqlc.RevokeUserSessionsParams{UserID: u.ID, RevokeReason: ptr("password_changed"), KeepID: &p.SessionID}); err != nil {
			return err
		}
		return s.audit.Record(ctx, q, audit.Entry{ActorID: audit.Ptr(u.ID), Action: audit.AuthPasswordChanged, TargetType: "user", TargetID: u.ID.String()})
	})
	if err != nil {
		return err
	}
	s.send(ctx, emailPasswordChanged(lang(u.Locale), u.Email, u.FullName, s.cfg.AppBaseURL))
	return nil
}

// ---------------------------------------------------------------- sessions

type Session struct {
	ID         uuid.UUID `json:"id"`
	UserAgent  string    `json:"user_agent"`
	IP         string    `json:"ip"`
	CreatedAt  time.Time `json:"created_at"`
	LastUsedAt time.Time `json:"last_used_at"`
	Current    bool      `json:"current"`
}

func (s *Service) ListSessions(ctx context.Context, p auth.Principal) ([]Session, error) {
	rows, err := s.q.ListActiveSessions(ctx, p.UserID)
	if err != nil {
		return nil, err
	}
	out := make([]Session, 0, len(rows))
	for _, r := range rows {
		out = append(out, Session{ID: r.ID, UserAgent: r.UserAgent, IP: r.Ip, CreatedAt: r.CreatedAt, LastUsedAt: r.LastUsedAt, Current: r.ID == p.SessionID})
	}
	return out, nil
}

func (s *Service) RevokeSession(ctx context.Context, p auth.Principal, id uuid.UUID) error {
	n, err := s.q.RevokeSession(ctx, sqlc.RevokeSessionParams{ID: id, UserID: p.UserID, RevokeReason: ptr("revoked_by_user")})
	if err != nil {
		return err
	}
	if n == 0 {
		return ErrSessionNotFound
	}
	s.audit.RecordBestEffort(ctx, s.q, audit.Entry{ActorID: audit.Ptr(p.UserID), Action: audit.AuthSessionRevoked, TargetType: "session", TargetID: id.String()})
	return nil
}

func (s *Service) RevokeOtherSessions(ctx context.Context, p auth.Principal) (int64, error) {
	n, err := s.q.RevokeUserSessions(ctx, sqlc.RevokeUserSessionsParams{UserID: p.UserID, RevokeReason: ptr("revoked_by_user"), KeepID: &p.SessionID})
	if err != nil {
		return 0, err
	}
	s.audit.RecordBestEffort(ctx, s.q, audit.Entry{ActorID: audit.Ptr(p.UserID), Action: audit.AuthOtherSessionsRevoke, TargetType: "user", TargetID: p.UserID.String(), Metadata: map[string]any{"count": n}})
	return n, nil
}

// CleanupExpired deletes auth rows that can no longer be used. Run periodically.
func (s *Service) CleanupExpired(ctx context.Context) error {
	return s.q.DeleteExpiredAuthData(ctx)
}

// ----------------------------------------------------------------- helpers

func (s *Service) newOneTimeToken(ctx context.Context, q *sqlc.Queries, userID uuid.UUID, purpose string, ttl time.Duration) (string, error) {
	raw, err := token.Opaque()
	if err != nil {
		return "", err
	}
	_, err = q.CreateOneTimeToken(ctx, sqlc.CreateOneTimeTokenParams{UserID: userID, Purpose: purpose, TokenHash: token.Hash(raw), ExpiresAt: s.now().Add(ttl)})
	return raw, err
}

func (s *Service) allowEmail(ctx context.Context, key string, limit int64, window time.Duration) (bool, error) {
	n, _, err := s.limits.Hit(ctx, "email:"+key, window)
	if err != nil {
		s.log.WarnContext(ctx, "email limiter unavailable", "err", err)
		return true, nil
	}
	return n <= limit, nil
}

// link builds a frontend URL carrying a single-use, short-lived token that
// the page POSTs back to the API.
func (s *Service) link(path, raw string) string {
	return fmt.Sprintf("%s%s?token=%s", s.cfg.AppBaseURL, path, raw)
}

func (s *Service) send(ctx context.Context, m mailer.Message) {
	ctx = context.WithoutCancel(ctx)
	s.sendBg(func() {
		sendCtx, cancel := context.WithTimeout(ctx, 30*time.Second)
		defer cancel()
		if err := s.mail.Send(sendCtx, m); err != nil {
			s.log.ErrorContext(sendCtx, "email send failed", "subject", m.Subject, "err", err)
		}
	})
}

func ptr[T any](v T) *T { return &v }
