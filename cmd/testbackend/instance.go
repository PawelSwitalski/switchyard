package main

import (
	"encoding/json"
	"math/rand"
	"net"
	"net/http"
	"sync/atomic"
	"time"
)

// instance represents one configurable backend fixture bound to a single port.
type instance struct {
	port       int
	listener   net.Listener
	delay      time.Duration
	failRate   float64
	failStatus int
	healthy    atomic.Bool
	server     *http.Server
}

// echoResponse is what every non-admin request receives, so callers can verify which
// instance served a request and what it actually saw (FR-002, FR-003).
type echoResponse struct {
	Port    int                 `json:"port"`
	Path    string              `json:"path"`
	Headers map[string][]string `json:"headers"`
}

// handleEcho reports this instance's own port plus the request path and headers it
// received, so tests and load-balancer code under development can tell instances apart
// (FR-002, FR-003; contracts/http-api.md echo section).
func (inst *instance) handleEcho(w http.ResponseWriter, r *http.Request) {
	time.Sleep(inst.delay)

	status := http.StatusOK
	// math/rand's package-level functions (unlike a *rand.Rand you construct yourself)
	// are safe for concurrent use without extra locking, which matters here because
	// handleEcho runs concurrently across goroutines for every in-flight request.
	if inst.failRate > 0 && rand.Float64() < inst.failRate {
		status = inst.failStatus
	}

	body := echoResponse{
		Port:    inst.port,
		Path:    r.URL.Path,
		Headers: map[string][]string(r.Header),
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(body)
}

// handleHealthz reports this instance's actual current health state (FR-006, FR-008) —
// unlike handleEcho, it is never subject to the configured artificial delay or failure rate.
func (inst *instance) handleHealthz(w http.ResponseWriter, r *http.Request) {
	if inst.healthy.Load() {
		w.WriteHeader(http.StatusOK)
	} else {
		w.WriteHeader(http.StatusServiceUnavailable)
	}
}

// handleAdminUnhealthy and handleAdminHealthy flip inst.healthy, read by every concurrent
// /healthz request. atomic.Bool makes that read/write pair safe without a mutex, and Store
// is naturally idempotent — setting the same value twice has no observable difference
// (FR-007, FR-008a, FR-010; data-model.md state transitions).
func (inst *instance) handleAdminUnhealthy(w http.ResponseWriter, r *http.Request) {
	inst.healthy.Store(false)
	w.WriteHeader(http.StatusOK)
}

func (inst *instance) handleAdminHealthy(w http.ResponseWriter, r *http.Request) {
	inst.healthy.Store(true)
	w.WriteHeader(http.StatusOK)
}
