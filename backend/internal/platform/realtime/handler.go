package realtime

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"net/url"
	"time"

	"github.com/coder/websocket"
	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"

	"github.com/topamiz/topamiz/backend/internal/platform/auth"
	"github.com/topamiz/topamiz/backend/internal/platform/httpx"
	"github.com/topamiz/topamiz/backend/internal/platform/ratelimit"
)

const (
	pingEvery    = 25 * time.Second
	writeTimeout = 10 * time.Second
	// The session is checked again this often, so logout, session revocation
	// and suspension also end open connections.
	recheckEvery = 2 * time.Minute
)

var ErrTooManyConnections = httpx.NewError(http.StatusTooManyRequests, "rate_limited", "Juda ko'p so'rov. Birozdan keyin qayta urinib ko'ring.")

type Handler struct {
	hub     *Hub
	tickets *Tickets
	authn   *auth.Authenticator
	limits  ratelimit.Store
	origins []string // host patterns for websocket.AcceptOptions
	log     *slog.Logger
}

// NewHandler: allowedOrigins are the CORS origins (scheme://host[:port]).
func NewHandler(hub *Hub, tickets *Tickets, authn *auth.Authenticator, limits ratelimit.Store, allowedOrigins []string, log *slog.Logger) *Handler {
	var hosts []string
	for _, o := range allowedOrigins {
		if u, err := url.Parse(o); err == nil && u.Host != "" {
			hosts = append(hosts, u.Host)
		}
	}
	return &Handler{hub: hub, tickets: tickets, authn: authn, limits: limits, origins: hosts, log: log}
}

// Routes registers the ticket endpoint (normal API middleware).
func (h *Handler) Routes(r chi.Router) {
	r.With(h.authn.Required, ratelimit.PerIP(h.limits, "realtime-ticket", 120, time.Minute)).Post("/realtime/ticket", h.ticket)
}

func (h *Handler) ticket(w http.ResponseWriter, r *http.Request) {
	p := auth.MustPrincipal(r.Context())
	t, exp := h.tickets.Issue(p.UserID, p.SessionID)
	httpx.JSON(w, http.StatusOK, map[string]any{"ticket": t, "expires_at": exp.UTC()})
}

// Connect upgrades GET /realtime?ticket=… to a WebSocket. It must be mounted
// outside request-timeout middleware: the connection lives for minutes.
func (h *Handler) Connect(w http.ResponseWriter, r *http.Request) {
	uid, sid, err := h.tickets.Parse(r.URL.Query().Get("ticket"))
	if err != nil {
		httpx.WriteError(w, r, auth.ErrUnauthenticated)
		return
	}
	if _, err := h.authn.Session(r.Context(), uid, sid); err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	c, ok := h.hub.add(uid)
	if !ok {
		httpx.WriteError(w, r, ErrTooManyConnections)
		return
	}
	defer h.hub.remove(c)

	// The server's read/write timeouts would cut the hijacked connection.
	rc := http.NewResponseController(w)
	_ = rc.SetReadDeadline(time.Time{})
	_ = rc.SetWriteDeadline(time.Time{})
	conn, err := websocket.Accept(w, r, &websocket.AcceptOptions{OriginPatterns: h.origins})
	if err != nil {
		return // Accept has answered the request
	}
	conn.SetReadLimit(512)
	// Clients send nothing; CloseRead answers pings and close frames and
	// ends ctx when the client goes away.
	ctx := conn.CloseRead(context.WithoutCancel(r.Context()))
	status, reason := h.serve(ctx, conn, c, uid, sid)
	_ = conn.Close(status, reason)
}

func (h *Handler) serve(ctx context.Context, conn *websocket.Conn, c *client, uid, sid uuid.UUID) (websocket.StatusCode, string) {
	write := func(msg []byte) error {
		wctx, cancel := context.WithTimeout(ctx, writeTimeout)
		defer cancel()
		return conn.Write(wctx, websocket.MessageText, msg)
	}
	if err := write([]byte(`{"type":"` + TypeHello + `"}`)); err != nil {
		return websocket.StatusNormalClosure, ""
	}
	ping := time.NewTicker(pingEvery)
	defer ping.Stop()
	recheck := time.NewTicker(recheckEvery)
	defer recheck.Stop()
	for {
		select {
		case <-ctx.Done():
			return websocket.StatusNormalClosure, ""
		case <-h.hub.done:
			return websocket.StatusGoingAway, "server shutting down"
		case <-c.gone:
			return websocket.StatusTryAgainLater, "too slow"
		case msg := <-c.send:
			if err := write(msg); err != nil {
				return websocket.StatusNormalClosure, ""
			}
		case <-ping.C:
			pctx, cancel := context.WithTimeout(ctx, writeTimeout)
			err := conn.Ping(pctx)
			cancel()
			if err != nil {
				return websocket.StatusNormalClosure, ""
			}
		case <-recheck.C:
			if _, err := h.authn.Session(ctx, uid, sid); err != nil {
				if errors.Is(err, auth.ErrUnauthenticated) || errors.Is(err, auth.ErrAccountInactive) {
					return websocket.StatusPolicyViolation, "session ended"
				}
				h.log.Warn("realtime: session recheck failed", "err", err)
			}
		}
	}
}
