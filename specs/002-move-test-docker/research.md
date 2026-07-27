# Research: Dockerized Test Execution and CI Automation

## 1. Base Docker image

**Decision**: `golang:1.22-bookworm`.

**Rationale**: the official Debian-based `golang` image already installs `gcc` and
`libc6-dev` to support `cgo`, so it satisfies FR-002 (a C toolchain for `-race`) with no
extra `apt-get` layer. Pinning to the `-bookworm` variant (rather than the floating
default tag) fixes the Debian base explicitly, which matters for SC-004's "no environment
drift" requirement.

**Alternatives considered**:
- `golang:1.22-alpine` — musl-based; does not include a C compiler by default (`apk add
  gcc musl-dev` would be required), and musl's cgo/race-detector behavior has known subtle
  differences from glibc. Rejected: more Dockerfile complexity for no benefit here, and
  less parity with the glibc-based Linux most contributors and CI actually run.
- A custom image built `FROM debian` with a manually installed Go toolchain. Rejected:
  reinvents what the official image already provides and adds a Go-version-bump
  maintenance step that `golang:1.22-bookworm`'s existing maintainers already handle.

## 2. Source mounting strategy

**Decision**: bind-mount the repository into the container at `docker run` time
(`-v <repo>:/workspace`), rather than `COPY`-ing source into the image.

**Rationale**: keeps the image itself stable and cacheable — it only needs to rebuild when
`Dockerfile.test` or the Go toolchain version changes, not on every source edit. This
keeps SC-001's 5-minute bound dominated by the (cacheable) image pull/build rather than a
`COPY` step re-run on every test invocation, and local iteration during development stays
fast.

**Alternatives considered**:
- Multi-stage image with `COPY . .` baked in. Rejected: forces a rebuild on every source
  change even though nothing about the toolchain changed, which is unnecessary for a
  test-only image with no artifact to publish.

## 3. Test invocation split (build / vet / test as separate steps)

**Decision**: run `go build ./...`, `go vet ./...`, and `go test -race ./...` as three
separate `docker run` invocations against the same image, rather than one combined shell
command or baking the test run into `docker build`.

**Rationale**: FR-006 requires identifying which step failed. Three separate steps map
1:1 onto three separate GitHub Actions log sections (and three separate local script
stages), which satisfies FR-006 for free via each tool's native step-level reporting, with
no extra parsing or tooling needed.

**Alternatives considered**:
- Single `sh -c "go build ./... && go vet ./... && go test -race ./..."`. Rejected: a
  failure only reports "something in the chain failed," which fails FR-006.
- Baking `go test -race ./...` into a `RUN` instruction inside `docker build`. Rejected:
  conflates an image/environment build failure with a test failure, contradicting the
  edge case requirement that the two MUST be distinguishable.

## 4. GitHub Actions workflow structure

**Decision**: a single job on `ubuntu-latest`, with steps: `actions/checkout@v4` → `docker
build` (plain `run:` step) → three `docker run` steps (build, vet, test -race) →
`timeout-minutes: 10` set on the job.

**Rationale**: GitHub-hosted `ubuntu-latest` runners have Docker Engine preinstalled, so no
Docker-in-Docker action is needed — plain `run:` shell steps suffice for both `docker
build` and `docker run`. This also satisfies FR-010 (Clarifications: official actions or
plain shell steps only) more directly than using `docker/build-push-action`, since that
action exists to *push* images to a registry, which this feature never does.

**Alternatives considered**:
- `docker/build-push-action`. Rejected: it's a marketplace action excluded by FR-010, and
  unnecessary here since the image is never pushed anywhere — it only needs to exist for
  the duration of one CI run.

## 5. Trigger configuration

**Decision**: `on: push` (no branch filter) plus `on: pull_request: branches: [main]`, per
FR-004.

**Rationale**: matches spec.md's Assumptions — catching regressions before a PR is even
opened (e.g., on a solo push to a feature branch) is worth more at this project's scale
than avoiding the minor duplicate-run cost when a PR is later opened from that same
branch.

**Alternatives considered**:
- Restricting `push` to `main` only, relying on `pull_request` for feature-branch
  visibility. Rejected: this was flagged as a real trade-off during clarification review,
  but the spec's existing Assumptions section already resolved it in favor of running on
  every push; revisiting via a `concurrency:` cancel-in-progress group is left for a
  future iteration rather than adding scope now.

## 6. Local developer entrypoint

**Decision**: `scripts/docker-test.ps1` — builds `Dockerfile.test`, then runs the same
three `docker run` steps as CI, exiting non-zero on the first failed step and naming it.

**Rationale**: mirrors the existing `scripts/launch-testbackends.ps1` convention from
Milestone 0; this project's chosen automation shell is PowerShell
(`.specify/init-options.json`: `"script": "ps"`). A single documented command satisfies
SC-001 more reliably than multi-line copy-paste instructions.

**Alternatives considered**:
- A `Makefile`. Rejected: introduces a build tool foreign to this PowerShell-scripted,
  Windows-first project for no added benefit over a `.ps1` script.
- Documentation-only instructions with no script. Rejected: SC-001 calls for "one
  documented command"; a script is more reliable under time pressure than a copy-pasted
  multi-line snippet.

## 7. Image tag pinning strategy

**Decision**: pin to the `golang:1.22-bookworm` tag (not `latest`, not a `sha256` digest).

**Rationale**: balances SC-004's reproducibility requirement (a floating `latest` tag could
silently change Go patch versions between a local run and a CI run on different days)
against realistic maintenance burden — digest pinning would need manual bumps whenever
Debian or Go publish patches, which is likely to go stale and unmaintained at this
project's current scale, turning a supply-chain safeguard into a false sense of security.

**Alternatives considered**:
- `golang:latest`. Rejected: directly violates SC-004 by design (moving target).
- Full `sha256` digest pin. Rejected for now on maintenance-realism grounds; worth
  revisiting if the project grows a real release process.
