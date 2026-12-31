package identity

import (
	"errors"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"

	"github.com/topamiz/topamiz/backend/internal/platform/auth"
	"github.com/topamiz/topamiz/backend/internal/platform/httpx"
	"github.com/topamiz/topamiz/backend/internal/platform/i18n"
	"github.com/topamiz/topamiz/backend/internal/platform/ratelimit"
	"github.com/topamiz/topamiz/backend/internal/users"
)

// RefreshCookie holds the refresh token. It is HttpOnly (no JS access),
// SameSite=Strict and scoped to the auth routes only.
const RefreshCookie = "topamiz_rt"

const cookiePath = "/api/v1/auth"

type CookieConfig struct {
	Secure bool
	Domain string
}

type Handler struct {
	svc            *Service
	authn          *auth.Authenticator
	limits         ratelimit.Store
	cookie         CookieConfig
	allowedOrigins []string
}

func NewHandler(svc *Service, authn *auth.Authenticator, limits ratelimit.Store, cookie CookieConfig, allowedOrigins []string) *Handler {
	return &Handler{svc: svc, authn: authn, limits: limits, cookie: cookie, allowedOrigins: allowedOrigins}
}

// Routes mounts under /api/v1/auth.
func (h *Handler) Routes(r chi.Router) {
	strict := ratelimit.PerIPStrict(h.limits, "auth-strict", 10, 15*time.Minute) // register, forgot
	login := ratelimit.PerIPStrict(h.limits, "auth-login", 20, 15*time.Minute)
	normal := ratelimit.PerIP(h.limits, "auth", 60, time.Minute)
	csrf := httpx.RequireTrustedOrigin(h.allowedOrigins)

	r.With(strict).Post("/register", h.register)
	r.With(login).Post("/login", h.login)
	r.With(normal, csrf).Post("/refresh", h.refresh)
	r.With(normal, csrf).Post("/logout", h.logout)
	r.With(normal).Post("/verify-email", h.verifyEmail)
	r.With(strict).Post("/forgot-password", h.forgotPassword)
	r.With(normal).Post("/reset-password", h.resetPassword)

	r.Group(func(r chi.Router) {
		r.Use(h.authn.Required, normal)
		r.Post("/resend-verification", h.resendVerification)
		r.Post("/change-password", h.changePassword)
		r.Post("/delete-account", h.deleteAccount)
		r.Get("/sessions", h.listSessions)
		r.Delete("/sessions/{id}", h.revokeSession)
		r.Post("/sessions/revoke-others", h.revokeOthers)
	})
}

type messageResponse struct {
	Message string `json:"message"`
}

type authResponse struct {
	AccessToken string    `json:"access_token"`
	TokenType   string    `json:"token_type"`
	ExpiresAt   time.Time `json:"expires_at"`
	User        users.Me  `json:"user"`
}

func (h *Handler) register(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Email    string `json:"email"`
		Password string `json:"password"`
		FullName string `json:"full_name"`
	}
	if err := httpx.DecodeJSON(r, &in); err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	t, err := h.svc.Register(r.Context(), RegisterInput{Email: in.Email, Password: in.Password, FullName: in.FullName})
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	if t == nil {
		// Email already registered: the owner got an email; no session.
		httpx.JSON(w, http.StatusAccepted, messageResponse{i18n.TC(r.Context(), "Ushbu email bo'yicha ko'rsatmalarni emailingizga yubordik")})
		return
	}
	h.writeTokensStatus(w, http.StatusCreated, t)
}

func (h *Handler) login(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Email    string `json:"email"`
		Password string `json:"password"`
	}
	if err := httpx.DecodeJSON(r, &in); err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	t, err := h.svc.Login(r.Context(), LoginInput{Email: in.Email, Password: in.Password})
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	h.writeTokens(w, t)
}

func (h *Handler) refresh(w http.ResponseWriter, r *http.Request) {
	raw := readCookie(r)
	t, err := h.svc.Refresh(r.Context(), raw)
	if err != nil {
		if !errors.Is(err, ErrRefreshRace) {
			h.clearCookie(w)
		}
		httpx.WriteError(w, r, err)
		return
	}
	h.writeTokens(w, t)
}

func (h *Handler) logout(w http.ResponseWriter, r *http.Request) {
	if err := h.svc.Logout(r.Context(), readCookie(r)); err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	h.clearCookie(w)
	w.WriteHeader(http.StatusNoContent)
}

func (h *Handler) verifyEmail(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Token string `json:"token"`
	}
	if err := httpx.DecodeJSON(r, &in); err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	u, err := h.svc.VerifyEmail(r.Context(), in.Token)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	httpx.JSON(w, http.StatusOK, struct {
		Message string `json:"message"`
		Email   string `json:"email"`
	}{"Email tasdiqlandi", u.Email})
}

func (h *Handler) resendVerification(w http.ResponseWriter, r *http.Request) {
	if err := h.svc.ResendVerification(r.Context(), auth.MustPrincipal(r.Context()).UserID); err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	httpx.JSON(w, http.StatusAccepted, messageResponse{i18n.TC(r.Context(), "Tasdiqlash havolasi qayta yuborildi")})
}

func (h *Handler) forgotPassword(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Email string `json:"email"`
	}
	if err := httpx.DecodeJSON(r, &in); err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	if err := h.svc.ForgotPassword(r.Context(), in.Email); err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	httpx.JSON(w, http.StatusAccepted, messageResponse{i18n.TC(r.Context(), "Agar bu email ro'yxatdan o'tgan bo'lsa, parolni tiklash havolasi yuborildi")})
}

func (h *Handler) resetPassword(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Token    string `json:"token"`
		Password string `json:"password"`
	}
	if err := httpx.DecodeJSON(r, &in); err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	if err := h.svc.ResetPassword(r.Context(), in.Token, in.Password); err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	h.clearCookie(w)
	w.WriteHeader(http.StatusNoContent)
}

func (h *Handler) changePassword(w http.ResponseWriter, r *http.Request) {
	var in struct {
		CurrentPassword string `json:"current_password"`
		NewPassword     string `json:"new_password"`
	}
	if err := httpx.DecodeJSON(r, &in); err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	if err := h.svc.ChangePassword(r.Context(), auth.MustPrincipal(r.Context()), in.CurrentPassword, in.NewPassword); err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *Handler) deleteAccount(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Password string `json:"password"`
	}
	if err := httpx.DecodeJSON(r, &in); err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	if err := h.svc.DeleteAccount(r.Context(), auth.MustPrincipal(r.Context()), in.Password); err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	h.clearCookie(w)
	w.WriteHeader(http.StatusNoContent)
}

func (h *Handler) listSessions(w http.ResponseWriter, r *http.Request) {
	list, err := h.svc.ListSessions(r.Context(), auth.MustPrincipal(r.Context()))
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	httpx.JSON(w, http.StatusOK, struct {
		Items []Session `json:"items"`
	}{list})
}

func (h *Handler) revokeSession(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		httpx.WriteError(w, r, ErrSessionNotFound)
		return
	}
	p := auth.MustPrincipal(r.Context())
	if err := h.svc.RevokeSession(r.Context(), p, id); err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	if id == p.SessionID {
		h.clearCookie(w)
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *Handler) revokeOthers(w http.ResponseWriter, r *http.Request) {
	n, err := h.svc.RevokeOtherSessions(r.Context(), auth.MustPrincipal(r.Context()))
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	httpx.JSON(w, http.StatusOK, struct {
		Revoked int64 `json:"revoked"`
	}{n})
}

func (h *Handler) writeTokens(w http.ResponseWriter, t *Tokens) {
	h.writeTokensStatus(w, http.StatusOK, t)
}

func (h *Handler) writeTokensStatus(w http.ResponseWriter, status int, t *Tokens) {
	http.SetCookie(w, &http.Cookie{
		Name: RefreshCookie, Value: t.RefreshToken, Path: cookiePath, Domain: h.cookie.Domain,
		Expires: t.RefreshExpiresAt, MaxAge: int(time.Until(t.RefreshExpiresAt).Seconds()),
		HttpOnly: true, Secure: h.cookie.Secure, SameSite: http.SameSiteStrictMode,
	})
	w.Header().Set("Cache-Control", "no-store")
	httpx.JSON(w, status, authResponse{AccessToken: t.AccessToken, TokenType: "Bearer", ExpiresAt: t.AccessExpiresAt, User: users.ToMe(t.User)})
}

func (h *Handler) clearCookie(w http.ResponseWriter) {
	http.SetCookie(w, &http.Cookie{
		Name: RefreshCookie, Value: "", Path: cookiePath, Domain: h.cookie.Domain,
		MaxAge: -1, Expires: time.Unix(0, 0), HttpOnly: true, Secure: h.cookie.Secure, SameSite: http.SameSiteStrictMode,
	})
}

func readCookie(r *http.Request) string {
	c, err := r.Cookie(RefreshCookie)
	if err != nil {
		return ""
	}
	return c.Value
}
