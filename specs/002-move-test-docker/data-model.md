# Data Model: Dockerized Test Execution and CI Automation

This feature is infrastructure/tooling, not application data — there are no persisted
entities or database-style records. The "entities" below are the concrete artifacts that
replace spec.md's Key Entities, expressed as the files that define them.

## Docker Test Environment

**Represented by**: `Dockerfile.test` (repository root)

**Attributes**:
- Base image: `golang:1.22-bookworm` (research.md §1)
- Working directory: a fixed path (e.g. `/workspace`) that the repository is bind-mounted
  onto at `docker run` time — the image itself contains no copy of the source
  (research.md §2)
- No `ENTRYPOINT`/`CMD` baked in beyond a shell default — the exact command (`go build
  ./...`, `go vet ./...`, or `go test -race ./...`) is supplied at `docker run` time so
  the same image serves all three gate steps (research.md §3)

**Validation rules**:
- Exactly one Dockerfile exists for this feature; no `docker-compose.yml` is added until a
  second service actually needs orchestrating (Clarifications, FR-009) — a compose file
  present without a second service is itself a spec violation, not just unnecessary.
- The image MUST include a working C toolchain (`gcc`, `libc6-dev` or equivalent) so
  `go test -race` does not fail with a cgo error (FR-002).

**Lifecycle**: rebuilt only when `Dockerfile.test` or `go.mod`'s Go version changes; reused
across every local test run and every CI run until then (no per-run rebuild required,
since source is mounted, not copied).

## CI Workflow

**Represented by**: `.github/workflows/ci.yml`

**Attributes**:
- Triggers: `push` (no branch filter) and `pull_request` (targeting `main`) — FR-004
- Steps, in order: checkout (`actions/checkout@v4`) → `docker build` → `docker run` (go
  build) → `docker run` (go vet) → `docker run` (go test -race) — FR-005, FR-006
- Job-level `timeout-minutes` set to bound a hung run — FR-008
- Action allowlist: `actions/checkout` only, or plain `run:` shell steps — no other
  marketplace actions (FR-010)

**Validation rules**:
- Every workflow step MUST be either an official GitHub-maintained action or a plain
  shell (`run:`) step — a third-party marketplace action anywhere in the file fails this
  rule (FR-010).
- The workflow MUST run the exact same three commands (build/vet/test-race) that
  `scripts/docker-test.ps1` runs locally, against the same `Dockerfile.test` image, so
  local and CI results cannot structurally diverge (SC-004).

**Lifecycle**: triggered per push/PR event by GitHub; each run is independent and
stateless (no caching, no persisted state between runs, per spec.md Assumptions).

## Relationship

The CI Workflow's steps are a direct, automated invocation of the Docker Test
Environment — CI does not define its own separate test logic. `scripts/docker-test.ps1`
and `.github/workflows/ci.yml` both build and run the same `Dockerfile.test`, so there is
exactly one place (`Dockerfile.test`) that defines "what environment tests run in," per
SC-004.
