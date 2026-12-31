package rewards

import (
	"net/http"
	"strconv"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"

	"github.com/topamiz/topamiz/backend/internal/platform/auth"
	"github.com/topamiz/topamiz/backend/internal/platform/httpx"
	"github.com/topamiz/topamiz/backend/internal/platform/i18n"
	"github.com/topamiz/topamiz/backend/internal/platform/ratelimit"
)

type Handler struct {
	svc      *Service
	authn    *auth.Authenticator
	limits   ratelimit.Store
	callback http.Handler // provider callback (nil while payments are disabled)
}

func NewHandler(svc *Service, authn *auth.Authenticator, limits ratelimit.Store, callback http.Handler) *Handler {
	return &Handler{svc: svc, authn: authn, limits: limits, callback: callback}
}

func (h *Handler) Routes(r chi.Router) {
	if h.callback != nil {
		// Payme authenticates with Basic auth; no user session.
		r.Post("/payments/payme", h.callback.ServeHTTP)
	}
	r.Group(func(r chi.Router) {
		r.Use(h.authn.Required)
		r.Get("/claims/{id}/reward", h.get)
		r.Post("/claims/{id}/reward/offers", h.propose)
		r.Post("/claims/{id}/reward/accept", h.accept)
		r.Post("/claims/{id}/reward/waive", h.waive)
		r.Post("/claims/{id}/reward/cancel", h.cancel)
		r.With(ratelimit.PerIP(h.limits, "payments", 30, time.Hour)).Post("/claims/{id}/reward/payments", h.pay)
		r.Get("/payments/{id}", h.payment)
		r.Get("/me/payments", h.history)
	})
	r.Group(func(r chi.Router) {
		r.Use(h.authn.Required, auth.RequireRole(auth.RoleAdmin, auth.RoleModerator))
		r.Get("/admin/payments", h.staffList)
		r.Post("/admin/payments/{id}/refund-request", h.refundRequest)
		r.Get("/admin/settings/commission", h.getCommission)
	})
	r.Group(func(r chi.Router) {
		r.Use(h.authn.Required, auth.RequireRole(auth.RoleAdmin))
		r.Put("/admin/settings/commission", h.putCommission)
	})
}

func me(r *http.Request) auth.Principal { return auth.MustPrincipal(r.Context()) }

func run[T any](w http.ResponseWriter, r *http.Request, notFound error, in any, status int, f func(id uuid.UUID) (T, error)) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		httpx.WriteError(w, r, notFound)
		return
	}
	if in != nil {
		if err := httpx.DecodeJSON(r, in); err != nil {
			httpx.WriteError(w, r, err)
			return
		}
	}
	v, err := f(id)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	httpx.JSON(w, status, v)
}

func (h *Handler) get(w http.ResponseWriter, r *http.Request) {
	run(w, r, ErrNotFound, nil, http.StatusOK, func(id uuid.UUID) (View, error) { return h.svc.Get(r.Context(), me(r), id) })
}

func (h *Handler) propose(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Amount int64  `json:"amount"`
		Note   string `json:"note"`
	}
	run(w, r, ErrNotFound, &in, http.StatusOK, func(id uuid.UUID) (View, error) { return h.svc.Propose(r.Context(), me(r), id, in.Amount, in.Note) })
}

func (h *Handler) accept(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Amount int64 `json:"amount"`
	}
	run(w, r, ErrNotFound, &in, http.StatusOK, func(id uuid.UUID) (View, error) { return h.svc.Accept(r.Context(), me(r), id, in.Amount) })
}

func (h *Handler) waive(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Note string `json:"note"`
	}
	run(w, r, ErrNotFound, &in, http.StatusOK, func(id uuid.UUID) (View, error) { return h.svc.Waive(r.Context(), me(r), id, in.Note) })
}

func (h *Handler) cancel(w http.ResponseWriter, r *http.Request) {
	run(w, r, ErrNotFound, nil, http.StatusOK, func(id uuid.UUID) (View, error) { return h.svc.Cancel(r.Context(), me(r), id) })
}

func (h *Handler) pay(w http.ResponseWriter, r *http.Request) {
	run(w, r, ErrNotFound, nil, http.StatusCreated, func(id uuid.UUID) (PaymentStart, error) {
		return h.svc.Pay(r.Context(), me(r), id, string(i18n.From(r.Context())))
	})
}

func (h *Handler) payment(w http.ResponseWriter, r *http.Request) {
	run(w, r, ErrPaymentNotFound, nil, http.StatusOK, func(id uuid.UUID) (PaymentView, error) { return h.svc.Payment(r.Context(), me(r), id) })
}

func (h *Handler) history(w http.ResponseWriter, r *http.Request) {
	items, err := h.svc.History(r.Context(), me(r))
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	httpx.JSON(w, http.StatusOK, map[string]any{"items": items})
}

func (h *Handler) staffList(w http.ResponseWriter, r *http.Request) {
	page, _ := strconv.Atoi(r.URL.Query().Get("page"))
	items, more, err := h.svc.StaffPayments(r.Context(), r.URL.Query().Get("status"), page)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	httpx.JSON(w, http.StatusOK, map[string]any{"items": items, "page": max(page, 1), "has_more": more})
}

func (h *Handler) refundRequest(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Reason string `json:"reason"`
	}
	run(w, r, ErrPaymentNotFound, &in, http.StatusOK, func(id uuid.UUID) (PaymentView, error) {
		return h.svc.RequestRefund(r.Context(), me(r), id, in.Reason)
	})
}

type commission struct {
	Bps int `json:"bps"`
}

func (h *Handler) getCommission(w http.ResponseWriter, r *http.Request) {
	bps, err := h.svc.CommissionBps(r.Context())
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	httpx.JSON(w, http.StatusOK, commission{bps})
}

func (h *Handler) putCommission(w http.ResponseWriter, r *http.Request) {
	var in commission
	if err := httpx.DecodeJSON(r, &in); err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	bps, err := h.svc.SetCommissionBps(r.Context(), me(r), in.Bps)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	httpx.JSON(w, http.StatusOK, commission{bps})
}
