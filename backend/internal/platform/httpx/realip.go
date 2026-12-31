package httpx

import (
	"net"
	"net/http"
	"strings"
)

// TrustedProxy replaces r.RemoteAddr with the client IP as seen by a proxy
// we run behind. It never takes the left-most X-Forwarded-For entry, which
// the client controls: with hops = N it takes the N-th address from the
// right (each trusted proxy appends the peer it saw). With header set
// (e.g. a header the edge always overwrites), that single header is used.
// Invalid values leave RemoteAddr unchanged.
func TrustedProxy(hops int, header string) func(http.Handler) http.Handler {
	if hops < 1 {
		hops = 1
	}
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			var ip string
			if header != "" {
				ip = strings.TrimSpace(r.Header.Get(header))
			} else {
				var parts []string
				for _, v := range r.Header.Values("X-Forwarded-For") {
					for p := range strings.SplitSeq(v, ",") {
						if p = strings.TrimSpace(p); p != "" {
							parts = append(parts, p)
						}
					}
				}
				if len(parts) >= hops {
					ip = parts[len(parts)-hops]
				}
			}
			if parsed := net.ParseIP(ip); parsed != nil {
				r.RemoteAddr = net.JoinHostPort(parsed.String(), "0")
			}
			next.ServeHTTP(w, r)
		})
	}
}
