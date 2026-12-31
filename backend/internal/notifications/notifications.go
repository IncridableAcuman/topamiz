// Package notifications stores in-app notifications and tells connected
// clients about new ones over WebSocket (platform/realtime).
package notifications

import (
	"context"
	"encoding/json"
	"net/http"
	"strconv"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/topamiz/topamiz/backend/internal/platform/auth"
	"github.com/topamiz/topamiz/backend/internal/platform/database/sqlc"
	"github.com/topamiz/topamiz/backend/internal/platform/httpx"
	"github.com/topamiz/topamiz/backend/internal/platform/realtime"
	"github.com/topamiz/topamiz/backend/internal/platform/validate"
)

// Kinds.
const (
	KindMatchNew = "match.new"
)

const pageSize = 30

type Notification struct {
	ID        uuid.UUID       `json:"id"`
	Kind      string          `json:"kind"`
	Data      json.RawMessage `json:"data"`
	Read      bool            `json:"read"`
	CreatedAt time.Time       `json:"created_at"`
}

type Page struct {
	Items   []Notification `json:"items"`
	Page    int            `json:"page"`
	HasMore bool           `json:"has_more"`
	Unread  int            `json:"unread"`
}

type Service struct{ q *sqlc.Queries }

func NewService(pool *pgxpool.Pool) *Service { return &Service{q: sqlc.New(pool)} }

// Create adds a notification using q, so callers can include it in their
// transaction. data must not carry private information.
func (s *Service) Create(ctx context.Context, q *sqlc.Queries, userID uuid.UUID, kind string, data any) error {
	b, err := json.Marshal(data)
	if err != nil {
		return err
	}
	if q == nil {
		q = s.q
	}
	if err := q.CreateNotification(ctx, sqlc.CreateNotificationParams{UserID: userID, Kind: kind, Data: b}); err != nil {
		return err
	}
	return realtime.Publish(ctx, q, []uuid.UUID{userID}, realtime.TypeNotification, map[string]string{"kind": kind})
}

func (s *Service) List(ctx context.Context, p auth.Principal, page int) (Page, error) {
	page = max(page, 1)
	rows, err := s.q.ListNotifications(ctx, sqlc.ListNotificationsParams{UserID: p.UserID, Lim: pageSize + 1, Off: int32((page - 1) * pageSize)})
	if err != nil {
		return Page{}, err
	}
	unread, err := s.q.CountUnreadNotifications(ctx, p.UserID)
	if err != nil {
		return Page{}, err
	}
	more := len(rows) > pageSize
	if more {
		rows = rows[:pageSize]
	}
	out := Page{Items: make([]Notification, len(rows)), Page: page, HasMore: more, Unread: int(unread)}
	for i, r := range rows {
		out.Items[i] = Notification{ID: r.ID, Kind: r.Kind, Data: r.Data, Read: r.ReadAt != nil, CreatedAt: r.CreatedAt}
	}
	return out, nil
}

func (s *Service) Unread(ctx context.Context, p auth.Principal) (int, error) {
	n, err := s.q.CountUnreadNotifications(ctx, p.UserID)
	return int(n), err
}

// MarkRead marks the given notifications (all when ids is empty) as read.
func (s *Service) MarkRead(ctx context.Context, p auth.Principal, ids []uuid.UUID) error {
	if ids == nil {
		ids = []uuid.UUID{}
	}
	_, err := s.q.MarkNotificationsRead(ctx, sqlc.MarkNotificationsReadParams{UserID: p.UserID, Ids: ids})
	return err
}

// ---------------------------------------------------------------- HTTP

type Handler struct {
	svc   *Service
	authn *auth.Authenticator
}

func NewHandler(svc *Service, authn *auth.Authenticator) *Handler {
	return &Handler{svc: svc, authn: authn}
}

func (h *Handler) Routes(r chi.Router) {
	r.Group(func(r chi.Router) {
		r.Use(h.authn.Required)
		r.Get("/me/notifications", h.list)
		r.Get("/me/notifications/unread-count", h.unread)
		r.Post("/me/notifications/read", h.read)
	})
}

func (h *Handler) list(w http.ResponseWriter, r *http.Request) {
	page, _ := strconv.Atoi(r.URL.Query().Get("page"))
	res, err := h.svc.List(r.Context(), auth.MustPrincipal(r.Context()), page)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	httpx.JSON(w, http.StatusOK, res)
}

func (h *Handler) unread(w http.ResponseWriter, r *http.Request) {
	n, err := h.svc.Unread(r.Context(), auth.MustPrincipal(r.Context()))
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	httpx.JSON(w, http.StatusOK, map[string]int{"unread": n})
}

func (h *Handler) read(w http.ResponseWriter, r *http.Request) {
	var in struct {
		IDs []uuid.UUID `json:"ids"`
	}
	if err := httpx.DecodeJSON(r, &in); err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	v := validate.New()
	v.Check(len(in.IDs) <= 100, "ids", "Juda ko'p qiymat")
	if err := v.Err(); err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	if err := h.svc.MarkRead(r.Context(), auth.MustPrincipal(r.Context()), in.IDs); err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
