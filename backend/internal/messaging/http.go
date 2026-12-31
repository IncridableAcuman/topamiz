package messaging

import (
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

func (h *Handler) Routes(r chi.Router) {
	r.Group(func(r chi.Router) {
		r.Use(h.authn.Required)
		r.Get("/me/conversations", h.list)
		r.Get("/me/conversations/unread-count", h.unread)
		r.Get("/conversations/{id}", h.get)
		r.Get("/conversations/{id}/messages", h.messages)
		r.Post("/conversations/{id}/messages", h.send)
		r.Post("/conversations/{id}/read", h.read)
		r.With(ratelimit.PerIP(h.limits, "message-reports", 30, time.Hour)).Post("/messages/{id}/report", h.report)
		r.Get("/claims/{id}/conversation", h.byClaim)

		r.Get("/claims/{id}/handover", h.handover)
		r.Post("/claims/{id}/handover/code", h.issueCode)
		r.With(ratelimit.PerIP(h.limits, "handover-verify", 20, 15*time.Minute)).Post("/claims/{id}/handover/verify", h.verify)
		r.Post("/claims/{id}/handover/confirm", h.confirm)
	})

	r.Group(func(r chi.Router) {
		r.Use(h.authn.Required, auth.RequireRole(auth.RoleAdmin, auth.RoleModerator))
		r.Get("/admin/message-reports", h.staffReports)
		r.Get("/admin/message-reports/{id}", h.staffReport)
		r.Post("/admin/message-reports/{id}/review", h.staffReview)
		r.Get("/admin/claims/{id}/conversation", h.staffConversation)
		r.Get("/admin/handovers/stalled", h.staffStalled)
	})
}

func (h *Handler) staffReports(w http.ResponseWriter, r *http.Request) {
	page, _ := strconv.Atoi(r.URL.Query().Get("page"))
	items, more, err := h.svc.StaffReports(r.Context(), r.URL.Query().Get("status"), page)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	httpx.JSON(w, http.StatusOK, map[string]any{"items": items, "page": max(page, 1), "has_more": more})
}

func (h *Handler) staffReport(w http.ResponseWriter, r *http.Request) {
	run(w, r, ErrReportNotFound, nil, http.StatusOK, func(id uuid.UUID) (StaffReportDetail, error) { return h.svc.StaffReport(r.Context(), me(r), id) })
}

func (h *Handler) staffReview(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Outcome string `json:"outcome"`
		Note    string `json:"note"`
	}
	run(w, r, ErrReportNotFound, &in, http.StatusOK, func(id uuid.UUID) (StaffReportDetail, error) {
		return h.svc.ReviewReport(r.Context(), me(r), id, in.Outcome, in.Note)
	})
}

func (h *Handler) staffConversation(w http.ResponseWriter, r *http.Request) {
	run(w, r, ErrNotFound, nil, http.StatusOK, func(id uuid.UUID) (StaffConversation, error) { return h.svc.StaffConversation(r.Context(), me(r), id) })
}

func (h *Handler) staffStalled(w http.ResponseWriter, r *http.Request) {
	items, err := h.svc.StaffStalled(r.Context())
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	httpx.JSON(w, http.StatusOK, map[string]any{"items": items})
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
	if status == http.StatusNoContent {
		w.WriteHeader(status)
		return
	}
	httpx.JSON(w, status, v)
}

func (h *Handler) list(w http.ResponseWriter, r *http.Request) {
	page, _ := strconv.Atoi(r.URL.Query().Get("page"))
	res, err := h.svc.List(r.Context(), me(r), page)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	httpx.JSON(w, http.StatusOK, res)
}

func (h *Handler) unread(w http.ResponseWriter, r *http.Request) {
	n, err := h.svc.Unread(r.Context(), me(r))
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	httpx.JSON(w, http.StatusOK, map[string]int{"unread": n})
}

func (h *Handler) get(w http.ResponseWriter, r *http.Request) {
	run(w, r, ErrNotFound, nil, http.StatusOK, func(id uuid.UUID) (ConversationView, error) { return h.svc.Get(r.Context(), me(r), id) })
}

func (h *Handler) byClaim(w http.ResponseWriter, r *http.Request) {
	run(w, r, ErrNotFound, nil, http.StatusOK, func(id uuid.UUID) (ConversationView, error) { return h.svc.ByClaim(r.Context(), me(r), id) })
}

func (h *Handler) messages(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	before, _ := strconv.ParseInt(q.Get("before"), 10, 64)
	after, _ := strconv.ParseInt(q.Get("after"), 10, 64)
	limit, _ := strconv.Atoi(q.Get("limit"))
	run(w, r, ErrNotFound, nil, http.StatusOK, func(id uuid.UUID) (MessagePage, error) {
		return h.svc.Messages(r.Context(), me(r), id, before, after, limit)
	})
}

func (h *Handler) send(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Body     string     `json:"body"`
		ClientID *uuid.UUID `json:"client_id"`
	}
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		httpx.WriteError(w, r, ErrNotFound)
		return
	}
	if err := httpx.DecodeJSON(r, &in); err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	m, created, err := h.svc.Send(r.Context(), me(r), id, in.Body, in.ClientID)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	status := http.StatusCreated
	if !created {
		status = http.StatusOK
	}
	httpx.JSON(w, status, m)
}

func (h *Handler) read(w http.ResponseWriter, r *http.Request) {
	var in struct {
		MessageID int64 `json:"message_id"`
	}
	run(w, r, ErrNotFound, &in, http.StatusNoContent, func(id uuid.UUID) (struct{}, error) {
		return struct{}{}, h.svc.MarkRead(r.Context(), me(r), id, in.MessageID)
	})
}

func (h *Handler) report(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Reason string `json:"reason"`
		Note   string `json:"note"`
	}
	id, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil || id <= 0 {
		httpx.WriteError(w, r, ErrMessageNotFound)
		return
	}
	if err := httpx.DecodeJSON(r, &in); err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	if err := h.svc.Report(r.Context(), me(r), id, in.Reason, in.Note); err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *Handler) handover(w http.ResponseWriter, r *http.Request) {
	run(w, r, ErrHandoverNotFound, nil, http.StatusOK, func(id uuid.UUID) (HandoverView, error) { return h.svc.Handover(r.Context(), me(r), id) })
}

func (h *Handler) issueCode(w http.ResponseWriter, r *http.Request) {
	run(w, r, ErrHandoverNotFound, nil, http.StatusOK, func(id uuid.UUID) (HandoverView, error) { return h.svc.IssueCode(r.Context(), me(r), id) })
}

func (h *Handler) verify(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Code string `json:"code"`
	}
	run(w, r, ErrHandoverNotFound, &in, http.StatusOK, func(id uuid.UUID) (HandoverView, error) { return h.svc.Verify(r.Context(), me(r), id, in.Code) })
}

func (h *Handler) confirm(w http.ResponseWriter, r *http.Request) {
	run(w, r, ErrHandoverNotFound, nil, http.StatusOK, func(id uuid.UUID) (HandoverView, error) { return h.svc.Confirm(r.Context(), me(r), id) })
}
