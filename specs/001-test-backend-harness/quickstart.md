# Quickstart: Test Backend Harness

Validates the feature end-to-end against spec.md's acceptance scenarios and success criteria.
No Docker required (see spec.md Clarifications). Endpoint/flag details: see
[contracts/cli.md](./contracts/cli.md) and [contracts/http-api.md](./contracts/http-api.md).

## Prerequisites

- Go 1.22+ installed
- Run all commands from the repository root

## 1. Build

```powershell
go build -o testbackend.exe ./cmd/testbackend
```

## 2. Start three distinguishable instances (User Story 1 / SC-001)

```powershell
./testbackend.exe --ports=9001,9002,9003
```

In another shell:

```powershell
curl.exe http://127.0.0.1:9001/hello
curl.exe http://127.0.0.1:9002/hello
curl.exe http://127.0.0.1:9003/hello
```

**Expected**: each response identifies its own port (9001/9002/9003) and echoes back `/hello`
and the request headers.

## 3. Simulate latency and failures (User Story 2 / SC-002)

Stop the previous process, then:

```powershell
./testbackend.exe --ports=9004 --latency=200ms --fail-rate=0.5 --fail-status=503
```

```powershell
1..20 | ForEach-Object { curl.exe -s -o NUL -w "%{http_code}`n" http://127.0.0.1:9004/ }
```

**Expected**: every response takes at least 200ms; roughly half report `503`, the rest `200`.

## 4. Flip health without restarting (User Story 3 / SC-003, SC-005)

```powershell
./testbackend.exe --ports=9005
```

```powershell
curl.exe http://127.0.0.1:9005/healthz          # expect 200
curl.exe -X POST http://127.0.0.1:9005/admin/unhealthy
curl.exe http://127.0.0.1:9005/healthz          # expect 503, process still running
curl.exe -X POST http://127.0.0.1:9005/admin/healthy
curl.exe http://127.0.0.1:9005/healthz          # expect 200 again
```

**Expected**: the process is never restarted; only the `/healthz` status changes.

## 5. Port-conflict fail-fast (FR-001a)

With step 4's instance still running on 9005:

```powershell
./testbackend.exe --ports=9006,9005
```

**Expected**: exits non-zero immediately, error names port 9005, and port 9006 is never bound
(`curl.exe http://127.0.0.1:9006/` fails to connect).

## 6. Launch the default fixture set with one command (FR-009 / SC-004)

```powershell
./scripts/launch-testbackends.ps1
```

**Expected**: the default instance set is ready to serve within 2 seconds, launched as a single
command, as plain OS processes (no Docker).

## Automated verification

```powershell
go test -race ./...
```

**Expected**: all `instance_test.go` (httptest-based) and `cli_test.go` (subprocess smoke test)
cases pass under the race detector.
