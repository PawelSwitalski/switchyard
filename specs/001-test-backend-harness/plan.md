# Implementation Plan: Test Backend Harness

**Branch**: `001-test-backend-harness` | **Date**: 2026-07-27 | **Spec**: [spec.md](./spec.md)

**Input**: Feature specification from `specs/001-test-backend-harness/spec.md`

## Summary

Build `cmd/testbackend`, a stdlib-only Go CLI that starts a configurable number of independent
HTTP backend instances on their own ports. Each instance echoes its port, request path, and
received headers; supports a configurable artificial delay and failure rate; and exposes a
`/healthz` endpoint whose reported status can be flipped at runtime via admin endpoints on the
same instance, without restarting the process. A PowerShell launch script starts a default
instance set as a single command. This is the fixture every later switchyard milestone is
tested against, so it ships before any proxy code exists.

## Technical Context

**Language/Version**: Go 1.22+ (per constitution; no language features beyond this are needed
for this feature specifically, but the toolchain baseline is fixed project-wide).

**Primary Dependencies**: none — Go standard library only (`net/http`, `net`, `flag`,
`sync/atomic`, `log/slog`, `math/rand`, `time`, `os/signal`).

**Storage**: N/A — no persisted state; all instance configuration and health state lives in
process memory for the lifetime of the instance.

**Testing**: Go's `testing` package, table-driven where applicable, with `net/http/httptest`
and real `net.Listener`s (per constitution Principle IV) for handler-level tests, plus one
subprocess-level smoke test that builds and runs the actual compiled binary to validate the CLI
surface end-to-end. `go test -race ./...` is the correctness gate.

**Target Platform**: Cross-platform (Linux/macOS/Windows) — relies only on `net/http` and
`os/signal`, which are portable; development happens on Windows, CI is expected to run Linux.

**Project Type**: CLI tool (single Go module, single binary under `cmd/`).

**Performance Goals**: instance set must be fully ready to serve within 2 seconds of launch
(spec SC-004); no throughput target — this tool exists to be a controllable fixture, not to be
fast.

**Constraints**: stdlib-only; no dependency on the future switchyard proxy or config packages;
must fail fast (no partial startup) on port conflicts or invalid configuration, per the
Clarifications recorded in spec.md.

**Scale/Scope**: a handful to low tens of instances per invocation on one machine (typical
milestone tests use 2-3, per PLAN.md); no enforced upper bound beyond available ports.

## Constitution Check

*GATE: Must pass before Phase 0 research. Re-check after Phase 1 design.*

| Principle | Status | Notes |
|---|---|---|
| I. Standard-Library-Only | PASS | Only `net/http`, `net`, `flag`, `sync/atomic`, `math/rand`, `time`, `log/slog`, `os/signal` are needed. No `go.mod` dependency required. |
| II. Sequential Milestone Discipline | PASS | This *is* Milestone 0; nothing from later milestones (routing, balancing, health probing, reload) is being pulled in. |
| III. Explain the Networking | CARRIED TO TASKS | Each task in tasks.md must state which behavior (e.g. `http.Server` timeout semantics, `Shutdown` vs `Close`, safe concurrent map/flag access) it depends on — enforced at implementation/review time, not a planning-time gate. |
| IV. Real-Socket Testing (NON-NEGOTIABLE) | PASS | Handler tests use `httptest`/real listeners. This feature's own launch mechanism (FR-009) is plain OS processes, not Docker — per the spec's Clarifications, that's intentional: this milestone has no proxy yet, so there is no *switchyard* multi-process integration test here (the constitution's Docker requirement targets tests exercising switchyard's own multi-process behavior, e.g. proxy + backends, introduced starting Milestone 1). The subprocess smoke test spawns one OS process directly (`os/exec`), which is single-process-under-test and does not require Docker either. |
| V. No Premature Abstraction | PASS | One concrete `instance` type; no `Backend`/`Picker`-style interface introduced here — those arrive in Milestone 3 when a second implementation is committed to. |
| VI. Structural Stability | PASS | Nothing pre-existing to restructure; this is the first code in the repo. |
| VII. Justified Concurrency | CARRIED TO TASKS | Health-state flag (written by the admin handler, read by every `/healthz` and echo request) needs an `atomic.Bool`; failure-rate sampling uses the global `math/rand` functions specifically because they are safe for concurrent use without extra locking. Both must be stated inline in code per Principle III/VII when implemented. |

**Note on Additional Constraints ("Config format: JSON only")**: this constraint targets
switchyard's own runtime configuration (the reverse proxy's config file, per PLAN.md §3).
`cmd/testbackend` is a separate developer/test-only CLI tool, not switchyard itself, and PLAN.md
explicitly specifies it takes CLI flags (`--ports`, `--latency`, `--fail-rate`, `--fail-status`).
Treating this as a scope clarification rather than a violation — flagged here for visibility
rather than silently assumed.

No violations requiring justification. Complexity Tracking table below is intentionally empty.

**Post-Phase-1 re-check**: data-model.md, contracts/, and quickstart.md introduce no new
dependency, no new interface/abstraction, and no restructuring of existing code (there is none
yet). All gates above still hold unchanged after design.

## Project Structure

### Documentation (this feature)

```text
specs/001-test-backend-harness/
├── plan.md              # This file (/speckit-plan command output)
├── research.md          # Phase 0 output (/speckit-plan command)
├── data-model.md        # Phase 1 output (/speckit-plan command)
├── quickstart.md        # Phase 1 output (/speckit-plan command)
├── contracts/           # Phase 1 output (/speckit-plan command)
└── tasks.md             # Phase 2 output (/speckit-tasks command - NOT created by /speckit-plan)
```

### Source Code (repository root)

```text
switchyard/
├── cmd/
│   └── testbackend/
│       ├── main.go            # flag parsing, config validation, two-phase startup (open all
│       │                      # listeners, validate, then serve), signal-driven shutdown
│       ├── instance.go        # instance type: listener, delay/failure config, atomic health
│       │                      # flag, HTTP handlers (echo, /healthz, /admin/unhealthy,
│       │                      # /admin/healthy)
│       ├── instance_test.go   # httptest-based handler tests (real sockets, table-driven)
│       └── cli_test.go        # subprocess smoke test: builds the binary, runs it as a real
│                              # OS process, exercises it over real HTTP, then shuts it down
├── scripts/
│   └── launch-testbackends.ps1   # starts a default multi-instance set as one command
├── specs/
│   └── 001-test-backend-harness/ # this feature's spec/plan/tasks
├── go.mod
└── PLAN.md
```

**Structure Decision**: single Go module, single CLI binary under `cmd/testbackend`, matching
the package layout already defined in PLAN.md §3. Tests live alongside the code they test as
`*_test.go` files (idiomatic Go), rather than in a separate `tests/` tree — that convention
belongs to other language ecosystems and isn't how this project's later milestones are laid out
either (PLAN.md's own package layout has no top-level `tests/` directory). `go.mod` is
initialized as part of this feature since no Go code exists in the repository yet.

## Complexity Tracking

> No entries — Constitution Check reported no violations requiring justification.

| Violation | Why Needed | Simpler Alternative Rejected Because |
|-----------|------------|-------------------------------------|
| — | — | — |
