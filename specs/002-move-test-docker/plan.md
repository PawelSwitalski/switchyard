# Implementation Plan: Dockerized Test Execution and CI Automation

**Branch**: `002-move-test-docker` | **Date**: 2026-07-27 | **Spec**: [spec.md](./spec.md)

**Input**: Feature specification from `specs/002-move-test-docker/spec.md`

## Summary

Give the project a Docker-based way to run its full test gate (`go build`, `go vet`,
`go test -race ./...`) that doesn't depend on the host machine having a C toolchain — the
exact gap that blocked Milestone 0's own `-race` run — and wire a GitHub Actions workflow
that runs that same Dockerized gate automatically on every push and pull request. Per
clarification, this ships a single `Dockerfile.test` only (no compose file, until a second
service actually needs orchestrating) and a CI workflow built from official actions and
plain shell steps only (no third-party marketplace actions).

## Technical Context

**Language/Version**: Go 1.22+ (matches `go.mod`; the toolchain is provided by the Docker
image, not assumed to be present on the host — that's the entire point of this feature).

**Primary Dependencies**: none added to `go.mod` — this is a tooling/infra feature. New
external dependencies are the official `golang` Docker Hub image and GitHub Actions'
official `actions/checkout` action; no marketplace GitHub Actions are used (FR-010).

**Storage**: N/A.

**Testing**: the existing `cmd/testbackend` test suite (`instance_test.go`, `cli_test.go`)
is unchanged in content. This feature only changes *how* it is executed: via
`docker run` against the project's Docker Test Environment instead of directly on the
host, both locally and in CI.

**Target Platform**: Linux container (Docker), run on the developer's machine (any host OS
that can run Docker Desktop/Engine) and on GitHub Actions' `ubuntu-latest` runner, which
has Docker Engine preinstalled — consistent with Milestone 0's plan.md note that "CI is
expected to run Linux."

**Project Type**: Infrastructure/tooling addition to the existing single-module Go CLI
project — no new Go package; adds root-level `Dockerfile.test`, `scripts/docker-test.ps1`,
and `.github/workflows/ci.yml`.

**Performance Goals**: SC-001 — the full Dockerized gate (image build + build + vet +
test -race) completes within 5 minutes on a clean cache.

**Constraints**: Dockerfile only, no compose file yet (FR-009, per Clarifications); no
third-party GitHub Actions, official actions or plain shell steps only (FR-010, per
Clarifications); native `go test ./...` MUST remain supported as a fast local path
(FR-003) — this feature adds a gate, it does not remove the existing one.

**Scale/Scope**: one Docker image definition, one CI workflow, one CI job — no build
matrix, no multi-service orchestration, no caching layer (all explicitly out of scope per
spec.md Assumptions).

## Constitution Check

*GATE: Must pass before Phase 0 research. Re-check after Phase 1 design.*

| Principle | Status | Notes |
|---|---|---|
| I. Standard-Library-Only | PASS | No Go dependency is added to `go.mod`. FR-010 extends this project's minimal-dependency posture to CI tooling itself: only the official `actions/checkout` action or plain shell steps, no marketplace actions. |
| II. Sequential Milestone Discipline | PASS | This feature builds tooling for Milestone 0's own existing quality gate (`go test -race ./...`); it does not implement any Milestone 1+ proxy behavior. |
| III. Explain the Networking | N/A | No networking code is introduced or changed by this feature; it is CI/container plumbing around an unchanged test suite. |
| IV. Real-Socket Testing (NON-NEGOTIABLE) | PASS | The tests themselves are untouched (still real listeners/httptest/subprocess, per Milestone 0). This feature is the direct, concrete implementation of the constitution's own Docker requirement for reproducible test execution — it establishes the Dockerfile the constitution's Development Workflow gate already presumed would exist. |
| V. No Premature Abstraction | PASS | Reinforced by Clarifications: a compose file is explicitly deferred until a second service needs orchestrating; introducing one now for a single-container test runner would be exactly the premature abstraction this principle forbids. |
| VI. Structural Stability | PASS | No existing package is moved or renamed; only new root-level files are added (`Dockerfile.test`, `scripts/docker-test.ps1`, `.github/workflows/ci.yml`). |
| VII. Justified Concurrency | N/A | No new goroutines, locks, or atomics are introduced. |

**Note on Additional Constraints**: none of the Go-specific Additional Constraints (JSON
config, single binary, SIGHUP resilience, `http.Server` timeouts, etc.) apply to this
feature — it changes test execution tooling, not the `cmd/testbackend` binary's runtime
behavior.

**Note on Development Workflow & Quality Gates**: this feature is the direct fulfillment of
two existing gates: "`go test -race ./...` MUST run and MUST pass on every commit" (this
feature makes that possible on hosts without cgo, and automates it via CI) and
"Integration/system tests MUST be run through Docker... a Dockerfile ... MUST be kept up
to date" (this feature creates that Dockerfile for the first time).

No violations requiring justification. Complexity Tracking table below is intentionally
empty.

**Post-Phase-1 re-check**: data-model.md, contracts/, and quickstart.md introduce no new
Go dependency, no new interface/abstraction in `cmd/testbackend`, and no restructuring of
existing packages. The only new "structure" is root-level tooling files, which is what
this feature is. All gates above still hold unchanged after design.

## Project Structure

### Documentation (this feature)

```text
specs/002-move-test-docker/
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
│   └── testbackend/              # existing, unchanged (Milestone 0)
├── scripts/
│   ├── launch-testbackends.ps1   # existing (Milestone 0)
│   └── docker-test.ps1           # NEW: builds Dockerfile.test, then runs go build / go vet /
│                                  #      go test -race as three separate `docker run` steps,
│                                  #      so a failure names which step failed (FR-006)
├── Dockerfile.test                # NEW: golang:1.22-bookworm-based test-runner image; source
│                                  #      is bind-mounted at `docker run` time, not COPYed in,
│                                  #      so the image itself stays stable across source edits
├── .github/
│   └── workflows/
│       └── ci.yml                 # NEW: triggers on push (any branch) and pull_request
│                                  #      (targeting main); runs the same Dockerized gate as
│                                  #      scripts/docker-test.ps1, via actions/checkout@v4 +
│                                  #      plain shell steps only (FR-010); timeout-minutes set
│                                  #      (FR-008)
├── specs/
│   ├── 001-test-backend-harness/
│   └── 002-move-test-docker/      # this feature's spec/plan/tasks
├── go.mod
└── PLAN.md
```

**Structure Decision**: the test-runner image is named `Dockerfile.test` rather than a bare
`Dockerfile`, even though it's the only Dockerfile in the repo today — switchyard itself
ships as a single Go binary, not a container image, so an unqualified `Dockerfile` would
misleadingly suggest a production/deployment artifact. Naming it explicitly as the test
environment avoids a rename/disambiguation later if a real deployment Dockerfile is ever
added. `scripts/docker-test.ps1` follows the existing `scripts/launch-testbackends.ps1`
convention (PowerShell, per `.specify/init-options.json`'s `"script": "ps"` setting) so
local developers and CI run the literal same commands. No `tests/` directory is added —
this feature changes how the existing `cmd/testbackend` tests run, not what they test.

## Complexity Tracking

> No entries — Constitution Check reported no violations requiring justification.

| Violation | Why Needed | Simpler Alternative Rejected Because |
|-----------|------------|-------------------------------------|
| — | — | — |
