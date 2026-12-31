// Package users manages profiles, avatars and administrative user control.
package users

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"strings"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/topamiz/topamiz/backend/internal/platform/audit"
	"github.com/topamiz/topamiz/backend/internal/platform/auth"
	"github.com/topamiz/topamiz/backend/internal/platform/database"
	"github.com/topamiz/topamiz/backend/internal/platform/database/sqlc"
	"github.com/topamiz/topamiz/backend/internal/platform/httpx"
	"github.com/topamiz/topamiz/backend/internal/platform/i18n"
	"github.com/topamiz/topamiz/backend/internal/platform/imaging"
	"github.com/topamiz/topamiz/backend/internal/platform/storage"
	"github.com/topamiz/topamiz/backend/internal/platform/token"
	"github.com/topamiz/topamiz/backend/internal/platform/validate"
)

var (
	ErrUserNotFound   = httpx.NewError(http.StatusNotFound, "user_not_found", "Foydalanuvchi topilmadi")
	ErrAvatarNotFound = httpx.NewError(http.StatusNotFound, "avatar_not_found", "Rasm topilmadi")
	ErrSelfChange     = httpx.NewError(http.StatusForbidden, "self_change_forbidden", "O'z hisobingiz rolini yoki holatini o'zgartira olmaysiz")
)

// AvatarMaxBytes is the upload limit for avatars.
const AvatarMaxBytes = 5 << 20

var avatarOpts = imaging.Options{MaxBytes: AvatarMaxBytes, MaxSide: 512, MinSide: 64, Quality: 85}

type Service struct {
	pool      *pgxpool.Pool
	q         *sqlc.Queries
	store     storage.Storage
	audit     *audit.Recorder
	log       *slog.Logger
	bootstrap []string // normalized BOOTSTRAP_ADMIN_EMAILS
}

func NewService(pool *pgxpool.Pool, store storage.Storage, rec *audit.Recorder, log *slog.Logger) *Service {
	return &Service{pool: pool, q: sqlc.New(pool), store: store, audit: rec, log: log}
}

func (s *Service) get(ctx context.Context, id uuid.UUID) (sqlc.User, error) {
	u, err := s.q.GetUserByID(ctx, id)
	if errors.Is(err, pgx.ErrNoRows) {
		return sqlc.User{}, ErrUserNotFound
	}
	return u, err
}

func (s *Service) Me(ctx context.Context, p auth.Principal) (sqlc.User, error) {
	return s.get(ctx, p.UserID)
}

type ProfileInput struct {
	FullName string
	Phone    *string // nil or "" removes the phone
}

func (s *Service) UpdateProfile(ctx context.Context, p auth.Principal, in ProfileInput) (sqlc.User, error) {
	v := validate.New()
	name := strings.Join(strings.Fields(in.FullName), " ")
	v.Required("full_name", name)
	v.Length("full_name", name, 2, 100)
	var phone *string
	if in.Phone != nil && strings.TrimSpace(*in.Phone) != "" {
		n := validate.NormalizePhone(*in.Phone)
		v.UzPhone("phone", n)
		phone = &n
	}
	if err := v.Err(); err != nil {
		return sqlc.User{}, err
	}
	var u sqlc.User
	err := database.WithTx(ctx, s.pool, func(q *sqlc.Queries) error {
		var err error
		u, err = q.UpdateUserProfile(ctx, sqlc.UpdateUserProfileParams{ID: p.UserID, FullName: name, Phone: phone})
		if isUnique(err) {
			// Deliberately vague: do not confirm that another account owns this number.
			return httpx.Validation(map[string]string{"phone": "Bu raqamni ishlatib bo'lmaydi"})
		}
		if err != nil {
			return err
		}
		// Field names only: never write the phone number itself to the audit log.
		return s.audit.Record(ctx, q, audit.Entry{ActorID: audit.Ptr(p.UserID), Action: audit.UserProfileUpdated, TargetType: "user", TargetID: p.UserID.String(),
			Metadata: map[string]any{"fields": []string{"full_name", "phone"}}})
	})
	return u, err
}

var ErrBadImage = httpx.NewError(http.StatusUnprocessableEntity, "invalid_image", "Rasm JPEG, PNG yoki WebP formatida, kamida 64×64 piksel va 5 MB dan kichik bo'lishi kerak")

func (s *Service) SetAvatar(ctx context.Context, p auth.Principal, r io.Reader) (sqlc.User, error) {
	data, err := imaging.Normalize(r, avatarOpts)
	if err != nil {
		if errors.Is(err, imaging.ErrTooLarge) || errors.Is(err, imaging.ErrUnsupported) || errors.Is(err, imaging.ErrDimensions) {
			return sqlc.User{}, ErrBadImage
		}
		return sqlc.User{}, err
	}
	old, err := s.get(ctx, p.UserID)
	if err != nil {
		return sqlc.User{}, err
	}
	suffix, err := token.Opaque()
	if err != nil {
		return sqlc.User{}, err
	}
	key := fmt.Sprintf("avatars/%s/%s.jpg", p.UserID, suffix[:16])
	if err := s.store.Put(ctx, key, bytes.NewReader(data), int64(len(data)), "image/jpeg"); err != nil {
		return sqlc.User{}, fmt.Errorf("store avatar: %w", err)
	}
	u, err := s.q.UpdateUserAvatar(ctx, sqlc.UpdateUserAvatarParams{ID: p.UserID, AvatarKey: &key})
	if err != nil {
		_ = s.store.Delete(ctx, key)
		return sqlc.User{}, err
	}
	s.deleteObject(ctx, old.AvatarKey)
	s.audit.RecordBestEffort(ctx, s.q, audit.Entry{ActorID: audit.Ptr(p.UserID), Action: audit.UserAvatarUpdated, TargetType: "user", TargetID: p.UserID.String()})
	return u, nil
}

func (s *Service) DeleteAvatar(ctx context.Context, p auth.Principal) (sqlc.User, error) {
	old, err := s.get(ctx, p.UserID)
	if err != nil {
		return sqlc.User{}, err
	}
	u, err := s.q.UpdateUserAvatar(ctx, sqlc.UpdateUserAvatarParams{ID: p.UserID, AvatarKey: nil})
	if err != nil {
		return sqlc.User{}, err
	}
	s.deleteObject(ctx, old.AvatarKey)
	return u, nil
}

func (s *Service) deleteObject(ctx context.Context, key *string) {
	if key == nil {
		return
	}
	if err := s.store.Delete(ctx, *key); err != nil {
		s.log.WarnContext(ctx, "delete old object failed", "err", err)
	}
}

// Public returns a user's public profile. Blocked users are hidden.
func (s *Service) Public(ctx context.Context, id uuid.UUID) (sqlc.User, error) {
	u, err := s.get(ctx, id)
	if err != nil {
		return sqlc.User{}, err
	}
	if u.Status == auth.StatusBlocked {
		return sqlc.User{}, ErrUserNotFound
	}
	return u, nil
}

// PublicProfiles returns public profiles keyed by user id. Blocked or
// missing users are absent from the map. Other modules use this instead of
// reading the users table.
func (s *Service) PublicProfiles(ctx context.Context, ids []uuid.UUID) (map[uuid.UUID]PublicProfile, error) {
	out := make(map[uuid.UUID]PublicProfile, len(ids))
	if len(ids) == 0 {
		return out, nil
	}
	rows, err := s.q.GetUsersByIDs(ctx, ids)
	if err != nil {
		return nil, err
	}
	for _, u := range rows {
		if u.Status != auth.StatusBlocked {
			out[u.ID] = ToPublic(u)
		}
	}
	return out, nil
}

// Recipient is where and how to email a user. Only for server-side
// notifications; never returned by an API.
type Recipient struct {
	Email    string
	FullName string
	Locale   string
}

// Recipients returns contact details for active users with a verified
// email; others are absent from the map.
func (s *Service) Recipients(ctx context.Context, ids []uuid.UUID) (map[uuid.UUID]Recipient, error) {
	out := make(map[uuid.UUID]Recipient, len(ids))
	if len(ids) == 0 {
		return out, nil
	}
	rows, err := s.q.GetUsersByIDs(ctx, ids)
	if err != nil {
		return nil, err
	}
	for _, u := range rows {
		if u.Status == auth.StatusActive && u.EmailVerifiedAt != nil {
			out[u.ID] = Recipient{Email: u.Email, FullName: u.FullName, Locale: u.Locale}
		}
	}
	return out, nil
}

// SetLocale stores the preferred language for emails and notifications.
func (s *Service) SetLocale(ctx context.Context, p auth.Principal, locale string) (sqlc.User, error) {
	v := validate.New()
	v.Check(i18n.Valid(locale), "locale", "Noma'lum til")
	if err := v.Err(); err != nil {
		return sqlc.User{}, err
	}
	return s.q.SetUserLocale(ctx, sqlc.SetUserLocaleParams{ID: p.UserID, Locale: locale})
}

func (s *Service) Avatar(ctx context.Context, id uuid.UUID) (*storage.Object, error) {
	u, err := s.Public(ctx, id)
	if err != nil {
		return nil, err
	}
	if u.AvatarKey == nil {
		return nil, ErrAvatarNotFound
	}
	obj, err := s.store.Get(ctx, *u.AvatarKey)
	if errors.Is(err, storage.ErrNotFound) {
		return nil, ErrAvatarNotFound
	}
	return obj, err
}

// ------------------------------------------------------------------ admin

type ListFilter struct {
	Query    string
	Role     string
	Status   string
	Page     int
	PageSize int
}

type Page[T any] struct {
	Items    []T   `json:"items"`
	Total    int64 `json:"total"`
	Page     int   `json:"page"`
	PageSize int   `json:"page_size"`
}

func (s *Service) List(ctx context.Context, f ListFilter) (Page[AdminUser], error) {
	f.Page = max(f.Page, 1)
	if f.PageSize <= 0 || f.PageSize > 100 {
		f.PageSize = 20
	}
	q := strings.TrimSpace(f.Query)
	// ILIKE wildcards in user input are escaped so "%" cannot match everything.
	q = strings.NewReplacer(`\`, `\\`, `%`, `\%`, `_`, `\_`).Replace(q)
	args := struct{ query, role, status *string }{nilIfEmpty(q), nilIfEmpty(f.Role), nilIfEmpty(f.Status)}

	rows, err := s.q.ListUsers(ctx, sqlc.ListUsersParams{Query: args.query, Role: args.role, Status: args.status, Limit: int32(f.PageSize), Offset: int32((f.Page - 1) * f.PageSize)})
	if err != nil {
		return Page[AdminUser]{}, err
	}
	total, err := s.q.CountUsers(ctx, sqlc.CountUsersParams{Query: args.query, Role: args.role, Status: args.status})
	if err != nil {
		return Page[AdminUser]{}, err
	}
	items := make([]AdminUser, 0, len(rows))
	for _, u := range rows {
		items = append(items, ToAdmin(u))
	}
	return Page[AdminUser]{Items: items, Total: total, Page: f.Page, PageSize: f.PageSize}, nil
}

// ChangeRole is admin-only (enforced by the router) and audited.
func (s *Service) ChangeRole(ctx context.Context, actor auth.Principal, id uuid.UUID, role string) (sqlc.User, error) {
	if !auth.Role(role).Valid() {
		return sqlc.User{}, httpx.Validation(map[string]string{"role": "Noma'lum rol"})
	}
	if actor.UserID == id {
		return sqlc.User{}, ErrSelfChange
	}
	var u sqlc.User
	err := database.WithTx(ctx, s.pool, func(q *sqlc.Queries) error {
		before, err := q.GetUserByID(ctx, id)
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrUserNotFound
		}
		if err != nil {
			return err
		}
		if before.Status == "deleted" { // anonymized: nothing left to manage
			return ErrUserNotFound
		}
		if u, err = q.UpdateUserRole(ctx, sqlc.UpdateUserRoleParams{ID: id, Role: role}); err != nil {
			return err
		}
		return s.audit.Record(ctx, q, audit.Entry{ActorID: audit.Ptr(actor.UserID), Action: audit.AdminUserRoleChanged, TargetType: "user", TargetID: id.String(),
			Metadata: map[string]any{"from": before.Role, "to": role}})
	})
	return u, err
}

// ChangeStatus suspends, blocks or reactivates a user. Moderators may act
// only on regular users. Deactivation revokes all of the user's sessions.
func (s *Service) ChangeStatus(ctx context.Context, actor auth.Principal, id uuid.UUID, status, reason string) (sqlc.User, error) {
	v := validate.New()
	v.Check(status == auth.StatusActive || status == auth.StatusSuspended || status == auth.StatusBlocked, "status", "Noma'lum holat")
	reason = strings.TrimSpace(reason)
	if status != auth.StatusActive {
		v.Required("reason", reason)
	}
	v.Length("reason", reason, 0, 500)
	if err := v.Err(); err != nil {
		return sqlc.User{}, err
	}
	if actor.UserID == id {
		return sqlc.User{}, ErrSelfChange
	}
	var u sqlc.User
	err := database.WithTx(ctx, s.pool, func(q *sqlc.Queries) error {
		before, err := q.GetUserByID(ctx, id)
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrUserNotFound
		}
		if err != nil {
			return err
		}
		if before.Status == "deleted" { // anonymized: nothing left to manage
			return ErrUserNotFound
		}
		if actor.Role != auth.RoleAdmin && auth.Role(before.Role) != auth.RoleUser {
			return auth.ErrForbidden
		}
		if u, err = q.UpdateUserStatus(ctx, sqlc.UpdateUserStatusParams{ID: id, Status: status}); err != nil {
			return err
		}
		if status != auth.StatusActive {
			r := "account_" + status
			if _, err := q.RevokeUserSessions(ctx, sqlc.RevokeUserSessionsParams{UserID: id, RevokeReason: &r}); err != nil {
				return err
			}
		}
		return s.audit.Record(ctx, q, audit.Entry{ActorID: audit.Ptr(actor.UserID), Action: audit.AdminUserStatusChanged, TargetType: "user", TargetID: id.String(),
			Metadata: map[string]any{"from": before.Status, "to": status, "reason": reason}})
	})
	return u, err
}

func nilIfEmpty(s string) *string {
	if strings.TrimSpace(s) == "" {
		return nil
	}
	return &s
}

func isUnique(err error) bool {
	var pgErr *pgconn.PgError
	return errors.As(err, &pgErr) && pgErr.Code == "23505"
}

// Stats counts accounts for the admin dashboard.
type Stats struct {
	Total     int `json:"total"`
	New7d     int `json:"new_7d"`
	Suspended int `json:"suspended"`
	Blocked   int `json:"blocked"`
	Staff     int `json:"staff"`
}

func (s *Service) Stats(ctx context.Context) (Stats, error) {
	r, err := s.q.UserStats(ctx)
	return Stats{Total: int(r.Total), New7d: int(r.New7d), Suspended: int(r.Suspended), Blocked: int(r.Blocked), Staff: int(r.Staff)}, err
}
