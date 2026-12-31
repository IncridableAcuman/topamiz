// Package health exposes liveness and readiness probes.
package health

import (
	"context"
	"net/http"
	"sync"
	"time"

	"github.com/topamiz/topamiz/backend/internal/platform/httpx"
)

// Checker verifies one dependency (database, cache, ...).
type Checker interface {
	Name() string
	Check(ctx context.Context) error
}

type CheckFunc struct {
	N string
	F func(ctx context.Context) error
}

func (c CheckFunc) Name() string                    { return c.N }
func (c CheckFunc) Check(ctx context.Context) error { return c.F(ctx) }

type Handler struct {
	version  string
	checkers []Checker
	timeout  time.Duration
}

func NewHandler(version string, checkers ...Checker) *Handler {
	return &Handler{version: version, checkers: checkers, timeout: 2 * time.Second}
}

type response struct {
	Status  string            `json:"status"`
	Version string            `json:"version,omitempty"`
	Checks  map[string]string `json:"checks,omitempty"`
}

// Live reports that the process is running. It never touches dependencies.
func (h *Handler) Live(w http.ResponseWriter, _ *http.Request) {
	httpx.JSON(w, http.StatusOK, response{Status: "ok", Version: h.version})
}

// Ready reports whether every dependency is reachable. Error details are
// not returned, only the per-dependency status.
func (h *Handler) Ready(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), h.timeout)
	defer cancel()

	var (
		mu     sync.Mutex
		wg     sync.WaitGroup
		checks = make(map[string]string, len(h.checkers))
		ok     = true
	)
	for _, c := range h.checkers {
		wg.Add(1)
		go func(c Checker) {
			defer wg.Done()
			err := c.Check(ctx)
			mu.Lock()
			defer mu.Unlock()
			if err != nil {
				checks[c.Name()] = "unavailable"
				ok = false
				return
			}
			checks[c.Name()] = "ok"
		}(c)
	}
	wg.Wait()

	status, code := "ok", http.StatusOK
	if !ok {
		status, code = "unavailable", http.StatusServiceUnavailable
	}
	httpx.JSON(w, code, response{Status: status, Version: h.version, Checks: checks})
}
