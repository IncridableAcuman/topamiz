package claims

import (
	"net/http"
	"strconv"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"

	"github.com/topamiz/topamiz/backend/internal/listings"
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

func (h *Handler) Routes(r chi.Router) {
	r.Group(func(r chi.Router) {
		r.Use(h.authn.Required)
		r.Get("/listings/{id}/questions", h.getQuestions)
		r.Put("/listings/{id}/questions", h.putQuestions)
		r.Get("/listings/{id}/claim-eligibility", h.eligibility)
		r.With(ratelimit.PerIP(h.limits, "claims", 20, time.Hour)).Post("/listings/{id}/claims", h.submit)
		r.Get("/listings/{id}/claims", h.forListing)
		r.Get("/me/claims", h.mine)
		r.Get("/me/disputes", h.myDisputes)
		r.Get("/claims/{id}", h.get)
		r.Post("/claims/{id}/questions", h.ask)
		r.Post("/claims/{id}/answers", h.answer)
		r.Post("/claims/{id}/approve", h.approve)
		r.Post("/claims/{id}/reject", h.reject)
		r.Post("/claims/{id}/cancel", h.cancel)
		r.With(ratelimit.PerIP(h.limits, "disputes", 10, time.Hour)).Post("/claims/{id}/disputes", h.openDispute)
	})
	r.Group(func(r chi.Router) {
		r.Use(h.authn.Required, auth.RequireRole(auth.RoleAdmin, auth.RoleModerator))
		r.Get("/admin/disputes", h.staffList)
		r.Get("/admin/disputes/{id}", h.staffGet)
		r.Post("/admin/disputes/{id}/investigate", h.investigate)
		r.Post("/admin/disputes/{id}/resolve", h.resolve)
		r.Get("/admin/claims/flagged", h.flagged)
	})
}

type items[T any] struct {
	Items []T `json:"items"`
}

func pathID(r *http.Request) (uuid.UUID, bool) {
	v, err := uuid.Parse(chi.URLParam(r, "id"))
	return v, err == nil
}

func me(r *http.Request) auth.Principal { return auth.MustPrincipal(r.Context()) }

// run decodes an optional JSON body into in (when non-nil), parses the id
// and writes f's result.
func run[T any](w http.ResponseWriter, r *http.Request, notFound error, in any, f func(id uuid.UUID) (T, error)) {
	id, ok := pathID(r)
	if !ok {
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
	httpx.JSON(w, http.StatusOK, v)
}

type questionsBody struct {
	Questions []string `json:"questions"`
}

func (h *Handler) getQuestions(w http.ResponseWriter, r *http.Request) {
	run(w, r, listings.ErrNotFound, nil, func(id uuid.UUID) (questionsBody, error) {
		qs, err := h.svc.Questions(r.Context(), me(r), id)
		return questionsBody{qs}, err
	})
}

func (h *Handler) putQuestions(w http.ResponseWriter, r *http.Request) {
	var in questionsBody
	run(w, r, listings.ErrNotFound, &in, func(id uuid.UUID) (questionsBody, error) {
		qs, err := h.svc.SetQuestions(r.Context(), me(r), id, in.Questions)
		return questionsBody{qs}, err
	})
}

func (h *Handler) eligibility(w http.ResponseWriter, r *http.Request) {
	run(w, r, listings.ErrNotFound, nil, func(id uuid.UUID) (Eligibility, error) {
		return h.svc.Eligibility(r.Context(), me(r), id)
	})
}

func (h *Handler) submit(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(r)
	if !ok {
		httpx.WriteError(w, r, listings.ErrNotFound)
		return
	}
	var in SubmitInput
	if err := httpx.DecodeJSON(r, &in); err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	v, err := h.svc.Submit(r.Context(), me(r), id, in)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	httpx.JSON(w, http.StatusCreated, v)
}

func (h *Handler) forListing(w http.ResponseWriter, r *http.Request) {
	run(w, r, listings.ErrNotFound, nil, func(id uuid.UUID) (items[Summary], error) {
		res, err := h.svc.ForListing(r.Context(), me(r), id)
		return items[Summary]{res}, err
	})
}

func (h *Handler) mine(w http.ResponseWriter, r *http.Request) {
	var res []Summary
	var err error
	if r.URL.Query().Get("role") == RoleFinder || r.URL.Query().Get("role") == "received" {
		res, err = h.svc.Received(r.Context(), me(r))
	} else {
		res, err = h.svc.Sent(r.Context(), me(r))
	}
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	httpx.JSON(w, http.StatusOK, items[Summary]{res})
}

func (h *Handler) myDisputes(w http.ResponseWriter, r *http.Request) {
	res, err := h.svc.MyDisputes(r.Context(), me(r))
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	httpx.JSON(w, http.StatusOK, items[DisputeView]{res})
}

func (h *Handler) get(w http.ResponseWriter, r *http.Request) {
	run(w, r, ErrNotFound, nil, func(id uuid.UUID) (View, error) { return h.svc.Get(r.Context(), me(r), id) })
}

func (h *Handler) ask(w http.ResponseWriter, r *http.Request) {
	var in questionsBody
	run(w, r, ErrNotFound, &in, func(id uuid.UUID) (View, error) { return h.svc.Ask(r.Context(), me(r), id, in.Questions) })
}

func (h *Handler) answer(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Answers []AnswerInput `json:"answers"`
	}
	run(w, r, ErrNotFound, &in, func(id uuid.UUID) (View, error) { return h.svc.Answer(r.Context(), me(r), id, in.Answers) })
}

func (h *Handler) approve(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Note string `json:"note"`
	}
	run(w, r, ErrNotFound, &in, func(id uuid.UUID) (View, error) { return h.svc.Approve(r.Context(), me(r), id, in.Note) })
}

func (h *Handler) reject(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Reason string `json:"reason"`
		Note   string `json:"note"`
	}
	run(w, r, ErrNotFound, &in, func(id uuid.UUID) (View, error) { return h.svc.Reject(r.Context(), me(r), id, in.Reason, in.Note) })
}

func (h *Handler) cancel(w http.ResponseWriter, r *http.Request) {
	run(w, r, ErrNotFound, nil, func(id uuid.UUID) (View, error) { return h.svc.Cancel(r.Context(), me(r), id) })
}

func (h *Handler) openDispute(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(r)
	if !ok {
		httpx.WriteError(w, r, ErrNotFound)
		return
	}
	var in struct {
		Reason      string `json:"reason"`
		Description string `json:"description"`
	}
	if err := httpx.DecodeJSON(r, &in); err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	d, err := h.svc.OpenDispute(r.Context(), me(r), id, in.Reason, in.Description)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	httpx.JSON(w, http.StatusCreated, d)
}

func (h *Handler) staffList(w http.ResponseWriter, r *http.Request) {
	page, _ := strconv.Atoi(r.URL.Query().Get("page"))
	res, more, err := h.svc.StaffList(r.Context(), r.URL.Query().Get("status"), page)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	httpx.JSON(w, http.StatusOK, map[string]any{"items": res, "page": max(page, 1), "has_more": more})
}

func (h *Handler) staffGet(w http.ResponseWriter, r *http.Request) {
	run(w, r, ErrDisputeNotFound, nil, func(id uuid.UUID) (StaffDispute, error) { return h.svc.StaffGet(r.Context(), me(r), id) })
}

func (h *Handler) investigate(w http.ResponseWriter, r *http.Request) {
	run(w, r, ErrDisputeNotFound, nil, func(id uuid.UUID) (StaffDispute, error) { return h.svc.Investigate(r.Context(), me(r), id) })
}

func (h *Handler) resolve(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Outcome    string `json:"outcome"`
		Resolution string `json:"resolution"`
	}
	run(w, r, ErrDisputeNotFound, &in, func(id uuid.UUID) (StaffDispute, error) {
		return h.svc.Resolve(r.Context(), me(r), id, in.Outcome, in.Resolution)
	})
}

func (h *Handler) flagged(w http.ResponseWriter, r *http.Request) {
	res, err := h.svc.StaffFlagged(r.Context())
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	httpx.JSON(w, http.StatusOK, items[Summary]{res})
}
