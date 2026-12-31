package users

import (
	"io"
	"net/http"
	"strconv"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"

	"github.com/topamiz/topamiz/backend/internal/platform/auth"
	"github.com/topamiz/topamiz/backend/internal/platform/httpx"
	"github.com/topamiz/topamiz/backend/internal/platform/ratelimit"
)

type Handler struct {
	svc    *Service
	authn  *auth.Authenticator
	limits ratelimit.Store
}

func NewHandler(svc *Service, authn *auth.Authenticator, limits ratelimit.Store) *Handler {
	return &Handler{svc: svc, authn: authn, limits: limits}
}

// Routes mounts /me, /users and /admin/users under /api/v1.
func (h *Handler) Routes(r chi.Router) {
	r.Group(func(r chi.Router) {
		r.Use(h.authn.Required)
		r.Get("/me", h.me)
		r.Patch("/me", h.updateMe)
		r.Put("/me/locale", h.putLocale)
		r.With(ratelimit.PerIP(h.limits, "avatar", 20, time.Hour)).Put("/me/avatar", h.putAvatar)
		r.Delete("/me/avatar", h.deleteAvatar)
	})

	r.Get("/users/{id}", h.publicProfile)
	r.Get("/users/{id}/avatar", h.avatar)

	r.Route("/admin/users", func(r chi.Router) {
		r.Use(h.authn.Required, auth.RequireRole(auth.RoleAdmin, auth.RoleModerator))
		r.Get("/", h.adminList)
		r.Patch("/{id}/status", h.adminStatus)
		r.With(auth.RequireRole(auth.RoleAdmin)).Patch("/{id}/role", h.adminRole)
	})
}

func (h *Handler) me(w http.ResponseWriter, r *http.Request) {
	u, err := h.svc.Me(r.Context(), auth.MustPrincipal(r.Context()))
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	httpx.JSON(w, http.StatusOK, ToMe(u))
}

func (h *Handler) putLocale(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Locale string `json:"locale"`
	}
	if err := httpx.DecodeJSON(r, &in); err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	u, err := h.svc.SetLocale(r.Context(), auth.MustPrincipal(r.Context()), in.Locale)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	httpx.JSON(w, http.StatusOK, ToMe(u))
}

func (h *Handler) updateMe(w http.ResponseWriter, r *http.Request) {
	var in struct {
		FullName string  `json:"full_name"`
		Phone    *string `json:"phone"`
	}
	if err := httpx.DecodeJSON(r, &in); err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	u, err := h.svc.UpdateProfile(r.Context(), auth.MustPrincipal(r.Context()), ProfileInput{FullName: in.FullName, Phone: in.Phone})
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	httpx.JSON(w, http.StatusOK, ToMe(u))
}

func (h *Handler) putAvatar(w http.ResponseWriter, r *http.Request) {
	// Multipart overhead on top of the image limit.
	r.Body = http.MaxBytesReader(w, r.Body, AvatarMaxBytes+64<<10)
	file, _, err := r.FormFile("file")
	if err != nil {
		httpx.WriteError(w, r, ErrBadImage)
		return
	}
	defer file.Close()
	u, err := h.svc.SetAvatar(r.Context(), auth.MustPrincipal(r.Context()), file)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	httpx.JSON(w, http.StatusOK, ToMe(u))
}

func (h *Handler) deleteAvatar(w http.ResponseWriter, r *http.Request) {
	u, err := h.svc.DeleteAvatar(r.Context(), auth.MustPrincipal(r.Context()))
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	httpx.JSON(w, http.StatusOK, ToMe(u))
}

func (h *Handler) publicProfile(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		httpx.WriteError(w, r, ErrUserNotFound)
		return
	}
	u, err := h.svc.Public(r.Context(), id)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	httpx.JSON(w, http.StatusOK, ToPublic(u))
}

func (h *Handler) avatar(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		httpx.WriteError(w, r, ErrAvatarNotFound)
		return
	}
	obj, err := h.svc.Avatar(r.Context(), id)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	defer obj.Body.Close()
	etag := `"` + obj.ETag + `"`
	if r.Header.Get("If-None-Match") == etag {
		w.WriteHeader(http.StatusNotModified)
		return
	}
	hd := w.Header()
	hd.Set("Content-Type", "image/jpeg") // always re-encoded JPEG; never trust stored type
	hd.Set("Content-Length", strconv.FormatInt(obj.Size, 10))
	hd.Set("Cache-Control", "public, max-age=86400")
	hd.Set("ETag", etag)
	hd.Set("Cross-Origin-Resource-Policy", "cross-origin") // web app is on another origin
	_, _ = io.Copy(w, obj.Body)
}

func (h *Handler) adminList(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	page, _ := strconv.Atoi(q.Get("page"))
	size, _ := strconv.Atoi(q.Get("page_size"))
	res, err := h.svc.List(r.Context(), ListFilter{Query: q.Get("query"), Role: q.Get("role"), Status: q.Get("status"), Page: page, PageSize: size})
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	httpx.JSON(w, http.StatusOK, res)
}

func (h *Handler) adminRole(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		httpx.WriteError(w, r, ErrUserNotFound)
		return
	}
	var in struct {
		Role string `json:"role"`
	}
	if err := httpx.DecodeJSON(r, &in); err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	u, err := h.svc.ChangeRole(r.Context(), auth.MustPrincipal(r.Context()), id, in.Role)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	httpx.JSON(w, http.StatusOK, ToAdmin(u))
}

func (h *Handler) adminStatus(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		httpx.WriteError(w, r, ErrUserNotFound)
		return
	}
	var in struct {
		Status string `json:"status"`
		Reason string `json:"reason"`
	}
	if err := httpx.DecodeJSON(r, &in); err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	u, err := h.svc.ChangeStatus(r.Context(), auth.MustPrincipal(r.Context()), id, in.Status, in.Reason)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	httpx.JSON(w, http.StatusOK, ToAdmin(u))
}
