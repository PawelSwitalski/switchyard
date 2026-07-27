# Contract: per-instance HTTP API

Every endpoint below is served on **each instance's own port** — there is no shared/admin port
for this feature (research.md: admin endpoints live on the same port as the instance).

## `GET|POST|... /{any path}` — echo

Matches any method and any path not reserved below.

**Response**: `200 OK` unless the instance's configured failure rate samples a failure for this
request, in which case it responds with the configured `--fail-status` instead (default `503`).

Response body/headers MUST include, regardless of pass/fail:
- the instance's own port (FR-002)
- the request path as received (FR-003)
- the request headers as received (FR-003)

Every response — pass or fail — is delayed by the instance's configured `--latency` before being
written (FR-004): failure injection changes the status, not whether the delay applies.

## `GET /healthz`

**Response**:
- `200 OK` if the instance's health state is currently `healthy`.
- `503 Service Unavailable` if currently `unhealthy`.

Not subject to the configured artificial failure rate or delay — it reports actual current
health state, not simulated traffic behavior.

## `POST /admin/unhealthy`

Sets this instance's health state to `unhealthy`. Idempotent: calling it while already
unhealthy is a no-op that still returns `200 OK`. Does not affect any other instance (FR-010) or
any request already in flight on this instance (FR-008a).

**Response**: `200 OK` on success.

## `POST /admin/healthy`

Sets this instance's health state back to `healthy`. Idempotent under the same terms as
`/admin/unhealthy`.

**Response**: `200 OK` on success.
