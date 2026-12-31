package httpx

import "net/http"

var ErrUntrustedOrigin = NewError(http.StatusForbidden, "untrusted_origin", "So'rov manbasi ishonchli emas")

// RequireTrustedOrigin protects cookie-authenticated endpoints from CSRF.
// Browsers always send Origin on cross-site POSTs, so a request must either
// carry an allowed Origin or, when Origin is absent (non-browser clients),
// the X-Requested-With header that a cross-site form cannot set.
func RequireTrustedOrigin(allowed []string) func(http.Handler) http.Handler {
	set := make(map[string]struct{}, len(allowed))
	for _, o := range allowed {
		set[o] = struct{}{}
	}
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			origin := r.Header.Get("Origin")
			if origin == "" {
				if r.Header.Get("X-Requested-With") == "" {
					WriteError(w, r, ErrUntrustedOrigin)
					return
				}
			} else if _, ok := set[origin]; !ok {
				WriteError(w, r, ErrUntrustedOrigin)
				return
			}
			next.ServeHTTP(w, r)
		})
	}
}
