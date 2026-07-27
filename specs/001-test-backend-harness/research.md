# Phase 0 Research: Test Backend Harness

No `[NEEDS CLARIFICATION]` markers remain in the Technical Context — the `/speckit-clarify`
session already resolved the feature-level ambiguities (Docker scope, port-conflict behavior,
invalid-config behavior, in-flight-request behavior). This document instead resolves the
concrete implementation decisions the plan depends on, so tasks.md can be written without
further judgment calls.

## Decision: port specification via explicit comma-separated list

**Decision**: `--ports` takes a comma-separated list of explicit TCP ports (e.g.
`--ports=9001,9002,9003`), one instance per listed port.

**Rationale**: PLAN.md's own acceptance criteria address specific ports directly (e.g. "curl
each backend"), and Milestone 3's acceptance test calls out giving *one* backend a different
`--latency` value — which requires being able to target a specific port with a specific
configuration by running the tool again for just that port. An explicit list is simpler to
parse (`strings.Split` + `strconv.Atoi`, no off-by-one range math) and is unambiguous about
exactly which ports will be bound, which matters for FR-001a's fail-fast-on-conflict behavior.

**Alternatives considered**:
- `--base-port` + `--count` (sequential range): rejected — adds a second flag and range math
  for no real benefit, since the harness's job is to be predictable, not compact.
- Random/ephemeral ports: rejected — the whole point of this harness (FR-002) is that ports are
  known and stable so later milestones' routing/balancing configs can reference them directly.

## Decision: `--latency` and `--fail-rate`/`--fail-status` apply uniformly per invocation

**Decision**: a single `cmd/testbackend` invocation applies the same delay, failure rate, and
failure status to every instance it starts in that invocation. Heterogeneous instances (e.g.
"two fast, one slow") are achieved by running the tool multiple times against disjoint port
sets, not by a per-port configuration syntax within one invocation.

**Rationale**: FR-004/FR-005 require each *instance* to support configurable delay/failure —
they don't require one *process* to mix configurations across instances. A per-port config
syntax (e.g. `9001:200ms,9002:0ms`) adds parsing complexity and a second failure mode (malformed
per-port entries) for a capability the milestones never actually need simultaneously in one
invocation — Milestone 3's acceptance scenario itself achieves "one slow backend among three" by
starting that one backend separately. This keeps FR-005a's validation surface small: one delay
value and one failure-rate value to validate per invocation, not N independent ones.

**Alternatives considered**:
- Per-port config strings: rejected per Principle V (no premature abstraction) — no current
  milestone task needs it, and it can be added later without breaking the flag surface (a new
  optional flag, not a change to existing ones).

## Decision: `--fail-rate` is a float in `[0.0, 1.0]`

**Decision**: `--fail-rate` is a `float64` fraction between 0.0 and 1.0 inclusive (e.g. `0.1` =
10% of requests fail). Values outside that range are rejected per FR-005a.

**Rationale**: matches Go's idiomatic `flag.Float64Var`, needs no unit suffix parsing, and
directly maps to the sampling check (`rand.Float64() < failRate`) with no conversion step —
fewer places for an off-by-a-factor-of-100 bug to hide.

**Alternatives considered**: integer percentage (`0`-`100`) — rejected, purely a matter of
convention with no behavioral difference; fraction form needs less code at the comparison site.

## Decision: failure sampling uses top-level `math/rand` functions

**Decision**: use the package-level `rand.Float64()` (not a locally constructed `*rand.Rand`)
to decide whether a given request fails.

**Rationale**: the Go standard library documents the top-level `math/rand` convenience functions
as safe for concurrent use by multiple goroutines (they share a lock internally). Every instance
serves requests concurrently on its own `http.Server`, so this avoids hand-rolling
synchronization for what is a non-cryptographic, low-stakes coin flip — directly satisfies
Principle VII (justified concurrency: no new lock needed, and the reason is stated here for the
implementation comment).

**Alternatives considered**: one `*rand.Rand` per instance guarded by a `sync.Mutex` — rejected,
adds a lock on every request for no behavioral benefit over the already-concurrency-safe
top-level functions.

## Decision: two-phase startup (open all listeners, then serve)

**Decision**: `main.go` first calls `net.Listen("tcp", addr)` for every configured port and
collects the results. If any `Listen` call fails, it closes every listener already opened, logs
the specific conflicting address, and exits non-zero without ever calling `Serve` — satisfying
FR-001a ("MUST NOT start any instance in that set").

**Rationale**: `http.ListenAndServe` combines listening and serving in one call, which makes
"stop everything if any one port is taken" awkward to implement correctly (by the time a later
port fails, earlier instances are already serving traffic). Separating `net.Listen` from
`(*http.Server).Serve` gives an explicit validation point between "can we bind everything" and
"start accepting traffic," which is exactly the fail-fast, all-or-nothing behavior FR-001a and
FR-005a require together (config validation happens before any `Listen` call at all; port
conflicts are caught in the `Listen` phase, before any `Serve` call).

**Alternatives considered**: attempt `ListenAndServe` per port and tear down already-started
servers on first failure — rejected, requires graceful shutdown of already-serving instances
under a partial-startup race, which is strictly more complex than not starting them in the
first place.

## Decision: admin endpoints live on the same port as the instance they control

**Decision**: `/healthz`, `POST /admin/unhealthy`, and `POST /admin/healthy` are registered on
each instance's own `http.ServeMux`, on the same port as its normal echo traffic — not on a
separate shared admin port.

**Rationale**: FR-007 says each instance exposes an admin action that flips "its own" health
status; addressing an instance's admin endpoints via that instance's own port (e.g.
`POST :9002/admin/unhealthy` only ever affects the instance on 9002) is the most direct reading
and needs no routing table mapping admin requests to a target instance.

**Alternatives considered**: one shared admin port for the whole instance set, with a
`?backend=` or path-based selector — rejected as premature; the future switchyard proxy has a
dedicated admin listener design (PLAN.md Milestone 6), but that's a different binary with a
different set of concerns (draining live traffic) — copying that shape here has no present
payoff (Principle V).

## Decision: launch script is PowerShell, not a POSIX shell script

**Decision**: `scripts/launch-testbackends.ps1`, a PowerShell script using `Start-Process` to
launch a default instance set in the background.

**Rationale**: the development environment is Windows (`.specify/init-options.json` already
records `"script": "ps"` for this project's own tooling), and Go's `net/http`/`os/signal`
behavior is identical regardless of which shell launches the binary — there's no networking
concept lost by picking one shell over the other. A single script keeps the fixture usable with
one command (FR-009) without maintaining two scripts that can drift apart.

**Alternatives considered**: POSIX shell script (`launch-testbackends.sh`) as PLAN.md's own
wording suggests ("Makefile or shell script") — deferred rather than rejected: if development
later happens from a POSIX shell or CI needs it, an equivalent `.sh` script can be added without
touching `cmd/testbackend` itself, since the script is a thin wrapper around the already-built
binary.

## Decision: testing combines in-process `httptest` with one real-subprocess smoke test

**Decision**: instance-level behavior (echo contents, delay, failure rate, health toggling) is
tested with table-driven tests against `httptest.NewServer`-wrapped handlers (real sockets, per
Principle IV). Additionally, one `cli_test.go` test builds the actual `cmd/testbackend` binary
with `go build`, runs it as a real OS process via `os/exec`, issues real HTTP requests against
it, and terminates it — validating flag parsing and process-level startup/shutdown end-to-end.

**Rationale**: `httptest` covers handler logic quickly and precisely; the subprocess test is the
only way to actually exercise flag parsing, the two-phase listen-then-serve startup sequence,
and process shutdown, which no in-process test can reach. Per the spec's Clarifications, this
milestone doesn't require Docker (single-process-under-test, no switchyard proxy involved yet).

**Alternatives considered**: skip the subprocess test and only test internal functions —
rejected, would leave the CLI surface (the actual deliverable per PLAN.md Milestone 0)
unverified by anything.
