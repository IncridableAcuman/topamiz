// Command api starts the TOPAMIZ HTTP API.
package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/topamiz/topamiz/backend/internal/app"
	"github.com/topamiz/topamiz/backend/internal/claims"
	"github.com/topamiz/topamiz/backend/internal/identity"
	"github.com/topamiz/topamiz/backend/internal/matching"
	"github.com/topamiz/topamiz/backend/internal/payments/payme"
	"github.com/topamiz/topamiz/backend/internal/platform/cache"
	"github.com/topamiz/topamiz/backend/internal/platform/config"
	"github.com/topamiz/topamiz/backend/internal/platform/database"
	"github.com/topamiz/topamiz/backend/internal/platform/health"
	"github.com/topamiz/topamiz/backend/internal/platform/logger"
	"github.com/topamiz/topamiz/backend/internal/platform/mailer"
	"github.com/topamiz/topamiz/backend/internal/platform/password"
	"github.com/topamiz/topamiz/backend/internal/platform/ratelimit"
	"github.com/topamiz/topamiz/backend/internal/platform/secretbox"
	"github.com/topamiz/topamiz/backend/internal/platform/storage"
	"github.com/topamiz/topamiz/backend/internal/platform/token"
)

// version is set at build time: -ldflags "-X main.version=..."
var version = "dev"

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, "fatal:", err)
		os.Exit(1)
	}
}

func run() error {
	cfg, err := config.FromEnv()
	if err != nil {
		return fmt.Errorf("config: %w", err)
	}
	log := logger.New(os.Stdout, cfg.Log.Level, cfg.Log.Format).With("service", "topamiz-api", "env", cfg.Env)
	slog.SetDefault(log)

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	pool, err := database.Connect(ctx, cfg.Database)
	if err != nil {
		return err
	}
	defer pool.Close()

	if err := database.Migrate(ctx, pool, log); err != nil {
		return err
	}

	rdb, err := cache.Connect(ctx, cfg.Redis)
	if err != nil {
		return err
	}
	defer rdb.Close()

	store, err := retry(ctx, log, "object storage", 15, 2*time.Second, func() (*storage.S3, error) {
		return storage.NewS3(ctx, cfg.S3)
	})
	if err != nil {
		return err
	}

	weights, err := matching.ParseWeights(cfg.Matching.Weights)
	if err != nil {
		return err
	}

	dataBox, err := secretbox.NewRing(cfg.DataKeys, cfg.DataKeyID)
	if err != nil {
		return err
	}
	// Key IDs only — never key material.
	log.Info("data encryption", "active_key", dataBox.ActiveKey(), "keys", fmt.Sprint(dataBox.KeyIDs()))
	if os.Getenv("DATA_ENCRYPTION_KEY") == "" && os.Getenv("DATA_ENCRYPTION_KEYS") == "" {
		log.Warn("DATA_ENCRYPTION_KEY is not set: using a key derived from JWT_SECRET (development only); changing JWT_SECRET makes stored verification answers unreadable")
	}

	var paymeCfg *payme.Config
	if p := cfg.Payments; p.On() {
		paymeCfg = &payme.Config{MerchantID: p.PaymeMerchantID, Key: p.PaymeKey,
			CheckoutURL: p.PaymeCheckoutURL, AccountField: p.PaymeAccount,
			AllowedIPs: p.PaymeAllowedIPs, Live: p.Mode == config.PaymentsLive}
		if p.FiscalIKPU != "" {
			paymeCfg.Fiscal = &payme.Fiscal{Title: p.FiscalTitle, IKPU: p.FiscalIKPU, PackageCode: p.FiscalPackageCode, VATPercent: p.FiscalVATPercent}
		}
		if paymeCfg.Live {
			log.Info("payments: Payme LIVE mode — real money", "checkout", p.PaymeCheckoutURL, "fiscal_receipt", paymeCfg.Fiscal != nil)
		} else {
			log.Warn("payments: Payme SANDBOX mode — no real money is taken", "fiscal_receipt", paymeCfg.Fiscal != nil)
		}
	}

	application := app.New(app.Deps{
		Log:            log,
		Version:        version,
		AllowedOrigins: cfg.CORS.AllowedOrigins,
		TrustProxy:     cfg.TrustProxy,
		ProxyHops:      cfg.ProxyHops,
		ClientIPHeader: cfg.ClientIPHeader,
		Checkers: []health.Checker{
			health.CheckFunc{N: "postgres", F: pool.Ping},
			health.CheckFunc{N: "redis", F: func(ctx context.Context) error { return rdb.Ping(ctx).Err() }},
			health.CheckFunc{N: "storage", F: store.Ping},
		},
		Pool:            pool,
		Limits:          ratelimit.Scaled(ratelimit.NewRedisStore(rdb), int64(cfg.RateLimitMultiplier)),
		Storage:         store,
		MediaSecret:     cfg.Auth.MediaSigningKey,
		DataBox:         dataBox,
		BootstrapAdmins: cfg.BootstrapAdmins,
		PublicDir:       cfg.PublicDir,
		HSTS:            cfg.Env == config.EnvProduction,
		Payme:           paymeCfg,
		Claims:          claims.Config{ReviewTTL: cfg.Claims.ReviewTTL, AnswerTTL: cfg.Claims.AnswerTTL, AppBaseURL: cfg.AppBaseURL},
		Matching: matching.Config{
			Weights: weights, MinScore: cfg.Matching.MinScore, EmailScore: cfg.Matching.EmailScore, AppBaseURL: cfg.AppBaseURL,
		},
		Mailer: mailer.NewSMTP(mailer.SMTPConfig{
			Host: cfg.SMTP.Host, Port: cfg.SMTP.Port, Username: cfg.SMTP.Username, Password: cfg.SMTP.Password, From: cfg.SMTP.From,
		}),
		Hasher: password.NewHasher(password.Params{
			Memory: cfg.Auth.Argon2Memory, Iterations: cfg.Auth.Argon2Time, Parallelism: cfg.Auth.Argon2Threads, SaltLength: 16, KeyLength: 32,
			MaxConcurrent: cfg.Auth.Argon2MaxConcurrent,
		}),
		Issuer:   token.NewIssuer(cfg.Auth.JWTSecret, cfg.Auth.JWTIssuer, cfg.Auth.AccessTTL),
		Identity: identity.DefaultConfig(cfg.AppBaseURL, cfg.Auth.RefreshTTL, cfg.Auth.SessionMaxAge),
		Cookie:   identity.CookieConfig{Secure: cfg.Auth.CookieSecure, Domain: cfg.Auth.CookieDomain},
	})

	if n, err := application.Listings.EncryptLegacyPrivate(ctx); err != nil {
		return fmt.Errorf("encrypting legacy listing private details: %w", err)
	} else if n > 0 {
		log.Info("listing private details encrypted", "count", n)
	}
	if n, err := application.Users.PromoteBootstrapAdmins(ctx); err != nil {
		log.Warn("bootstrap admins failed", "err", err)
	} else if n > 0 {
		log.Info("bootstrap admins promoted", "count", n)
	}

	go application.Matching.Run(ctx)
	go application.Realtime.Run(ctx, pool)

	go runEvery(ctx, time.Hour, func() {
		if err := application.Identity.CleanupExpired(ctx); err != nil {
			log.Warn("auth cleanup failed", "err", err)
		}
		if n, err := application.Claims.Expire(ctx); err != nil {
			log.Warn("claim expiry failed", "err", err)
		} else if n > 0 {
			log.Info("claims expired", "count", n)
		}
		if n, err := application.Messaging.RemindStalled(ctx); err != nil {
			log.Warn("handover reminders failed", "err", err)
		} else if n > 0 {
			log.Info("handover reminders sent", "count", n)
		}
	})

	srv := &http.Server{
		Addr:              cfg.HTTP.Addr,
		Handler:           application.Handler,
		ReadTimeout:       cfg.HTTP.ReadTimeout,
		ReadHeaderTimeout: cfg.HTTP.ReadTimeout,
		WriteTimeout:      cfg.HTTP.WriteTimeout,
		IdleTimeout:       cfg.HTTP.IdleTimeout,
		ErrorLog:          slog.NewLogLogger(log.Handler(), slog.LevelWarn),
	}

	errCh := make(chan error, 1)
	go func() {
		log.Info("http server listening", "addr", cfg.HTTP.Addr, "version", version)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			errCh <- err
		}
		close(errCh)
	}()

	select {
	case err := <-errCh:
		return fmt.Errorf("http server: %w", err)
	case <-ctx.Done():
	}

	log.Info("shutting down", "timeout", cfg.HTTP.ShutdownTimeout)
	shutdownCtx, cancel := context.WithTimeout(context.Background(), cfg.HTTP.ShutdownTimeout)
	defer cancel()
	if err := srv.Shutdown(shutdownCtx); err != nil {
		return fmt.Errorf("graceful shutdown: %w", err)
	}
	log.Info("shutdown complete")
	return nil
}

// runEvery calls f immediately and then every interval until ctx is done.
func runEvery(ctx context.Context, interval time.Duration, f func()) {
	t := time.NewTicker(interval)
	defer t.Stop()
	for {
		f()
		select {
		case <-ctx.Done():
			return
		case <-t.C:
		}
	}
}

// retry calls f until it succeeds, attempts run out or ctx ends. Used for
// dependencies that may still be starting (containers, storage gateways).
func retry[T any](ctx context.Context, log *slog.Logger, name string, attempts int, wait time.Duration, f func() (T, error)) (T, error) {
	var zero T
	var err error
	for i := 1; i <= attempts; i++ {
		var v T
		if v, err = f(); err == nil {
			return v, nil
		}
		log.Warn("dependency not ready", "dependency", name, "attempt", i, "err", err)
		select {
		case <-ctx.Done():
			return zero, ctx.Err()
		case <-time.After(wait):
		}
	}
	return zero, fmt.Errorf("%s: %w", name, err)
}
