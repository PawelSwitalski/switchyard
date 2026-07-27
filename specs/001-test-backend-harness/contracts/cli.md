# Contract: `cmd/testbackend` CLI

## Flags

| Flag | Type | Required | Default | Validation |
|---|---|---|---|---|
| `--ports` | comma-separated list of ints | Yes | — | At least one entry; each a valid TCP port; no duplicates (data-model.md). |
| `--latency` | duration string (Go `time.ParseDuration` syntax, e.g. `200ms`, `2s`) | No | `0s` | Must be non-negative. |
| `--fail-rate` | float | No | `0.0` | Must be within `[0.0, 1.0]`. |
| `--fail-status` | int (HTTP status) | No | `503` | Must be a valid HTTP status code (100-599). |

## Startup behavior

1. Parse flags. Any parse error (malformed value, unknown flag) exits non-zero with a usage
   message before any validation or network activity — standard `flag` package behavior.
2. Validate all values per the table above and per data-model.md's Instance Set rules. On the
   first validation failure, print an error naming the invalid flag/value and exit non-zero.
   No listener is opened at this stage (FR-005a).
3. Attempt `net.Listen("tcp", ...)` for every port in `--ports`, in order. If any bind fails
   (e.g. address already in use), close every listener already opened in this pass, print an
   error naming the conflicting port, and exit non-zero without serving any traffic (FR-001a).
4. Once every port is bound, start serving on all of them and log one line per instance
   confirming it is ready.
5. On `SIGINT`/`SIGTERM`, shut down all instances and exit 0.

## Exit codes

| Code | Meaning |
|---|---|
| `0` | Clean shutdown after a signal. |
| non-zero | Flag parse error, validation error, or port-bind conflict — no instance is left running. |
