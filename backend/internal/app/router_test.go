package app

import (
	"context"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/topamiz/topamiz/backend/internal/platform/health"
	"github.com/topamiz/topamiz/backend/internal/platform/mailer"
	"github.com/topamiz/topamiz/backend/internal/platform/password"
	"github.com/topamiz/topamiz/backend/internal/platform/ratelimit"
	"github.com/topamiz/topamiz/backend/internal/platform/storage"
	"github.com/topamiz/topamiz/backend/internal/platform/token"
)

func newTestServer(t *testing.T) *httptest.Server {
	t.Helper()
	h := New(Deps{
		Issuer:         token.NewIssuer([]byte("0123456789abcdef0123456789abcdef"), "topamiz", time.Minute),
		Hasher:         password.NewHasher(password.TestParams),
		Limits:         ratelimit.NewMemoryStore(),
		Storage:        storage.NewMemory(),
		Mailer:         &mailer.Capture{},
		Log:            slog.New(slog.NewTextHandler(io.Discard, nil)),
		Version:        "test",
		AllowedOrigins: []string{"http://localhost:5173"},
		Checkers: []health.Checker{
			health.CheckFunc{N: "postgres", F: func(context.Context) error { return nil }},
		},
	}).Handler
	srv := httptest.NewServer(h)
	t.Cleanup(srv.Close)
	return srv
}

func TestMetaEndpoint(t *testing.T) {
	srv := newTestServer(t)
	res, err := http.Get(srv.URL + "/api/v1/meta")
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		t.Fatalf("status %d", res.StatusCode)
	}
	var m meta
	if err := json.NewDecoder(res.Body).Decode(&m); err != nil {
		t.Fatal(err)
	}
	if m.Region != "UZ" || m.Currency != "UZS" {
		t.Fatalf("unexpected meta: %+v", m)
	}
}

func TestSecurityHeadersAndRequestID(t *testing.T) {
	srv := newTestServer(t)
	res, err := http.Get(srv.URL + "/healthz")
	if err != nil {
		t.Fatal(err)
	}
	res.Body.Close()
	for _, h := range []string{"X-Content-Type-Options", "X-Frame-Options", "Content-Security-Policy", "X-Request-ID"} {
		if res.Header.Get(h) == "" {
			t.Errorf("missing header %s", h)
		}
	}
}

func TestUnsafeRequestIDIsReplaced(t *testing.T) {
	srv := newTestServer(t)
	req, _ := http.NewRequest(http.MethodGet, srv.URL+"/healthz", nil)
	req.Header.Set("X-Request-ID", "<script>alert(1)</script>")
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	res.Body.Close()
	if got := res.Header.Get("X-Request-ID"); got == "" || got == "<script>alert(1)</script>" {
		t.Fatalf("unsafe request id echoed: %q", got)
	}
}

func TestNotFoundUsesErrorEnvelope(t *testing.T) {
	srv := newTestServer(t)
	res, err := http.Get(srv.URL + "/api/v1/nope")
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusNotFound {
		t.Fatalf("status %d", res.StatusCode)
	}
	var body struct {
		Error struct{ Code string } `json:"error"`
	}
	_ = json.NewDecoder(res.Body).Decode(&body)
	if body.Error.Code != "not_found" {
		t.Fatalf("unexpected body: %+v", body)
	}
}

func TestCORS(t *testing.T) {
	srv := newTestServer(t)
	for origin, allowed := range map[string]bool{"http://localhost:5173": true, "https://evil.example": false} {
		req, _ := http.NewRequest(http.MethodOptions, srv.URL+"/api/v1/meta", nil)
		req.Header.Set("Origin", origin)
		req.Header.Set("Access-Control-Request-Method", "GET")
		res, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		res.Body.Close()
		got := res.Header.Get("Access-Control-Allow-Origin") == origin
		if got != allowed {
			t.Errorf("origin %s: allowed=%v, want %v", origin, got, allowed)
		}
	}
}
