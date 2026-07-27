<!--
Sync Impact Report
Version change: 1.0.0 → 1.1.0
Modified principles:
  - IV. Real-Socket Testing (NON-NEGOTIABLE) → expanded with a Docker-based execution
    requirement for integration/system tests
Added sections: none (existing sections expanded)
Removed sections: none
Templates requiring updates:
  - .specify/templates/plan-template.md ✅ no change needed (Constitution Check section
    is generic and reads gates from this file at plan time)
  - .specify/templates/spec-template.md ✅ no change needed (no principle-specific references)
  - .specify/templates/tasks-template.md ✅ no change needed (no principle-specific references)
  - .claude/skills/speckit-*/SKILL.md ✅ no changes needed (generic, agent-agnostic references)
Follow-up TODOs: none
-->

# switchyard Constitution

## Core Principles

### I. Standard-Library-Only
Only the Go standard library MUST be used for production code (`net/http`, `net`,
`crypto/tls`, `sync/atomic`, `log/slog`, `encoding/json`, and similar). No third-party
imports are permitted in `go.mod` except test helpers, and even those MUST be avoided
where a stdlib alternative exists. If a task appears to need a dependency, implementation
MUST stop and the need MUST be discussed and explicitly approved before `go.mod` is touched.

**Rationale**: confronting HTTP and networking primitives directly, without a framework
hiding them, is the entire point of this project; adding a dependency defeats the
learning goal.

### II. Sequential Milestone Discipline
Milestones MUST be implemented one at a time, in order, as defined in the project's
milestone plan. A milestone MUST compile, pass its tests, and be verified by hand against
its stated acceptance criterion before work begins on the next milestone. Functionality
belonging to a future milestone MUST NOT be implemented early, even when convenient.

**Rationale**: the milestones form a deliberate teaching sequence; skipping ahead breaks
the incremental-understanding structure and produces code exercising concepts not yet
earned.

### III. Explain the Networking, Don't Just Emit Code
Every non-trivial piece of code MUST be accompanied by an explanation of the RFC
behavior, Go runtime detail, or protocol semantic it depends on. A correct implementation
delivered without this explanation is an incomplete deliverable.

**Rationale**: this project exists to teach networking, not to produce a proxy by the
fastest path; code without rationale fails the project's actual purpose.

### IV. Real-Socket Testing (NON-NEGOTIABLE)
Tests exercising networking behavior MUST use real sockets — `net/http/httptest` servers
and real `net.Listener`s. Interfaces MUST NOT be mocked to simulate networking behavior.
Integration and system-level tests (anything exercising more than one process — e.g.
proxy + `cmd/testbackend` instances, health-check failover, hot reload under load) MUST
run inside Docker containers, so the network topology and OS behavior are reproducible
across developer machines and CI rather than dependent on the host's local network stack.

**Rationale**: mocked transport hides exactly the failure modes (partial reads, connection
reuse, timeouts, half-close) this project is built to surface; a passing mock proves
nothing about real behavior. Containerizing multi-process tests removes "works on my
machine" variance in local networking, port availability, and process lifecycle.

### V. No Premature Abstraction
An interface MUST NOT be introduced until a second concrete implementation exists or is
committed to within the current milestone.

**Rationale**: speculative abstraction obscures the concrete networking mechanics this
project is meant to expose, and adds indirection with no present payoff.

### VI. Structural Stability (Ask Before Restructuring)
Packages MUST NOT be moved and exported types MUST NOT be renamed across milestones
without first discussing the change and obtaining explicit agreement.

**Rationale**: unannounced restructuring breaks the reader's mental map of the codebase
and makes milestone-over-milestone progress hard to review.

### VII. Justified Concurrency
Every use of `atomic`, `sync.Mutex`, or a spawned goroutine MUST be accompanied by a
one-sentence statement of which race it prevents and which goroutines contend on it. The
hot request path MUST NOT take a lock.

**Rationale**: proxies are concurrent by nature; unjustified synchronization is either a
bug waiting to surface under `-race` or a latent performance tax on the request path —
both must be caught at review time, not in production.

## Additional Constraints

Technology and operational constraints that apply across all milestones:

- **Config format**: JSON only (no YAML in the standard library); the schema MUST be
  documented alongside any change to it.
- **Go version**: 1.22 or newer, required for `atomic.Pointer`, `ReverseProxy.Rewrite`,
  and the improved `log/slog`.
- **Single binary, no persisted state**: configuration is the only input and metrics are
  the only output; nothing is written to disk at runtime.
- **SIGHUP resilience**: the process MUST survive a `SIGHUP` delivered with a broken
  config file — the running configuration MUST continue serving unaffected, and the
  failure MUST be logged.
- Every `http.Server` and `http.Transport` MUST set explicit timeouts; a zero value means
  infinite and is never acceptable.
- `resp.Body` MUST be closed on every code path, including error paths.
- Every `context` used on the request path MUST derive from `r.Context()` so client
  disconnects propagate correctly.
- Every goroutine MUST have a clear, testable termination condition; no goroutine leaks
  are permitted across config reloads or shutdown.

## Development Workflow & Quality Gates

- The test-backend harness (the first milestone) MUST exist and work before any other
  milestone begins; it is the fixture all later milestones are verified against.
- `go test -race ./...` MUST be run and MUST pass on every commit; the race detector is
  the primary correctness gate for this codebase.
- Goroutine-leak checks (`runtime.NumGoroutine()` before/after) MUST be used to verify
  background-task lifecycle wherever reload or shutdown is involved.
- Integration/system tests MUST be run through Docker (e.g. `docker compose` bringing up
  the proxy alongside `cmd/testbackend` instances); a Dockerfile and compose file for the
  test environment MUST be kept up to date as backends and services are added.
- Every review MUST verify: explicit timeouts on servers/transports, `resp.Body` closure
  on all paths, `r.Context()` derivation, goroutine termination conditions, and a
  lock-free hot request path — before a milestone is considered complete.
- User-facing documentation (README) work MUST begin partway through the milestone
  sequence, once graceful shutdown and draining exist, not be deferred to the end.

## Governance

This constitution supersedes ad hoc practice for all work on switchyard. Amendments
require: (1) the proposed change stated with rationale, (2) a version bump per the policy
below, and (3) propagation of the change to any dependent templates or guidance docs in
the same amendment.

All reviews (self- or assistant-performed) MUST verify compliance with the Core
Principles above before a milestone is marked complete. Any deviation MUST be recorded
with its justification and the simpler alternative that was rejected, and resolved before
the milestone can be considered done.

**Versioning policy**:
- **MAJOR**: backward-incompatible principle removal or redefinition.
- **MINOR**: a new principle is added, or existing guidance is materially expanded.
- **PATCH**: wording clarifications and typo fixes with no semantic change.

The project's milestone plan is the authoritative source for scope, architecture, and
acceptance criteria; this constitution governs how work on that plan is conducted, not
what is built in which milestone.

**Version**: 1.1.0 | **Ratified**: 2026-07-27 | **Last Amended**: 2026-07-27
