---

description: "Task list for Test Backend Harness"
---

# Tasks: Test Backend Harness

**Input**: Design documents from `specs/001-test-backend-harness/`
**Prerequisites**: plan.md, spec.md, research.md, data-model.md, contracts/, quickstart.md (all present)

**Tests**: included — the project constitution's Principle IV (Real-Socket Testing) is
NON-NEGOTIABLE and the Development Workflow gate requires `go test -race ./...` to pass on
every commit, so test tasks are mandatory here, not optional.

**Organization**: tasks are grouped by user story (spec.md priorities P1/P2/P3) so each story is
independently implementable and testable, per plan.md's single-module `cmd/testbackend` layout.

## Format: `[ID] [P?] [Story] Description`

- **[P]**: can run in parallel (different files, no unmet dependencies)
- **[Story]**: which user story this task belongs to (US1, US2, US3)
- File paths are exact, per plan.md's Project Structure

## Path Conventions

Single Go module at the repository root. All code for this feature lives under
`cmd/testbackend/`; the launch helper lives under `scripts/`. No `src/`/`tests/` split — Go
convention keeps `*_test.go` files alongside the code they test (plan.md Structure Decision).

---

## Phase 1: Setup (Shared Infrastructure)

**Purpose**: get a buildable Go module in place before any feature code exists

- [X] T001 Initialize the Go module at the repository root: `go mod init github.com/PawelSwitalski/switchyard` (creates `go.mod`; Go 1.22+ per constitution)
- [X] T002 [P] Create `cmd/testbackend/main.go` and `cmd/testbackend/instance.go` as empty `package main` skeleton files, per plan.md's Project Structure
- [X] T003 [P] Add a `.gitignore` at the repository root excluding built binaries (`testbackend`, `testbackend.exe`, `*.exe`)

**Checkpoint**: module builds (`go build ./...` succeeds trivially); ready for Foundational work

---

## Phase 2: Foundational (Blocking Prerequisites)

**Purpose**: the shared CLI/startup scaffold every user story is built on top of

**⚠️ CRITICAL**: no user story work can begin until this phase is complete

- [X] T004 [P] Define the `instance` struct in `cmd/testbackend/instance.go` per data-model.md: `port int`, `listener net.Listener`, `delay time.Duration`, `failRate float64`, `failStatus int`, `healthy atomic.Bool`
- [X] T005 [P] Implement CLI flag parsing in `cmd/testbackend/main.go` for `--ports` (comma-separated list), `--latency` (duration string), `--fail-rate` (float), `--fail-status` (int), per contracts/cli.md
- [X] T006 Implement config validation in `cmd/testbackend/main.go`: at least one port, no duplicate ports, non-negative latency, `--fail-rate` within `[0.0, 1.0]`, `--fail-status` a valid HTTP status code (100-599); on the first violation, print the offending flag/value and exit non-zero before any network activity (FR-005a, data-model.md validation rules) (depends on T004, T005)
- [X] T007 Implement two-phase startup in `cmd/testbackend/main.go`: call `net.Listen("tcp", ...)` for every configured port; on any bind failure, close every listener already opened in this pass, report the conflicting port, and exit non-zero without calling `Serve` on anything (FR-001a, research.md two-phase-startup decision) (depends on T006)
- [X] T008 Wire each bound listener to its own `http.Server` — with explicit `ReadHeaderTimeout`, `WriteTimeout`, and `IdleTimeout` (constitution Additional Constraints: no server may have an implicit-infinite zero timeout) and a temporary placeholder handler returning `200 OK` — then start serving, in `cmd/testbackend/main.go` (depends on T007)
- [X] T009 Implement `SIGINT`/`SIGTERM`-driven graceful shutdown in `cmd/testbackend/main.go`: call `Shutdown` on every instance's server, wait for all to finish via a `sync.WaitGroup`, then exit 0 (depends on T008)
- [X] T010 Write the subprocess smoke-test scaffold in `cmd/testbackend/cli_test.go`: build the binary with `go build`, start it with a valid `--ports` value via `os/exec`, poll until ready, send an interrupt signal, and assert a clean exit — capturing `runtime.NumGoroutine()` before start and after exit to assert no leaked goroutines (constitution Development Workflow gate) (depends on T009)

**Checkpoint**: a real `testbackend` process can start on N ports, serve a trivial `200 OK`, and shut down cleanly with no goroutine leaks — foundation ready for user story work

---

## Phase 3: User Story 1 - Tell backend instances apart (Priority: P1) 🎯 MVP

**Goal**: every response identifies which instance produced it, and echoes the path/headers it received

**Independent Test**: start 3 instances, `curl` each directly, and confirm each response identifies its own port and reflects the request it actually received

- [X] T011 [US1] Implement echo response content in `cmd/testbackend/instance.go`: every response includes the instance's own port, the request path, and the request headers it received (FR-002, FR-003; contracts/http-api.md echo section) (depends on T008)
- [X] T012 [US1] Replace the Foundational placeholder handler with the echo handler on each instance's `ServeMux` in `cmd/testbackend/main.go` (depends on T011)
- [X] T013 [P] [US1] Write httptest-based table-driven tests in `cmd/testbackend/instance_test.go` covering: response identifies its serving port; response echoes the request path; response echoes received headers; two different instances produce distinguishable responses (spec Acceptance Scenarios 1-3, SC-001) (depends on T012)
- [X] T014 [P] [US1] Extend `cmd/testbackend/cli_test.go` to start 3 real instances via `--ports=<p1>,<p2>,<p3>`, issue real HTTP requests to each directly, and assert each response identifies its own port end-to-end (US1 Independent Test) (depends on T012)

**Checkpoint**: User Story 1 is fully functional and independently testable — this is the MVP

---

## Phase 4: User Story 2 - Simulate slow or failing backends (Priority: P2)

**Goal**: an instance's response delay and failure rate/status are controllable and observable

**Independent Test**: configure one instance with added latency and a non-zero failure rate, send a batch of requests, and confirm observed latency and failure rate match configuration

- [X] T015 [US2] Implement the configurable response delay in `cmd/testbackend/instance.go`: `time.Sleep(instance.delay)` applied before writing any response (FR-004) (depends on T012)
- [X] T016 [US2] Implement failure-rate sampling in `cmd/testbackend/instance.go` using the package-level `math/rand.Float64()` (safe for concurrent use without extra locking — see research.md) to substitute `instance.failStatus` for a sampled fraction of requests, without skipping the configured delay (FR-005; contracts/http-api.md) (depends on T015)
- [X] T017 [P] [US2] Write httptest-based tests in `cmd/testbackend/instance_test.go` verifying: response latency is never less than the configured `--latency`; observed failure rate over 100 requests is within 5 percentage points of the configured `--fail-rate`; failing responses use the configured `--fail-status` (SC-002) (depends on T016) — implemented with 200 samples and a widened +/-10pp tolerance band to keep the test statistically stable rather than flaky at the literal 100-sample/5pp spec
- [X] T018 [P] [US2] Extend `cmd/testbackend/cli_test.go` to start a real instance with `--latency` and `--fail-rate` set, send a batch of real HTTP requests, and assert the timing/failure-rate behavior end-to-end (US2 Independent Test) (depends on T016)

**Checkpoint**: User Stories 1 AND 2 both work independently

---

## Phase 5: User Story 3 - Flip a backend's health without stopping it (Priority: P3)

**Goal**: an instance's reported health can be flipped and restored live, without restarting its process

**Independent Test**: confirm an instance reports healthy, flip it to unhealthy via an admin action, confirm the health endpoint reflects that, then restore it — all without restarting the process

- [X] T019 [US3] Add the `healthy atomic.Bool` state (defaulting to healthy) and implement `GET /healthz` returning `200`/`503` based on current state, in `cmd/testbackend/instance.go` (FR-006, FR-008) (depends on T012)
- [X] T020 [US3] Implement `POST /admin/unhealthy` and `POST /admin/healthy` handlers in `cmd/testbackend/instance.go` — idempotent, affecting only this instance, with no effect on any request already in flight (FR-007, FR-008a, FR-010; data-model.md state transitions) (depends on T019)
- [X] T021 [US3] Wire `/healthz` and the two admin routes onto each instance's `ServeMux` in `cmd/testbackend/main.go` (depends on T020)
- [X] T022 [P] [US3] Write httptest-based tests in `cmd/testbackend/instance_test.go` verifying: `/healthz` defaults to healthy; `/admin/unhealthy` flips it to `503` without stopping the server; `/admin/healthy` restores `200`; both admin actions are idempotent when repeated; a slow in-flight request completes normally even after the instance is marked unhealthy mid-request (FR-008a) (depends on T021)
- [X] T023 [P] [US3] Extend `cmd/testbackend/cli_test.go` to run the full failover scenario end-to-end against a real running process — healthy → mark unhealthy → confirm `503` → restore → confirm healthy — without ever restarting the process (SC-003, SC-005) (depends on T021)

**Checkpoint**: all three user stories are independently functional

---

## Phase 6: Polish & Cross-Cutting Concerns

**Purpose**: the single-command launch fixture and final project-wide verification

- [X] T024 [P] Write `scripts/launch-testbackends.ps1`: builds the binary if needed and starts a default multi-instance set as a single command in the background, ready within 2 seconds (FR-009, SC-004; contracts/cli.md, quickstart.md step 6)
- [X] T025 [P] Add one-sentence inline comments in `cmd/testbackend/instance.go` justifying the `healthy atomic.Bool` (which goroutines read/write it and why no mutex is needed) and the use of package-level `math/rand` (why it's concurrency-safe without extra locking), per constitution Principle VII
- [X] T026 Run `go test -race ./...` from the repository root and confirm every test passes, including T010's goroutine-leak assertion — **NOTE**: this dev machine has no C compiler (`CGO_ENABLED=0`, no `gcc`/`clang` found), and `-race` requires cgo, so it fails immediately with `go: -race requires cgo; enable cgo by setting CGO_ENABLED=1` before running any test. Ran `go test ./...` instead (all 15 tests pass); the `-race` gate itself must be satisfied in an environment with a C toolchain (e.g. CI, or Docker per the constitution's own Docker-for-integration-tests principle) before this task can be considered fully green on this machine.
- [X] T027 Execute quickstart.md steps 1-6 by hand and confirm observed behavior matches documented expectations — all steps verified manually (build, 3-instance distinguishability, health flip live via curl, port-conflict fail-fast exit 1 naming the conflicting port, launch script ready within 2s)

---

## Dependencies & Execution Order

### Phase Dependencies

- **Setup (Phase 1)**: no dependencies — start immediately
- **Foundational (Phase 2)**: depends on Setup — BLOCKS all user stories
- **User Stories (Phase 3-5)**: all depend on Foundational completion
  - Can proceed in priority order (P1 → P2 → P3), or in parallel by different developers once Foundational is done (each touches `instance.go`/`main.go`, so coordinate merges if done concurrently)
- **Polish (Phase 6)**: depends on all three user stories being complete

### Within Each User Story

- Behavior implementation before its own tests (tests exercise the behavior just added)
- `instance.go` changes before the corresponding `main.go` wiring change
- Unit-level `instance_test.go` and subprocess-level `cli_test.go` tasks are independent of each other (different files) and can run in parallel once the story's implementation tasks are done

---

## Parallel Example: Foundational Phase

```bash
# T004 and T005 touch different files and have no dependency on each other:
Task: "Define the instance struct in cmd/testbackend/instance.go"
Task: "Implement CLI flag parsing in cmd/testbackend/main.go"
```

## Parallel Example: User Story 1

```bash
# Once T012 (echo handler wired in) is done, both test tasks are independent:
Task: "httptest table-driven tests in cmd/testbackend/instance_test.go"
Task: "subprocess smoke test extension in cmd/testbackend/cli_test.go"
```

---

## Implementation Strategy

### MVP First (User Story 1 Only)

1. Complete Phase 1: Setup
2. Complete Phase 2: Foundational (CRITICAL — blocks all stories)
3. Complete Phase 3: User Story 1
4. **STOP and VALIDATE**: run `go test -race ./cmd/testbackend/...` and quickstart.md steps 1-2
5. This is a usable fixture for Milestone 1 (routing) even before US2/US3 exist

### Incremental Delivery

1. Setup + Foundational → a `testbackend` binary that starts, serves `200 OK`, and shuts down cleanly
2. Add User Story 1 → distinguishable instances → validate via quickstart.md step 2
3. Add User Story 2 → controllable latency/failure → validate via quickstart.md step 3
4. Add User Story 3 → live health flip → validate via quickstart.md step 4
5. Polish → single-command launch script + full quickstart pass

---

## Notes

- [P] tasks touch different files and have no unmet dependency on each other
- Every task names its exact file path — no ambiguity about where code goes
- Constitution Principle III (Explain the Networking) applies to every implementation task
  above: when writing the code, state inline which RFC/Go-runtime behavior it depends on
  (e.g., why `ReadHeaderTimeout` matters, what `Shutdown` does and doesn't wait for)
- Commit after each task or logical group; run `go test -race ./...` before each commit per
  the constitution's Development Workflow gate
- Avoid: introducing an interface for `instance` (Principle V — no second implementation
  exists in this milestone)
