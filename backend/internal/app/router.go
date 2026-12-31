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

	"github.com/topamiz/topamiz/backend/internal/platform/health"
	"github.com/topamiz/topamiz/backend/internal/platform/httpx"
)

type Deps struct {
	Log            *slog.Logger
	Version        string
	AllowedOrigins []string
	Checkers       []health.Checker
}

const maxBodyBytes = 1 << 20 // 1 MiB; uploads get their own limit in Phase 2.

func NewRouter(d Deps) http.Handler {
	r := chi.NewRouter()
	r.NotFound(httpx.NotFound)
	r.MethodNotAllowed(httpx.MethodNotAllowed)

	r.Use(httpx.RequestID)
	r.Use(middleware.RealIP)
	r.Use(httpx.Logger(d.Log))
	r.Use(httpx.Recoverer(d.Log))
	r.Use(httpx.SecureHeaders)
	r.Use(httpx.MaxBodySize(maxBodyBytes))
	r.Use(middleware.Timeout(30 * time.Second))
	r.Use(cors.Handler(cors.Options{
		AllowedOrigins:   d.AllowedOrigins,
		AllowedMethods:   []string{"GET", "POST", "PUT", "PATCH", "DELETE", "OPTIONS"},
		AllowedHeaders:   []string{"Accept", "Authorization", "Content-Type", httpx.RequestIDHeader},
		ExposedHeaders:   []string{httpx.RequestIDHeader},
		AllowCredentials: true,
		MaxAge:           300,
	}))

	hh := health.NewHandler(d.Version, d.Checkers...)
	r.Get("/healthz", hh.Live)
	r.Get("/readyz", hh.Ready)

	r.Route("/api/v1", func(r chi.Router) {
		r.Get("/meta", metaHandler(d.Version))
		// Business modules mount here from Phase 1 onwards.
	})
	return r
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
	body := meta{Name: "TOPAMIZ", Version: version, Region: "UZ", Currency: "UZS", Locales: []string{"uz", "ru"}}
	return func(w http.ResponseWriter, _ *http.Request) {
		httpx.JSON(w, http.StatusOK, body)
	}
}
