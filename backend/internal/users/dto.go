package users

import (
	"crypto/sha256"
	"encoding/hex"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/google/uuid"

	"github.com/topamiz/topamiz/backend/internal/platform/database/sqlc"
)

// Me is the private view of the signed-in user. It is the only DTO that
// carries email and phone, and is returned only to the user themselves.
type Me struct {
	ID            uuid.UUID `json:"id"`
	Email         string    `json:"email"`
	FullName      string    `json:"full_name"`
	Phone         *string   `json:"phone"`
	EmailVerified bool      `json:"email_verified"`
	PhoneVerified bool      `json:"phone_verified"`
	Role          string    `json:"role"`
	Status        string    `json:"status"`
	AvatarURL     *string   `json:"avatar_url"`
	Locale        string    `json:"locale"`
	CreatedAt     time.Time `json:"created_at"`
}

// PublicProfile is what other users may see. No contact data.
type PublicProfile struct {
	ID            uuid.UUID `json:"id"`
	DisplayName   string    `json:"display_name"`
	AvatarURL     *string   `json:"avatar_url"`
	EmailVerified bool      `json:"email_verified"`
	PhoneVerified bool      `json:"phone_verified"`
	MemberSince   time.Time `json:"member_since"`
}

// AdminUser is the moderation view. Phone is intentionally omitted;
// investigations that need it get a dedicated, audited endpoint later.
type AdminUser struct {
	ID            uuid.UUID  `json:"id"`
	Email         string     `json:"email"`
	FullName      string     `json:"full_name"`
	Role          string     `json:"role"`
	Status        string     `json:"status"`
	EmailVerified bool       `json:"email_verified"`
	PhoneVerified bool       `json:"phone_verified"`
	AvatarURL     *string    `json:"avatar_url"`
	LastLoginAt   *time.Time `json:"last_login_at"`
	CreatedAt     time.Time  `json:"created_at"`
}

func ToMe(u sqlc.User) Me {
	return Me{
		ID: u.ID, Email: u.Email, FullName: u.FullName, Phone: u.Phone,
		EmailVerified: u.EmailVerifiedAt != nil, PhoneVerified: u.PhoneVerifiedAt != nil,
		Role: u.Role, Status: u.Status, AvatarURL: avatarURL(u), Locale: u.Locale, CreatedAt: u.CreatedAt,
	}
}

func ToPublic(u sqlc.User) PublicProfile {
	return PublicProfile{
		ID: u.ID, DisplayName: DisplayName(u.FullName), AvatarURL: avatarURL(u),
		EmailVerified: u.EmailVerifiedAt != nil, PhoneVerified: u.PhoneVerifiedAt != nil,
		MemberSince: u.CreatedAt,
	}
}

func ToAdmin(u sqlc.User) AdminUser {
	return AdminUser{
		ID: u.ID, Email: u.Email, FullName: u.FullName, Role: u.Role, Status: u.Status,
		EmailVerified: u.EmailVerifiedAt != nil, PhoneVerified: u.PhoneVerifiedAt != nil,
		AvatarURL: avatarURL(u), LastLoginAt: u.LastLoginAt, CreatedAt: u.CreatedAt,
	}
}

// DisplayName shortens "Ali Valiyev" to "Ali V." for public pages.
func DisplayName(full string) string {
	parts := strings.Fields(full)
	if len(parts) == 0 {
		return ""
	}
	if len(parts) == 1 {
		return parts[0]
	}
	r, _ := utf8.DecodeRuneInString(parts[len(parts)-1])
	return parts[0] + " " + strings.ToUpper(string(r)) + "."
}

// avatarURL is relative to the API origin. The version query busts caches
// when the avatar changes without exposing the storage key.
func avatarURL(u sqlc.User) *string {
	if u.AvatarKey == nil {
		return nil
	}
	sum := sha256.Sum256([]byte(*u.AvatarKey))
	s := "/api/v1/users/" + u.ID.String() + "/avatar?v=" + hex.EncodeToString(sum[:4])
	return &s
}
