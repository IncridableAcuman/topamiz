// Package webapp serves the built single-page app (frontend/dist) from the
// API process, so the site, the API and the WebSocket share one origin:
// the refresh cookie stays first-party and no CORS is needed in production.
package webapp

import (
	"bytes"
	"crypto/sha256"
	"encoding/base64"
	"fmt"
	"net/http"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"strings"
	"time"
)

// Handler serves files from dir. Hashed build assets are cached for a year;
// every other path that is not a file gets index.html (client-side routes).
// Paths under /api/ are left to notFound so unknown API routes stay JSON.
func Handler(dir string, notFound http.Handler) (http.Handler, error) {
	index, err := os.ReadFile(filepath.Join(dir, "index.html"))
	if err != nil {
		return nil, fmt.Errorf("webapp: %w", err)
	}
	csp := policy(index)
	modTime := time.Now()
	root := http.Dir(dir)
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.HasPrefix(r.URL.Path, "/api/") || (r.Method != http.MethodGet && r.Method != http.MethodHead) {
			notFound.ServeHTTP(w, r)
			return
		}
		h := w.Header()
		h.Set("Content-Security-Policy", csp)
		clean := path.Clean("/" + r.URL.Path)
		if clean != "/" && clean != "/index.html" {
			if f, err := root.Open(clean); err == nil {
				st, err := f.Stat()
				if err == nil && !st.IsDir() {
					if strings.HasPrefix(clean, "/assets/") {
						h.Set("Cache-Control", "public, max-age=31536000, immutable")
					} else {
						h.Set("Cache-Control", "public, max-age=3600")
					}
					http.ServeContent(w, r, st.Name(), st.ModTime(), f)
					_ = f.Close()
					return
				}
				_ = f.Close()
			}
			if path.Ext(clean) != "" {
				// A missing asset is a real 404, not the app shell.
				http.NotFound(w, r)
				return
			}
		}
		h.Set("Cache-Control", "no-cache")
		h.Set("Content-Type", "text/html; charset=utf-8")
		http.ServeContent(w, r, "index.html", modTime, bytes.NewReader(index))
	}), nil
}

var inlineScript = regexp.MustCompile(`(?s)<script>(.*?)</script>`)

// policy is the page CSP: own origin only, plus the hashes of the inline
// scripts in index.html (the theme script that runs before first paint).
func policy(index []byte) string {
	scripts := []string{"'self'"}
	for _, m := range inlineScript.FindAllSubmatch(index, -1) {
		sum := sha256.Sum256(m[1])
		scripts = append(scripts, "'sha256-"+base64.StdEncoding.EncodeToString(sum[:])+"'")
	}
	return strings.Join([]string{
		"default-src 'self'",
		"script-src " + strings.Join(scripts, " "),
		"style-src 'self' 'unsafe-inline'",
		"img-src 'self' data: blob:",
		"font-src 'self' data:",
		"connect-src 'self'",
		"object-src 'none'",
		"base-uri 'self'",
		"form-action 'self'",
		"frame-ancestors 'none'",
	}, "; ")
}
