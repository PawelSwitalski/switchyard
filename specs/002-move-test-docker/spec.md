# Feature Specification: Dockerized Test Execution and CI Automation

**Feature Branch**: `002-move-test-docker`

**Created**: 2026-07-27

**Status**: Draft

**Input**: User description: "Move test do docker, also create CI github actions for this"

## Clarifications

### Session 2026-07-27

- Q: Should this feature create both a Dockerfile and a docker-compose.yml now, or a Dockerfile only, deferring compose orchestration until a second service actually needs it? → A: Dockerfile only now; add a compose file later when multi-process tests actually arrive (e.g. proxy + testbackend in Milestone 1).
- Q: Should the GitHub Actions workflow use only official/first-party actions and plain shell steps, or is any well-maintained marketplace action acceptable? → A: Official/first-party actions only (e.g. `actions/checkout`) or plain shell steps — no third-party marketplace actions, consistent with the project's Standard-Library-Only philosophy extended to CI tooling.

## User Scenarios & Testing *(mandatory)*

### User Story 1 - Run the full test gate reproducibly regardless of the host machine (Priority: P1)

A maintainer working on any machine — including one without a C compiler installed, as
happened during Milestone 0 development — needs to run the project's complete test gate
(`go test -race ./...`) and get a trustworthy result, without first having to install and
configure a C toolchain themselves.

**Why this priority**: the constitution makes `go test -race ./...` a mandatory gate on
every commit. Today that gate silently cannot run at all on a host lacking cgo support,
which means the most important correctness check in the project can be skipped by
accident. This is the actual problem motivating the feature and has already blocked a
milestone's verification once.

**Independent Test**: on a machine with no C compiler installed (reproducing the exact
failure already observed), run the project's documented Dockerized test command and
confirm `go test -race ./...` executes to completion and reports a real pass/fail result.

**Acceptance Scenarios**:

1. **Given** a developer machine with no C compiler installed, **When** the maintainer
   runs the project's documented Docker-based test command, **Then** the full test suite
   runs with the race detector enabled and reports pass/fail.
2. **Given** the Docker-based test command has just been run, **When** the maintainer
   inspects the output, **Then** it is unambiguous which tests passed or failed, matching
   what `go test -race ./...` would report on a machine that does have a working cgo
   toolchain.
3. **Given** a new dependency or backend is added in a future milestone, **When** the
   Docker test environment definition is reviewed, **Then** it is kept up to date so the
   Dockerized run continues to reflect the project's real test surface (constitution
   Development Workflow gate).

---

### User Story 2 - Catch regressions automatically on every push and pull request (Priority: P2)

A maintainer pushes a commit or opens a pull request and needs to know, without manually
running anything, whether the change passes the project's full test gate.

**Why this priority**: automated CI is the mechanism that actually enforces the
constitution's "MUST pass on every commit" gate going forward — without it, the gate
depends entirely on a human remembering to run tests locally before pushing.

**Independent Test**: push a commit containing a deliberately failing test to a branch and
confirm the CI workflow runs automatically and reports a failing status; push a fix and
confirm it reports success, without any manual trigger.

**Acceptance Scenarios**:

1. **Given** a commit is pushed to any branch or a pull request is opened against `main`,
   **When** the CI workflow runs, **Then** it builds the project and runs the full test
   suite (including the race detector) automatically, with no manual step required.
2. **Given** a pushed commit contains a failing test, **When** CI finishes, **Then** the
   run is clearly marked as failed and identifies which test(s) failed.
3. **Given** a pushed commit passes all tests, **When** CI finishes, **Then** the run is
   clearly marked as successful.

---

### User Story 3 - See CI status directly on a pull request (Priority: P3)

A maintainer reviewing a pull request needs to see the test result inline, without leaving
the PR page or hunting for a separate build log.

**Why this priority**: this is a review-quality-of-life improvement on top of US2's
automation; the feature already delivers its core value without it, but it's the
standard, expected presentation of CI results on GitHub.

**Independent Test**: open a pull request against a branch with the CI workflow enabled
and confirm a status check appears on the PR reflecting the latest run's pass/fail state.

**Acceptance Scenarios**:

1. **Given** a pull request is open, **When** the CI workflow completes for the latest
   commit on that PR, **Then** a status check visible on the PR reflects the result.

---

### Edge Cases

- What happens when the CI workflow itself cannot build the Docker test image (e.g. a
  broken Dockerfile)? The run MUST fail loudly and be distinguishable from a normal test
  failure, so a maintainer doesn't mistake "the environment is broken" for "the code is
  broken."
- What happens if a test hangs indefinitely inside the container? The CI run MUST time out
  and fail rather than consume CI resources indefinitely.
- What happens on a documentation-only change (e.g. editing a `.md` file)? The workflow
  MAY still run the full suite; correctness is prioritized over minimizing CI usage at this
  project's current scale, and skip-logic is deferred rather than adding scope now.

## Requirements *(mandatory)*

### Functional Requirements

- **FR-001**: The project MUST provide a Docker-based way to run the project's full test
  suite, including the race detector, so the result does not depend on whether the host
  machine happens to have a C toolchain installed.
- **FR-002**: The Docker test environment MUST include a C toolchain sufficient to satisfy
  Go's `-race` (cgo) requirement.
- **FR-003**: Native, non-Dockerized `go test ./...` (without `-race`) MUST remain
  available and documented as a fast local iteration path; the Dockerized run is the
  authoritative gate for the race detector and for CI, not a replacement for quick local
  testing during development.
- **FR-004**: A GitHub Actions workflow MUST run automatically on every push to any branch
  and on every pull request targeting `main`.
- **FR-005**: The GitHub Actions workflow MUST execute the project's test gate — build,
  `go vet`, and `go test -race ./...` — inside the same Docker-based environment defined
  for local use (FR-001), so a maintainer running the documented local command sees the
  same environment CI uses.
- **FR-006**: The GitHub Actions workflow MUST report a clear pass or fail result for each
  run, identifying which step (build, vet, or test) failed when applicable.
- **FR-007**: A completed GitHub Actions run for a pull request's latest commit MUST appear
  as a status check on that pull request.
- **FR-008**: The GitHub Actions workflow MUST enforce a maximum run time, after which a
  hung run is terminated and marked as failed rather than left running indefinitely.
- **FR-009**: The Docker test environment definition MUST be kept up to date as backends
  and services are added, per the constitution's existing Development Workflow gate — this
  feature establishes that definition, it does not introduce the requirement to maintain
  it. For this feature, the definition is a Dockerfile only (single test-runner
  container); a compose file is deferred until a second service actually needs to be
  orchestrated (e.g. proxy + `cmd/testbackend` in a future milestone) — see Clarifications.
- **FR-010**: The GitHub Actions workflow MUST use only official/first-party actions (e.g.
  `actions/checkout`) or plain shell steps; third-party marketplace actions MUST NOT be
  used, consistent with the project's Standard-Library-Only philosophy extended to CI
  tooling (see Clarifications).

### Key Entities

- **Docker Test Environment**: the containerized definition (a Dockerfile for this
  feature; a compose file is added only once a second service needs orchestrating) that
  provides a Go toolchain plus a C compiler, used to run the project's test suite
  reproducibly. Used identically by local developers and by CI.
- **CI Workflow**: the GitHub Actions definition that triggers on push/PR events, runs the
  Docker Test Environment's test gate, and reports a pass/fail status back to GitHub.

## Success Criteria *(mandatory)*

### Measurable Outcomes

- **SC-001**: A maintainer on a machine with no C compiler installed can run one
  documented command and get a real `go test -race ./...` result within 5 minutes
  (including image build time on a clean cache).
- **SC-002**: 100% of pushes and pull requests targeting `main` automatically produce a
  visible pass/fail test result with no manual action required.
- **SC-003**: A failing test is visible on a pull request's status checks within the CI
  workflow's run time, with no maintainer needing to check a separate system.
- **SC-004**: The documented local Docker test command and the CI workflow produce the same
  pass/fail result for the same commit, every time (no environment drift between local and
  CI runs).

## Assumptions

- GitHub Actions is the CI platform, since the project is already hosted on GitHub
  (`github.com/PawelSwitalski/switchyard`) — no other CI system is in scope.
- The Docker environment is Linux-based, consistent with the existing plan.md statement
  that "CI is expected to run Linux" and the constitution's existing Docker requirement for
  integration/system tests; no Windows or macOS container targets are in scope.
- CI runs on every push to any branch and every pull request targeting `main`, not only on
  merges to `main` — catching regressions before merge is the point of the feature.
- No CI caching, matrix builds across Go versions, or deployment steps are in scope for
  this feature — it covers build + vet + test only.
- Branch-protection configuration (requiring the CI status check before merge is allowed)
  is a GitHub repository setting outside this feature's scope; this feature makes the
  status check exist and be visible, not enforces it as a merge gate.
