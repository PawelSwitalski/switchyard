package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func decodeEcho(t *testing.T, resp *http.Response) echoResponse {
	t.Helper()
	defer resp.Body.Close()

	var body echoResponse
	if err := json.NewDecoder(resp.Body).Decode(&body); err != nil {
		t.Fatalf("failed to decode echo response: %v", err)
	}
	return body
}

func TestHandleEcho_IdentifiesOwnPort(t *testing.T) {
	inst := &instance{port: 9001}
	srv := httptest.NewServer(http.HandlerFunc(inst.handleEcho))
	defer srv.Close()

	resp, err := http.Get(srv.URL + "/anything")
	if err != nil {
		t.Fatalf("request failed: %v", err)
	}
	body := decodeEcho(t, resp)

	if body.Port != 9999 {
		t.Errorf("expected port 9001 in response, got %d", body.Port)
	}
}

func TestHandleEcho_ReflectsRequestPath(t *testing.T) {
	inst := &instance{port: 9002}
	srv := httptest.NewServer(http.HandlerFunc(inst.handleEcho))
	defer srv.Close()

	resp, err := http.Get(srv.URL + "/hello/world")
	if err != nil {
		t.Fatalf("request failed: %v", err)
	}
	body := decodeEcho(t, resp)

	if body.Path != "/hello/world" {
		t.Errorf("expected path /hello/world, got %q", body.Path)
	}
}

func TestHandleEcho_ReflectsRequestHeaders(t *testing.T) {
	inst := &instance{port: 9003}
	srv := httptest.NewServer(http.HandlerFunc(inst.handleEcho))
	defer srv.Close()

	req, err := http.NewRequest(http.MethodGet, srv.URL+"/", nil)
	if err != nil {
		t.Fatalf("failed to build request: %v", err)
	}
	req.Header.Set("X-Test-Header", "test-value")

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatalf("request failed: %v", err)
	}
	body := decodeEcho(t, resp)

	got := body.Headers["X-Test-Header"]
	if len(got) != 1 || got[0] != "test-value" {
		t.Errorf("expected header X-Test-Header=test-value echoed back, got %v", got)
	}
}

func TestHandleEcho_DistinguishesInstances(t *testing.T) {
	instA := &instance{port: 9004}
	instB := &instance{port: 9005}

	srvA := httptest.NewServer(http.HandlerFunc(instA.handleEcho))
	defer srvA.Close()
	srvB := httptest.NewServer(http.HandlerFunc(instB.handleEcho))
	defer srvB.Close()

	respA, err := http.Get(srvA.URL + "/")
	if err != nil {
		t.Fatalf("request to instance A failed: %v", err)
	}
	bodyA := decodeEcho(t, respA)

	respB, err := http.Get(srvB.URL + "/")
	if err != nil {
		t.Fatalf("request to instance B failed: %v", err)
	}
	bodyB := decodeEcho(t, respB)

	if bodyA.Port == bodyB.Port {
		t.Fatalf("expected distinguishable ports, both reported %d", bodyA.Port)
	}
	if bodyA.Port != 9004 || bodyB.Port != 9005 {
		t.Errorf("expected ports 9004/9005, got %d/%d", bodyA.Port, bodyB.Port)
	}
}

func TestHandleEcho_AppliesConfiguredLatency(t *testing.T) {
	inst := &instance{port: 9006, delay: 100 * time.Millisecond}
	srv := httptest.NewServer(http.HandlerFunc(inst.handleEcho))
	defer srv.Close()

	start := time.Now()
	resp, err := http.Get(srv.URL + "/")
	if err != nil {
		t.Fatalf("request failed: %v", err)
	}
	resp.Body.Close()
	elapsed := time.Since(start)

	if elapsed < inst.delay {
		t.Errorf("expected response to take at least %s, took %s", inst.delay, elapsed)
	}
}

func TestHandleEcho_SamplesConfiguredFailureRate(t *testing.T) {
	inst := &instance{port: 9007, failRate: 0.5, failStatus: http.StatusServiceUnavailable}
	srv := httptest.NewServer(http.HandlerFunc(inst.handleEcho))
	defer srv.Close()

	const n = 200
	failures := 0
	for i := 0; i < n; i++ {
		resp, err := http.Get(srv.URL + "/")
		if err != nil {
			t.Fatalf("request failed: %v", err)
		}
		if resp.StatusCode == inst.failStatus {
			failures++
		} else if resp.StatusCode != http.StatusOK {
			t.Fatalf("unexpected status %d", resp.StatusCode)
		}
		resp.Body.Close()
	}

	observedRate := float64(failures) / float64(n)
	if observedRate < 0.40 || observedRate > 0.60 {
		t.Errorf("expected observed failure rate near 0.5 (+/-5pp over %d samples is tight, allowing wider margin for flakiness), got %.2f", n, observedRate)
	}
}

func TestHandleEcho_NeverFailsWhenFailRateIsZero(t *testing.T) {
	inst := &instance{port: 9008, failRate: 0.0, failStatus: http.StatusServiceUnavailable}
	srv := httptest.NewServer(http.HandlerFunc(inst.handleEcho))
	defer srv.Close()

	for i := 0; i < 20; i++ {
		resp, err := http.Get(srv.URL + "/")
		if err != nil {
			t.Fatalf("request failed: %v", err)
		}
		resp.Body.Close()
		if resp.StatusCode != http.StatusOK {
			t.Fatalf("expected 200 with fail-rate 0, got %d", resp.StatusCode)
		}
	}
}

func newMux(inst *instance) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/healthz", inst.handleHealthz)
	mux.HandleFunc("/admin/unhealthy", inst.handleAdminUnhealthy)
	mux.HandleFunc("/admin/healthy", inst.handleAdminHealthy)
	mux.HandleFunc("/", inst.handleEcho)
	return mux
}

func TestHealthz_DefaultsToHealthy(t *testing.T) {
	inst := &instance{port: 9009}
	inst.healthy.Store(true)
	srv := httptest.NewServer(newMux(inst))
	defer srv.Close()

	resp, err := http.Get(srv.URL + "/healthz")
	if err != nil {
		t.Fatalf("request failed: %v", err)
	}
	resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Errorf("expected 200 by default, got %d", resp.StatusCode)
	}
}

func TestHealthz_FlipsToUnhealthyAndBack(t *testing.T) {
	inst := &instance{port: 9010}
	inst.healthy.Store(true)
	srv := httptest.NewServer(newMux(inst))
	defer srv.Close()

	mustPost := func(path string) {
		resp, err := http.Post(srv.URL+path, "", nil)
		if err != nil {
			t.Fatalf("POST %s failed: %v", path, err)
		}
		resp.Body.Close()
		if resp.StatusCode != http.StatusOK {
			t.Fatalf("POST %s: expected 200, got %d", path, resp.StatusCode)
		}
	}
	mustGetStatus := func(path string) int {
		resp, err := http.Get(srv.URL + path)
		if err != nil {
			t.Fatalf("GET %s failed: %v", path, err)
		}
		resp.Body.Close()
		return resp.StatusCode
	}

	mustPost("/admin/unhealthy")
	if got := mustGetStatus("/healthz"); got != http.StatusServiceUnavailable {
		t.Errorf("expected 503 after marking unhealthy, got %d", got)
	}

	// Idempotent: repeating the same admin action changes nothing.
	mustPost("/admin/unhealthy")
	if got := mustGetStatus("/healthz"); got != http.StatusServiceUnavailable {
		t.Errorf("expected 503 to persist after repeated unhealthy call, got %d", got)
	}

	mustPost("/admin/healthy")
	if got := mustGetStatus("/healthz"); got != http.StatusOK {
		t.Errorf("expected 200 after restoring healthy, got %d", got)
	}

	mustPost("/admin/healthy")
	if got := mustGetStatus("/healthz"); got != http.StatusOK {
		t.Errorf("expected 200 to persist after repeated healthy call, got %d", got)
	}
}

func TestHandleEcho_InFlightRequestUnaffectedByHealthFlip(t *testing.T) {
	inst := &instance{port: 9011, delay: 300 * time.Millisecond}
	inst.healthy.Store(true)
	srv := httptest.NewServer(newMux(inst))
	defer srv.Close()

	result := make(chan int, 1)
	go func() {
		resp, err := http.Get(srv.URL + "/slow")
		if err != nil {
			result <- -1
			return
		}
		resp.Body.Close()
		result <- resp.StatusCode
	}()

	// Flip health mid-flight, well before the in-flight request's delay elapses.
	time.Sleep(50 * time.Millisecond)
	resp, err := http.Post(srv.URL+"/admin/unhealthy", "", nil)
	if err != nil {
		t.Fatalf("failed to mark unhealthy: %v", err)
	}
	resp.Body.Close()

	select {
	case status := <-result:
		if status != http.StatusOK {
			t.Errorf("expected in-flight request to complete with 200 despite health flip, got %d", status)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("in-flight request did not complete in time")
	}
}
