package main

import (
	"encoding/json"
	"fmt"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"testing"
	"time"
)

// buildTestBinary compiles the testbackend binary once per test run into a temp dir.
func buildTestBinary(t *testing.T) string {
	t.Helper()

	dir := t.TempDir()
	binPath := filepath.Join(dir, "testbackend")
	if runtime.GOOS == "windows" {
		binPath += ".exe"
	}

	cmd := exec.Command("go", "build", "-o", binPath, ".")
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("go build failed: %v\n%s", err, out)
	}
	return binPath
}

// freePort asks the OS for an available TCP port by binding to :0 and releasing it.
func freePort(t *testing.T) int {
	t.Helper()

	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("failed to allocate a free port: %v", err)
	}
	defer ln.Close()
	return ln.Addr().(*net.TCPAddr).Port
}

// waitForReady polls the given port until it accepts TCP connections or the timeout elapses.
func waitForReady(t *testing.T, port int, timeout time.Duration) {
	t.Helper()

	deadline := time.Now().Add(timeout)
	addr := fmt.Sprintf("127.0.0.1:%d", port)
	for time.Now().Before(deadline) {
		conn, err := net.DialTimeout("tcp", addr, 100*time.Millisecond)
		if err == nil {
			conn.Close()
			return
		}
		time.Sleep(50 * time.Millisecond)
	}
	t.Fatalf("port %d not ready after %s", port, timeout)
}

// startProcess launches the built binary with the given args and returns the running command.
func startProcess(t *testing.T, binPath string, args ...string) *exec.Cmd {
	t.Helper()

	cmd := exec.Command(binPath, args...)
	cmd.Stdout = os.Stderr
	cmd.Stderr = os.Stderr
	prepareForSignal(cmd)
	if err := cmd.Start(); err != nil {
		t.Fatalf("failed to start testbackend: %v", err)
	}
	return cmd
}

// stopProcess sends a shutdown signal and waits for the process to exit cleanly,
// failing the test if it doesn't exit within the timeout.
func stopProcess(t *testing.T, cmd *exec.Cmd) {
	t.Helper()

	if err := sendShutdownSignal(cmd); err != nil {
		t.Fatalf("failed to send shutdown signal: %v", err)
	}

	done := make(chan error, 1)
	go func() { done <- cmd.Wait() }()

	select {
	case err := <-done:
		if err != nil {
			t.Fatalf("process did not exit cleanly: %v", err)
		}
	case <-time.After(5 * time.Second):
		cmd.Process.Kill()
		t.Fatal("process did not exit within timeout after shutdown signal")
	}
}

func TestSmoke_StartServeShutdownCleanly(t *testing.T) {
	binPath := buildTestBinary(t)
	port := freePort(t)

	before := runtime.NumGoroutine()

	cmd := startProcess(t, binPath, fmt.Sprintf("--ports=%d", port))
	waitForReady(t, port, 2*time.Second)

	resp, err := http.Get(fmt.Sprintf("http://127.0.0.1:%d/", port))
	if err != nil {
		t.Fatalf("request to running instance failed: %v", err)
	}
	resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("expected 200 OK from echo handler, got %d", resp.StatusCode)
	}

	stopProcess(t, cmd)

	// Goroutines from the exited subprocess and its I/O plumbing may still be
	// winding down; give the runtime a brief moment before comparing counts.
	time.Sleep(100 * time.Millisecond)
	after := runtime.NumGoroutine()
	if after > before {
		t.Errorf("possible goroutine leak: had %d goroutines before, %d after", before, after)
	}
}

func TestSmoke_ThreeInstancesAreDistinguishable(t *testing.T) {
	binPath := buildTestBinary(t)
	ports := []int{freePort(t), freePort(t), freePort(t)}

	portArgs := make([]string, len(ports))
	for i, p := range ports {
		portArgs[i] = strconv.Itoa(p)
	}
	cmd := startProcess(t, binPath, "--ports="+strings.Join(portArgs, ","))
	defer stopProcess(t, cmd)

	for _, p := range ports {
		waitForReady(t, p, 2*time.Second)
	}

	for _, p := range ports {
		resp, err := http.Get(fmt.Sprintf("http://127.0.0.1:%d/hello", p))
		if err != nil {
			t.Fatalf("request to port %d failed: %v", p, err)
		}
		var body echoResponse
		err = json.NewDecoder(resp.Body).Decode(&body)
		resp.Body.Close()
		if err != nil {
			t.Fatalf("failed to decode response from port %d: %v", p, err)
		}
		if body.Port != p {
			t.Errorf("expected instance on port %d to report its own port, got %d", p, body.Port)
		}
		if body.Path != "/hello" {
			t.Errorf("expected path /hello echoed back, got %q", body.Path)
		}
	}
}

func TestSmoke_LatencyAndFailureRateEndToEnd(t *testing.T) {
	binPath := buildTestBinary(t)
	port := freePort(t)

	cmd := startProcess(t, binPath, fmt.Sprintf("--ports=%d", port), "--latency=100ms", "--fail-rate=0.5", "--fail-status=503")
	defer stopProcess(t, cmd)
	waitForReady(t, port, 2*time.Second)

	const n = 40
	failures := 0
	for i := 0; i < n; i++ {
		start := time.Now()
		resp, err := http.Get(fmt.Sprintf("http://127.0.0.1:%d/", port))
		if err != nil {
			t.Fatalf("request failed: %v", err)
		}
		elapsed := time.Since(start)
		resp.Body.Close()

		if elapsed < 100*time.Millisecond {
			t.Errorf("expected at least 100ms latency, request took %s", elapsed)
		}
		switch resp.StatusCode {
		case 503:
			failures++
		case 200:
		default:
			t.Fatalf("unexpected status %d", resp.StatusCode)
		}
	}

	observedRate := float64(failures) / float64(n)
	if observedRate < 0.25 || observedRate > 0.75 {
		t.Errorf("expected observed failure rate roughly near 0.5 over %d samples, got %.2f", n, observedRate)
	}
}

func TestSmoke_HealthFlipFailoverEndToEnd(t *testing.T) {
	binPath := buildTestBinary(t)
	port := freePort(t)

	cmd := startProcess(t, binPath, fmt.Sprintf("--ports=%d", port))
	defer stopProcess(t, cmd)
	waitForReady(t, port, 2*time.Second)

	healthzURL := fmt.Sprintf("http://127.0.0.1:%d/healthz", port)
	getStatus := func() int {
		resp, err := http.Get(healthzURL)
		if err != nil {
			t.Fatalf("GET /healthz failed: %v", err)
		}
		resp.Body.Close()
		return resp.StatusCode
	}
	post := func(path string) {
		resp, err := http.Post(fmt.Sprintf("http://127.0.0.1:%d%s", port, path), "", nil)
		if err != nil {
			t.Fatalf("POST %s failed: %v", path, err)
		}
		resp.Body.Close()
	}

	if got := getStatus(); got != http.StatusOK {
		t.Fatalf("expected healthy at startup, got %d", got)
	}

	post("/admin/unhealthy")
	if got := getStatus(); got != http.StatusServiceUnavailable {
		t.Fatalf("expected 503 after marking unhealthy, got %d", got)
	}

	// The process must still be alive and serving — this is a live flip, not a restart.
	if cmd.ProcessState != nil {
		t.Fatal("process exited unexpectedly during health flip")
	}

	post("/admin/healthy")
	if got := getStatus(); got != http.StatusOK {
		t.Fatalf("expected 200 after restoring healthy, got %d", got)
	}
}
