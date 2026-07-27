package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"os"
	"os/signal"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"time"
)

func main() {
	portsFlag := flag.String("ports", "", "comma-separated list of TCP ports to listen on (required)")
	latencyFlag := flag.Duration("latency", 0, "artificial delay applied before every response")
	failRateFlag := flag.Float64("fail-rate", 0.0, "fraction of requests (0.0-1.0) that receive --fail-status instead of 200")
	failStatusFlag := flag.Int("fail-status", http.StatusServiceUnavailable, "HTTP status code returned for sampled failures")
	flag.Parse()

	instances, err := buildInstances(*portsFlag, *latencyFlag, *failRateFlag, *failStatusFlag)
	if err != nil {
		fmt.Fprintln(os.Stderr, "testbackend:", err)
		os.Exit(1)
	}

	if err := listenAll(instances); err != nil {
		fmt.Fprintln(os.Stderr, "testbackend:", err)
		os.Exit(1)
	}

	serveAll(instances)

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()
	<-ctx.Done()

	shutdownAll(instances)
}

// buildInstances parses and validates configuration before any network activity,
// so a bad flag value never leaves a partially-started process behind (FR-005a).
func buildInstances(portsFlag string, latency time.Duration, failRate float64, failStatus int) ([]*instance, error) {
	if portsFlag == "" {
		return nil, errors.New("--ports is required (comma-separated list of TCP ports)")
	}

	rawPorts := strings.Split(portsFlag, ",")
	seen := make(map[int]bool, len(rawPorts))
	instances := make([]*instance, 0, len(rawPorts))

	for _, raw := range rawPorts {
		raw = strings.TrimSpace(raw)
		port, err := strconv.Atoi(raw)
		if err != nil || port < 1 || port > 65535 {
			return nil, fmt.Errorf("--ports: invalid port %q", raw)
		}
		if seen[port] {
			return nil, fmt.Errorf("--ports: duplicate port %d", port)
		}
		seen[port] = true
		instances = append(instances, &instance{port: port})
	}

	if latency < 0 {
		return nil, fmt.Errorf("--latency: must be non-negative, got %s", latency)
	}
	if failRate < 0.0 || failRate > 1.0 {
		return nil, fmt.Errorf("--fail-rate: must be within [0.0, 1.0], got %v", failRate)
	}
	if failStatus < 100 || failStatus > 599 {
		return nil, fmt.Errorf("--fail-status: must be a valid HTTP status code (100-599), got %d", failStatus)
	}

	for _, inst := range instances {
		inst.delay = latency
		inst.failRate = failRate
		inst.failStatus = failStatus
		inst.healthy.Store(true)
	}

	return instances, nil
}

// listenAll binds every port before any instance serves traffic. Binding all-or-nothing
// up front means a mid-startup conflict never leaves some instances reachable and others
// not (FR-001a) — a partially-up instance set is worse than none, since callers can't tell
// which ports actually work.
func listenAll(instances []*instance) error {
	for i, inst := range instances {
		ln, err := net.Listen("tcp", fmt.Sprintf(":%d", inst.port))
		if err != nil {
			for _, opened := range instances[:i] {
				opened.listener.Close()
			}
			return fmt.Errorf("port %d: %w", inst.port, err)
		}
		inst.listener = ln
	}
	return nil
}

// serveAll starts one http.Server per instance. Every server sets explicit timeouts —
// leaving them at zero means "no timeout", which lets a single slow or malicious client
// hold a connection open indefinitely and exhaust server resources.
func serveAll(instances []*instance) {
	for _, inst := range instances {
		mux := http.NewServeMux()
		mux.HandleFunc("/healthz", inst.handleHealthz)
		mux.HandleFunc("/admin/unhealthy", inst.handleAdminUnhealthy)
		mux.HandleFunc("/admin/healthy", inst.handleAdminHealthy)
		mux.HandleFunc("/", inst.handleEcho)

		inst.server = &http.Server{
			Handler:           mux,
			ReadHeaderTimeout: 5 * time.Second,
			WriteTimeout:      30 * time.Second,
			IdleTimeout:       60 * time.Second,
		}

		go inst.server.Serve(inst.listener)
		slog.Info("testbackend instance ready", "port", inst.port)
	}
}

// shutdownAll waits for every instance's Shutdown to finish before returning. Shutdown
// stops new connections and lets in-flight requests complete; it does not itself close
// idle keep-alive connections instantly, which is why each call runs with a bounded context.
func shutdownAll(instances []*instance) {
	var wg sync.WaitGroup
	for _, inst := range instances {
		wg.Add(1)
		go func(inst *instance) {
			defer wg.Done()
			ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
			defer cancel()
			inst.server.Shutdown(ctx)
		}(inst)
	}
	wg.Wait()
}
