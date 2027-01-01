// Package app wires platform services and business modules into one HTTP
// handler. Each module registers its own routes under /api/v1.
package app

import (
	"log/slog"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/go-chi/cors"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/topamiz/topamiz/backend/internal/admin"
	"github.com/topamiz/topamiz/backend/internal/catalog"
	"github.com/topamiz/topamiz/backend/internal/claims"
	"github.com/topamiz/topamiz/backend/internal/identity"
	"github.com/topamiz/topamiz/backend/internal/listings"
	"github.com/topamiz/topamiz/backend/internal/matching"
	"github.com/topamiz/topamiz/backend/internal/messaging"
	"github.com/topamiz/topamiz/backend/internal/notifications"
	"github.com/topamiz/topamiz/backend/internal/payments"
	"github.com/topamiz/topamiz/backend/internal/payments/payme"
	"github.com/topamiz/topamiz/backend/internal/platform/audit"
	"github.com/topamiz/topamiz/backend/internal/platform/auth"
	"github.com/topamiz/topamiz/backend/internal/platform/database/sqlc"
	"github.com/topamiz/topamiz/backend/internal/platform/health"
	"github.com/topamiz/topamiz/backend/internal/platform/httpx"
	"github.com/topamiz/topamiz/backend/internal/platform/i18n"
	"github.com/topamiz/topamiz/backend/internal/platform/mailer"
	"github.com/topamiz/topamiz/backend/internal/platform/password"
	"github.com/topamiz/topamiz/backend/internal/platform/ratelimit"
	"github.com/topamiz/topamiz/backend/internal/platform/realtime"
	"github.com/topamiz/topamiz/backend/internal/platform/secretbox"
	"github.com/topamiz/topamiz/backend/internal/platform/storage"
	"github.com/topamiz/topamiz/backend/internal/platform/token"
	"github.com/topamiz/topamiz/backend/internal/platform/webapp"
	"github.com/topamiz/topamiz/backend/internal/rewards"
	"github.com/topamiz/topamiz/backend/internal/users"
)

type Deps struct {
	Log            *slog.Logger
	Version        string
	AllowedOrigins []string
	TrustProxy     bool
	Checkers       []health.Checker

	Pool     *pgxpool.Pool
	Limits   ratelimit.Store
	Storage  storage.Storage
	Mailer   mailer.Mailer
	Hasher   *password.Hasher
	Issuer   *token.Issuer
	Identity identity.Config
	Cookie   identity.CookieConfig
	// MediaSecret signs listing image URLs and realtime tickets (MEDIA_SIGNING_KEY).
	MediaSecret []byte
	Matching    matching.Config
	// DataBox encrypts verification answers at rest.
	DataBox *secretbox.Box
	// BootstrapAdmins become admins once their email is verified.
	BootstrapAdmins []string
	// PublicDir, if set, serves the built web app (same origin as the API).
	PublicDir string
	// HSTS adds Strict-Transport-Security (production behind TLS).
	HSTS bool
	// ProxyHops / ClientIPHeader: how to read the client IP behind TrustProxy.
	ProxyHops      int
	ClientIPHeader string
	Claims         claims.Config
	// Payme is nil while online payments are disabled (PAYMENTS_MODE).
	Payme     *payme.Config
	SyncEmail bool // tests
}

// App exposes the HTTP handler and services needed by background jobs.
type App struct {
	Handler  http.Handler
	Identity *identity.Service
	Matching *matching.Service // Run in the background; tests call Drain
	Claims   *claims.Service   // Expire runs hourly
	Rewards  *rewards.Service
	// Realtime delivers WebSocket events; Run it in the background.
	Realtime  *realtime.Hub
	Messaging *messaging.Service // RemindStalled runs hourly
	Listings  *listings.Service  // EncryptLegacyPrivate runs at startup
	Users     *users.Service     // PromoteBootstrapAdmins runs at startup and after verification
}

const maxBodyBytes = 1 << 20 // JSON bodies; upload handlers set their own limit.

func New(d Deps) *App {
	rec := audit.NewRecorder(d.Log)
	authn := auth.NewAuthenticator(d.Issuer, sqlc.New(d.Pool))

	usersSvc := users.NewService(d.Pool, d.Storage, rec, d.Log)
	usersSvc.SetBootstrapAdmins(d.BootstrapAdmins)
	identitySvc := identity.NewService(identity.Deps{
		Pool: d.Pool, Hasher: d.Hasher, Issuer: d.Issuer, Mailer: d.Mailer, Limits: d.Limits,
		Audit: rec, Log: d.Log, Config: d.Identity, SyncEmail: d.SyncEmail, OnVerified: usersSvc.PromoteIfBootstrap,
	})
	identityH := identity.NewHandler(identitySvc, authn, d.Limits, d.Cookie, d.AllowedOrigins)
	usersH := users.NewHandler(usersSvc, authn, d.Limits)
	catalogSvc := catalog.NewService(sqlc.New(d.Pool))
	notificationsSvc := notifications.NewService(d.Pool)
	matchQueue := matching.NewQueue()
	listingsSvc := listings.NewService(listings.Deps{
		Pool: d.Pool, Catalog: catalogSvc, Profiles: usersSvc, Storage: d.Storage, Audit: rec,
		Limits: d.Limits, Secret: d.MediaSecret, Hook: matchQueue, Notifier: notificationsSvc, Box: d.DataBox, Log: d.Log,
	})
	listingsH := listings.NewHandler(listingsSvc, authn, d.Limits)
	matchCfg := d.Matching
	if matchCfg.AppBaseURL == "" {
		matchCfg.AppBaseURL = d.Identity.AppBaseURL
	}
	matchingSvc := matching.NewService(matching.Deps{
		Pool: d.Pool, Queue: matchQueue, Listings: listingsSvc, Catalog: catalogSvc, Recipients: usersSvc,
		Notifier: notificationsSvc, Mailer: d.Mailer, Limits: d.Limits, Audit: rec, Log: d.Log,
		Config: matchCfg, SyncEmail: d.SyncEmail,
	})
	claimsCfg := d.Claims
	if claimsCfg.AppBaseURL == "" {
		claimsCfg.AppBaseURL = d.Identity.AppBaseURL
	}
	claimsSvc := claims.NewService(claims.Deps{
		Pool: d.Pool, Box: d.DataBox, Listings: listingsSvc, Profiles: usersSvc, Notifier: notificationsSvc,
		Matches: matchingSvc, Mailer: d.Mailer, Audit: rec, Log: d.Log, Config: claimsCfg, SyncEmail: d.SyncEmail,
	})
	listingsSvc.SetClosedHook(claimsSvc)
	rewardsSvc := rewards.NewService(rewards.Deps{
		Pool: d.Pool, Claims: claimsSvc, Notifier: notificationsSvc, Audit: rec, Log: d.Log,
		Config: rewards.Config{AppBaseURL: claimsCfg.AppBaseURL},
	})
	var callback http.Handler
	if d.Payme != nil {
		adapter := payme.New(*d.Payme, d.Pool, rewardsSvc.Ledger(), d.Log, nil)
		rewardsSvc.Provider = payments.Provider(adapter)
		callback = adapter
	}
	claimsSvc.AddDecisionHook(rewardsSvc)
	messagingSvc := messaging.NewService(messaging.Deps{
		Pool: d.Pool, Box: d.DataBox, Claims: claimsSvc, Rewards: rewardsSvc, Listings: listingsSvc, Profiles: usersSvc,
		Notifier: notificationsSvc, Limits: d.Limits, Audit: rec, Log: d.Log,
	})
	claimsSvc.AddDecisionHook(messagingSvc)
	// Account deletion: each module refuses (open work) or cleans up its own data.
	for _, h := range []identity.AccountHook{claimsSvc, messagingSvc, rewardsSvc, listingsSvc, usersSvc} {
		identitySvc.AddAccountHook(h)
	}
	hub := realtime.NewHub(d.Log)
	realtimeH := realtime.NewHandler(hub, realtime.NewTickets(d.MediaSecret), authn, d.Limits, d.AllowedOrigins, d.Log)

	r := chi.NewRouter()
	r.NotFound(httpx.NotFound)
	if d.PublicDir != "" {
		site, err := webapp.Handler(d.PublicDir, http.HandlerFunc(httpx.NotFound))
		if err != nil {
			panic(err) // startup configuration error: PUBLIC_DIR without a build
		}
		r.NotFound(site.ServeHTTP)
	}
	r.MethodNotAllowed(httpx.MethodNotAllowed)

	r.Use(httpx.RequestID)
	if d.TrustProxy {
		r.Use(httpx.TrustedProxy(d.ProxyHops, d.ClientIPHeader))
	}
	r.Use(httpx.ClientMeta)
	r.Use(i18n.Middleware)
	r.Use(httpx.Logger(d.Log))
	r.Use(httpx.Recoverer(d.Log))
	r.Use(httpx.SecureHeaders)
	if d.HSTS {
		r.Use(func(next http.Handler) http.Handler {
			return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.Header().Set("Strict-Transport-Security", "max-age=31536000; includeSubDomains")
				next.ServeHTTP(w, r)
			})
		})
	}
	r.Use(httpx.MaxBodySize(maxBodyBytes))
	r.Use(cors.Handler(cors.Options{
		AllowedOrigins:   d.AllowedOrigins,
		AllowedMethods:   []string{"GET", "POST", "PUT", "PATCH", "DELETE", "OPTIONS"},
		AllowedHeaders:   []string{"Accept", "Authorization", "Content-Type", "X-Requested-With", httpx.RequestIDHeader},
		ExposedHeaders:   []string{httpx.RequestIDHeader, "Retry-After"},
		AllowCredentials: true,
		MaxAge:           300,
	}))

	// The WebSocket lives for minutes: it is the one route without a request timeout.
	r.Get("/api/v1/realtime", realtimeH.Connect)

	hh := health.NewHandler(d.Version, d.Checkers...)
	r.With(middleware.Timeout(30*time.Second)).Get("/healthz", hh.Live)
	r.With(middleware.Timeout(30*time.Second)).Get("/readyz", hh.Ready)

	r.Route("/api/v1", func(r chi.Router) {
		r.Use(middleware.Timeout(30 * time.Second))
		r.Get("/meta", metaHandler(d.Version))
		r.Route("/auth", identityH.Routes)
		usersH.Routes(r)
		catalog.NewHandler(catalogSvc).Routes(r)
		listingsH.Routes(r)
		matching.NewHandler(matchingSvc, authn).Routes(r)
		claims.NewHandler(claimsSvc, authn, d.Limits).Routes(r)
		rewards.NewHandler(rewardsSvc, authn, d.Limits, callback).Routes(r)
		notifications.NewHandler(notificationsSvc, authn).Routes(r)
		messaging.NewHandler(messagingSvc, authn, d.Limits).Routes(r)
		realtimeH.Routes(r)
		admin.NewHandler(admin.Deps{
			Pool: d.Pool, Audit: rec, Users: usersSvc, Listings: listingsSvc, Claims: claimsSvc,
			Rewards: rewardsSvc, Messaging: messagingSvc, Matching: matchingSvc, Version: d.Version, Payments: paymentsStatus(d.Payme),
		}, authn).Routes(r)
	})
	return &App{Handler: r, Identity: identitySvc, Matching: matchingSvc, Claims: claimsSvc, Rewards: rewardsSvc,
		Realtime: hub, Messaging: messagingSvc, Listings: listingsSvc, Users: usersSvc}
}

type meta struct {
	Name     string   `json:"name"`
	Version  string   `json:"version"`
	Region   string   `json:"region"`
	Currency string   `json:"currency"`
	Locales  []string `json:"locales"`
}

// metaHandler returns public, non-sensitive platform information used by
// the frontend (region, currency, supported locales).
func metaHandler(version string) http.HandlerFunc {
	body := meta{Name: "TOPAMIZ", Version: version, Region: "UZ", Currency: "UZS", Locales: []string{"uz", "ru", "en"}}
	return func(w http.ResponseWriter, _ *http.Request) {
		httpx.JSON(w, http.StatusOK, body)
	}
}

func paymentsStatus(c *payme.Config) admin.PaymentsStatus {
	switch {
	case c == nil:
		return admin.PaymentsStatus{Mode: "disabled"}
	case c.Live:
		return admin.PaymentsStatus{Mode: "live", FiscalReceipt: c.Fiscal != nil, IPAllowlist: len(c.AllowedIPs) > 0}
	default:
		return admin.PaymentsStatus{Mode: "sandbox", FiscalReceipt: c.Fiscal != nil, IPAllowlist: len(c.AllowedIPs) > 0}
	}
}
