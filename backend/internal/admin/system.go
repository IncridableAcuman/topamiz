package admin

import (
	"net/http"
	"runtime"
	"time"

	"github.com/topamiz/topamiz/backend/internal/matching"
	"github.com/topamiz/topamiz/backend/internal/platform/httpx"
)

var started = time.Now()

// System is the operator's view of one API instance: what an alert would
// look at first. It carries no personal data.
type System struct {
	Version       string  `json:"version"`
	UptimeSeconds int64   `json:"uptime_seconds"`
	Goroutines    int     `json:"goroutines"`
	HeapMiB       float64 `json:"heap_mib"`
	SysMiB        float64 `json:"sys_mib"`
	GCCycles      uint32  `json:"gc_cycles"`
	DB            struct {
		MaxConns      int32   `json:"max_conns"`
		TotalConns    int32   `json:"total_conns"`
		AcquiredConns int32   `json:"acquired_conns"`
		IdleConns     int32   `json:"idle_conns"`
		WaitCount     int64   `json:"wait_count"`    // acquisitions that had to wait for a free connection
		WaitMillis    float64 `json:"wait_ms_total"` // total time spent waiting
		PingMillis    float64 `json:"ping_ms"`
	} `json:"db"`
	Matching matching.Backlog `json:"matching"`
	Payments PaymentsStatus   `json:"payments"`
}

func (h *Handler) system(w http.ResponseWriter, r *http.Request) {
	var out System
	out.Version = h.d.Version
	out.UptimeSeconds = int64(time.Since(started).Seconds())
	out.Goroutines = runtime.NumGoroutine()
	var m runtime.MemStats
	runtime.ReadMemStats(&m)
	out.HeapMiB = float64(m.HeapAlloc) / (1 << 20)
	out.SysMiB = float64(m.Sys) / (1 << 20)
	out.GCCycles = m.NumGC

	st := h.d.Pool.Stat()
	out.DB.MaxConns, out.DB.TotalConns = st.MaxConns(), st.TotalConns()
	out.DB.AcquiredConns, out.DB.IdleConns = st.AcquiredConns(), st.IdleConns()
	out.DB.WaitCount = st.EmptyAcquireCount()
	out.DB.WaitMillis = float64(st.EmptyAcquireWaitTime().Microseconds()) / 1000
	t0 := time.Now()
	if err := h.d.Pool.Ping(r.Context()); err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	out.DB.PingMillis = float64(time.Since(t0).Microseconds()) / 1000

	b, err := h.d.Matching.Backlog(r.Context())
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	out.Matching = b
	out.Payments = h.d.Payments
	httpx.JSON(w, http.StatusOK, out)
}
