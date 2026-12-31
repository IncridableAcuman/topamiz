package matching

import (
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"

	"github.com/topamiz/topamiz/backend/internal/listings"
	"github.com/topamiz/topamiz/backend/internal/platform/auth"
	"github.com/topamiz/topamiz/backend/internal/platform/httpx"
)

type Handler struct {
	svc   *Service
	authn *auth.Authenticator
}

func NewHandler(svc *Service, authn *auth.Authenticator) *Handler {
	return &Handler{svc: svc, authn: authn}
}

func (h *Handler) Routes(r chi.Router) {
	r.With(h.authn.Optional).Get("/listings/{id}/similar", h.similar)
	r.Group(func(r chi.Router) {
		r.Use(h.authn.Required)
		r.Get("/listings/{id}/matches", h.forListing)
		r.Get("/me/matches", h.mine)
		r.Get("/matches/{id}", h.get)
		r.Post("/matches/{id}/dismiss", h.dismiss)
		r.Post("/matches/{id}/restore", h.restore)
		r.Post("/matches/{id}/report", h.report)
	})
}

type items[T any] struct {
	Items []T `json:"items"`
}

func id(r *http.Request) (uuid.UUID, bool) {
	v, err := uuid.Parse(chi.URLParam(r, "id"))
	return v, err == nil
}

func hidden(r *http.Request) bool { return r.URL.Query().Get("view") == "hidden" }

func (h *Handler) similar(w http.ResponseWriter, r *http.Request) {
	lid, ok := id(r)
	if !ok {
		httpx.WriteError(w, r, listings.ErrNotFound)
		return
	}
	var viewer *auth.Principal
	if p, ok := auth.PrincipalFrom(r.Context()); ok {
		viewer = &p
	}
	res, err := h.svc.SimilarTo(r.Context(), viewer, lid)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	httpx.JSON(w, http.StatusOK, items[Similar]{res})
}

func (h *Handler) forListing(w http.ResponseWriter, r *http.Request) {
	lid, ok := id(r)
	if !ok {
		httpx.WriteError(w, r, listings.ErrNotFound)
		return
	}
	res, err := h.svc.ForListing(r.Context(), auth.MustPrincipal(r.Context()), lid, hidden(r))
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	httpx.JSON(w, http.StatusOK, items[View]{res})
}

func (h *Handler) mine(w http.ResponseWriter, r *http.Request) {
	res, err := h.svc.Mine(r.Context(), auth.MustPrincipal(r.Context()), hidden(r))
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	httpx.JSON(w, http.StatusOK, items[View]{res})
}

func (h *Handler) get(w http.ResponseWriter, r *http.Request) {
	h.withMatch(w, r, func(mid uuid.UUID) (View, error) { return h.svc.Get(r.Context(), auth.MustPrincipal(r.Context()), mid) })
}

func (h *Handler) dismiss(w http.ResponseWriter, r *http.Request) {
	h.withMatch(w, r, func(mid uuid.UUID) (View, error) {
		return h.svc.Dismiss(r.Context(), auth.MustPrincipal(r.Context()), mid)
	})
}

func (h *Handler) restore(w http.ResponseWriter, r *http.Request) {
	h.withMatch(w, r, func(mid uuid.UUID) (View, error) {
		return h.svc.Restore(r.Context(), auth.MustPrincipal(r.Context()), mid)
	})
}

func (h *Handler) report(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Reason  string `json:"reason"`
		Comment string `json:"comment"`
	}
	if err := httpx.DecodeJSON(r, &in); err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	h.withMatch(w, r, func(mid uuid.UUID) (View, error) {
		return h.svc.Report(r.Context(), auth.MustPrincipal(r.Context()), mid, in.Reason, in.Comment)
	})
}

func (h *Handler) withMatch(w http.ResponseWriter, r *http.Request, f func(uuid.UUID) (View, error)) {
	mid, ok := id(r)
	if !ok {
		httpx.WriteError(w, r, ErrNotFound)
		return
	}
	v, err := f(mid)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	httpx.JSON(w, http.StatusOK, v)
}
