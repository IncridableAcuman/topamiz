package httpx

import (
	"context"
	"net"
	"net/http"
)

type clientKey struct{}

// Client describes who sent the request; used for sessions and audit logs.
type Client struct {
	IP        string
	UserAgent string
}

// ClientMeta stores the caller's IP and (truncated) User-Agent in the context.
func ClientMeta(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ip, _, err := net.SplitHostPort(r.RemoteAddr)
		if err != nil {
			ip = r.RemoteAddr
		}
		ua := r.UserAgent()
		if len(ua) > 256 {
			ua = ua[:256]
		}
		next.ServeHTTP(w, r.WithContext(context.WithValue(r.Context(), clientKey{}, Client{IP: ip, UserAgent: ua})))
	})
}

func ClientFrom(ctx context.Context) Client {
	c, _ := ctx.Value(clientKey{}).(Client)
	return c
}

// WithClient is for tests and background jobs.
func WithClient(ctx context.Context, c Client) context.Context {
	return context.WithValue(ctx, clientKey{}, c)
}
