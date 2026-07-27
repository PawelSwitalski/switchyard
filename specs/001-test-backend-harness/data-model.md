# Phase 1 Data Model: Test Backend Harness

Derived from spec.md's Key Entities, resolved against the Decisions in research.md. This tool
holds no persisted data — everything below lives in process memory for the lifetime of the
instance (or instance set).

## Backend Instance

A single simulated backend server, one per configured port, alive for the lifetime of the
`cmd/testbackend` process that started it.

| Field | Type | Set by | Mutable at runtime? | Notes |
|---|---|---|---|---|
| `port` | int | `--ports` (one entry) | No | Identity of the instance; used to self-report in every response (FR-002). |
| `listener` | `net.Listener` | opened during startup validation phase | No | Bound before any instance starts serving (research.md: two-phase startup). |
| `delay` | `time.Duration` | `--latency` (shared across the invocation, research.md) | No | Applied to every request (FR-004). |
| `failRate` | float64, `[0.0, 1.0]` | `--fail-rate` (shared across the invocation) | No | Validated at startup (FR-005a); invalid values reject before any listener opens. |
| `failStatus` | int (HTTP status) | `--fail-status` | No | Defaults to 503 per spec Assumptions if not set. |
| `healthy` | `atomic.Bool` | starts `true` | Yes, via admin actions | The only mutable field; read on every `/healthz` and echo request, written only by this instance's own admin handlers (FR-007). |

**Validation rules** (enforced before any listener opens, so a failure aborts the whole set —
FR-001a, FR-005a):
- `port` must parse as a valid TCP port number.
- `failRate` must be within `[0.0, 1.0]`.
- `delay` must be non-negative.
- `failStatus`, if set, must be a valid HTTP status code (100-599).

**State transitions** (`healthy` field only):

```
        POST /admin/unhealthy
 [healthy] ───────────────────► [unhealthy]
     ▲                               │
     └───────────────────────────────┘
        POST /admin/healthy
```

Both transitions are idempotent: invoking either admin action when already in that state is a
no-op that still returns success (low-impact edge case, deferred during clarification with this
as the assumed safe default). Neither transition affects any request already in flight (FR-008a)
or any other instance (FR-010).

## Instance Set

The group of Backend Instances started together by one `cmd/testbackend` invocation (FR-009).
Not a distinct runtime object — it exists only as "the set of instances this process manages,"
and its lifetime is exactly the process's lifetime.

| Field | Type | Notes |
|---|---|---|
| `instances` | `[]*instance` | One per `--ports` entry, in the order given. |

**Validation rules**:
- At least one port must be configured (spec Edge Case: zero instances requested — treated as a
  usage error, since a fixture with nothing to serve has no purpose).
- No two configured ports may be identical (a duplicate is indistinguishable from a port
  conflict and is rejected the same way, per FR-001a).

**Lifecycle**: all instances are validated and bound (research.md: two-phase startup) before any
of them start serving; on `SIGINT`/`SIGTERM`, all instances are shut down together so the process
exits cleanly (no goroutine leaks, per the constitution's Development Workflow gate).
