package health

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func ok(name string) Checker {
	return CheckFunc{N: name, F: func(context.Context) error { return nil }}
}

func failing(name string) Checker {
	return CheckFunc{N: name, F: func(context.Context) error { return errors.New("dial tcp: secret-host:5432 refused") }}
}

func TestLive(t *testing.T) {
	h := NewHandler("test", failing("postgres"))
	rr := httptest.NewRecorder()
	h.Live(rr, httptest.NewRequest(http.MethodGet, "/healthz", nil))
	if rr.Code != http.StatusOK {
		t.Fatalf("live should not depend on checkers, got %d", rr.Code)
	}
}

func TestReadyAllHealthy(t *testing.T) {
	h := NewHandler("test", ok("postgres"), ok("redis"))
	rr := httptest.NewRecorder()
	h.Ready(rr, httptest.NewRequest(http.MethodGet, "/readyz", nil))
	if rr.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", rr.Code)
	}
}

func TestReadyDependencyDownHidesDetails(t *testing.T) {
	h := NewHandler("test", ok("postgres"), failing("redis"))
	rr := httptest.NewRecorder()
	h.Ready(rr, httptest.NewRequest(http.MethodGet, "/readyz", nil))
	if rr.Code != http.StatusServiceUnavailable {
		t.Fatalf("expected 503, got %d", rr.Code)
	}
	var body response
	if err := json.Unmarshal(rr.Body.Bytes(), &body); err != nil {
		t.Fatal(err)
	}
	if body.Checks["redis"] != "unavailable" || body.Checks["postgres"] != "ok" {
		t.Fatalf("unexpected checks: %v", body.Checks)
	}
	if got := rr.Body.String(); strings.Contains(got, "secret-host") {
		t.Fatalf("error details leaked: %s", got)
	}
}
