package ratelimit

import (
	"log/slog"
	"net"
	"net/http"
	"strconv"
	"time"

	"github.com/topamiz/topamiz/backend/internal/platform/httpx"
)

var ErrTooManyRequests = httpx.NewError(http.StatusTooManyRequests, "rate_limited", "Juda ko'p urinish. Birozdan keyin qayta urinib ko'ring.")

// ErrUnavailable is returned by limiters that fail closed.
var ErrUnavailable = httpx.NewError(http.StatusServiceUnavailable, "rate_limiter_unavailable", "Xizmat vaqtincha mavjud emas. Birozdan keyin qayta urinib ko'ring.")

// PerIP limits requests per client IP for the wrapped routes. name scopes
// the counter so different route groups have separate budgets. If the store
// fails the request is allowed (fail-open) and the error is logged.
func PerIP(store Store, name string, limit int64, window time.Duration) func(http.Handler) http.Handler {
	return perIP(store, name, limit, window, false)
}

// PerIPStrict is PerIP for brute-force targets (login, registration, password
// reset): when the store fails the request is refused, not let through.
func PerIPStrict(store Store, name string, limit int64, window time.Duration) func(http.Handler) http.Handler {
	return perIP(store, name, limit, window, true)
}

func perIP(store Store, name string, limit int64, window time.Duration, failClosed bool) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			key := "ip:" + name + ":" + ClientIP(r)
			n, ttl, err := store.Hit(r.Context(), key, window)
			if err != nil {
				slog.WarnContext(r.Context(), "rate limiter unavailable", "err", err, "fail_closed", failClosed)
				if failClosed {
					httpx.WriteError(w, r, ErrUnavailable)
					return
				}
				next.ServeHTTP(w, r)
				return
			}
			w.Header().Set("X-RateLimit-Limit", strconv.FormatInt(limit, 10))
			w.Header().Set("X-RateLimit-Remaining", strconv.FormatInt(max(0, limit-n), 10))
			if n > limit {
				w.Header().Set("Retry-After", strconv.Itoa(int(ttl.Seconds())+1))
				httpx.WriteError(w, r, ErrTooManyRequests)
				return
			}
			next.ServeHTTP(w, r)
		})
	}
}

// ClientIP returns the request's remote IP. chi's RealIP middleware has
// already replaced RemoteAddr when the API runs behind a trusted proxy.
func ClientIP(r *http.Request) string {
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		return r.RemoteAddr
	}
	return host
}
