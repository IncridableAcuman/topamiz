package webapp

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestHandler(t *testing.T) {
	dir := t.TempDir()
	must := func(err error) {
		if err != nil {
			t.Fatal(err)
		}
	}
	must(os.WriteFile(filepath.Join(dir, "index.html"), []byte(`<html><script>var a=1</script><div id="root"></div></html>`), 0o644))
	must(os.Mkdir(filepath.Join(dir, "assets"), 0o755))
	must(os.WriteFile(filepath.Join(dir, "assets", "app-abc.js"), []byte("console.log(1)"), 0o644))
	must(os.WriteFile(filepath.Join(dir, "favicon.svg"), []byte("<svg/>"), 0o644))
	secret := filepath.Join(filepath.Dir(dir), "secret.txt")
	must(os.WriteFile(secret, []byte("nope"), 0o644))

	api := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(418) })
	h, err := Handler(dir, api)
	must(err)
	get := func(method, p string) *httptest.ResponseRecorder {
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, httptest.NewRequest(method, p, nil))
		return rec
	}

	if r := get("GET", "/assets/app-abc.js"); r.Code != 200 || !strings.Contains(r.Header().Get("Cache-Control"), "immutable") {
		t.Fatalf("asset: %d %q", r.Code, r.Header().Get("Cache-Control"))
	}
	for _, p := range []string{"/", "/listings/123", "/admin/reports?tab=messages"} {
		r := get("GET", p)
		if r.Code != 200 || !strings.Contains(r.Body.String(), `id="root"`) || r.Header().Get("Cache-Control") != "no-cache" {
			t.Fatalf("%s: %d %q", p, r.Code, r.Header().Get("Cache-Control"))
		}
		csp := r.Header().Get("Content-Security-Policy")
		if !strings.Contains(csp, "'sha256-") || !strings.Contains(csp, "frame-ancestors 'none'") || strings.Contains(csp, "unsafe-eval") {
			t.Fatalf("csp %q", csp)
		}
	}
	if r := get("GET", "/assets/missing.js"); r.Code != 404 {
		t.Fatalf("missing asset: %d", r.Code)
	}
	if r := get("GET", "/api/v1/nope"); r.Code != 418 {
		t.Fatalf("api path went to the app: %d", r.Code)
	}
	if r := get("POST", "/listings"); r.Code != 418 {
		t.Fatalf("POST served the app: %d", r.Code)
	}
	if r := get("GET", "/../secret.txt"); strings.Contains(r.Body.String(), "nope") {
		t.Fatal("path traversal")
	}
}
