// Package admin serves the staff dashboard: workload and activity counts
// gathered from each module's service, the audit log (admins only) and the
// matching quality report. It owns no tables.
package admin

import (
	"context"
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
	"golang.org/x/sync/errgroup"

	"github.com/topamiz/topamiz/backend/internal/claims"
	"github.com/topamiz/topamiz/backend/internal/listings"
	"github.com/topamiz/topamiz/backend/internal/matching"
	"github.com/topamiz/topamiz/backend/internal/messaging"
	"github.com/topamiz/topamiz/backend/internal/platform/audit"
	"github.com/topamiz/topamiz/backend/internal/platform/auth"
	"github.com/topamiz/topamiz/backend/internal/platform/database/sqlc"
	"github.com/topamiz/topamiz/backend/internal/platform/httpx"
	"github.com/topamiz/topamiz/backend/internal/platform/validate"
	"github.com/topamiz/topamiz/backend/internal/rewards"
	"github.com/topamiz/topamiz/backend/internal/users"
)

type (
	Users interface {
		Stats(context.Context) (users.Stats, error)
	}
	Listings interface {
		Stats(context.Context) (listings.Stats, error)
	}
	Claims interface {
		Stats(context.Context) (claims.Stats, error)
	}
	Rewards interface {
		Stats(context.Context) (rewards.Stats, error)
	}
	Messaging interface {
		Stats(context.Context) (messaging.Stats, error)
	}
	Matching interface {
		Quality(context.Context) (matching.Quality, error)
		Backlog(context.Context) (matching.Backlog, error)
	}
)

type Deps struct {
	Pool      *pgxpool.Pool
	Audit     *audit.Recorder
	Users     Users
	Listings  Listings
	Claims    Claims
	Rewards   Rewards
	Messaging Messaging
	Matching  Matching
	Version   string
	Payments  PaymentsStatus
}

// PaymentsStatus is how payments are configured on this instance.
type PaymentsStatus struct {
	Mode          string `json:"mode"`           // disabled | sandbox | live
	FiscalReceipt bool   `json:"fiscal_receipt"` // receipt detail sent to Payme
	IPAllowlist   bool   `json:"ip_allowlist"`   // callbacks limited to PAYME_ALLOWED_IPS
}

type Dashboard struct {
	Users     users.Stats     `json:"users"`
	Listings  listings.Stats  `json:"listings"`
	Claims    claims.Stats    `json:"claims"`
	Payments  rewards.Stats   `json:"payments"`
	Messaging messaging.Stats `json:"messaging"`
}

type Handler struct {
	d     Deps
	q     *sqlc.Queries
	authn *auth.Authenticator
}

func NewHandler(d Deps, authn *auth.Authenticator) *Handler {
	return &Handler{d: d, q: sqlc.New(d.Pool), authn: authn}
}

func (h *Handler) Routes(r chi.Router) {
	r.Group(func(r chi.Router) {
		r.Use(h.authn.Required, auth.RequireRole(auth.RoleAdmin, auth.RoleModerator))
		r.Get("/admin/dashboard", h.dashboard)
		r.Get("/admin/matching/quality", h.quality)
		// IPs and user agents of every actor: admins only.
		r.With(auth.RequireRole(auth.RoleAdmin)).Get("/admin/audit-logs", h.auditLogs)
		r.With(auth.RequireRole(auth.RoleAdmin)).Get("/admin/system", h.system)
	})
}

// Overview gathers each module's counts concurrently.
func (h *Handler) Overview(ctx context.Context) (Dashboard, error) {
	var out Dashboard
	g, ctx := errgroup.WithContext(ctx)
	g.Go(func() (err error) { out.Users, err = h.d.Users.Stats(ctx); return })
	g.Go(func() (err error) { out.Listings, err = h.d.Listings.Stats(ctx); return })
	g.Go(func() (err error) { out.Claims, err = h.d.Claims.Stats(ctx); return })
	g.Go(func() (err error) { out.Payments, err = h.d.Rewards.Stats(ctx); return })
	g.Go(func() (err error) { out.Messaging, err = h.d.Messaging.Stats(ctx); return })
	return out, g.Wait()
}

func (h *Handler) dashboard(w http.ResponseWriter, r *http.Request) {
	out, err := h.Overview(r.Context())
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	httpx.JSON(w, http.StatusOK, out)
}

func (h *Handler) quality(w http.ResponseWriter, r *http.Request) {
	out, err := h.d.Matching.Quality(r.Context())
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	httpx.JSON(w, http.StatusOK, out)
}

func (h *Handler) auditLogs(w http.ResponseWriter, r *http.Request) {
	qs := r.URL.Query()
	f := audit.Filter{Action: qs.Get("action"), TargetType: qs.Get("target_type"), TargetID: qs.Get("target_id")}
	v := validate.New()
	if s := qs.Get("actor_id"); s != "" {
		id, err := uuid.Parse(s)
		v.Check(err == nil, "actor_id", "Noto'g'ri qiymat")
		f.ActorID = &id
	}
	if s := qs.Get("before"); s != "" {
		id, err := strconv.ParseInt(s, 10, 64)
		v.Check(err == nil && id > 0, "before", "Noto'g'ri qiymat")
		f.BeforeID = &id
	}
	if s := qs.Get("limit"); s != "" {
		f.Limit, _ = strconv.Atoi(s)
	}
	v.Length("action", f.Action, 0, 64)
	v.Length("target_type", f.TargetType, 0, 32)
	v.Length("target_id", f.TargetID, 0, 64)
	if err := v.Err(); err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	items, more, err := h.d.Audit.List(r.Context(), h.q, f)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	httpx.JSON(w, http.StatusOK, map[string]any{"items": items, "has_more": more})
}
