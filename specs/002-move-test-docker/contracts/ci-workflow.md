# Contract: `.github/workflows/ci.yml`

## Triggers

| Event | Filter |
|---|---|
| `push` | any branch |
| `pull_request` | targeting `main` |

## Job: `test`

Runs on `ubuntu-latest`, `timeout-minutes: 10` (FR-008 — a hung run is terminated and
marked failed rather than left running).

**Steps** (in order; each is either the official `actions/checkout` action or a plain
shell `run:` step — FR-010, no other marketplace actions):

1. `actions/checkout@v4` — check out the commit being tested.
2. `docker build -f Dockerfile.test -t switchyard-test .` — build the Docker Test
   Environment (data-model.md).
3. `docker run ... switchyard-test go build ./...`
4. `docker run ... switchyard-test go vet ./...`
5. `docker run ... switchyard-test go test -race ./...`

Steps 3-5 are separate workflow steps specifically so GitHub Actions' own UI shows which
one failed (FR-006) without any extra tooling.

## Status reporting

- Each step's pass/fail is visible in the run's log natively (GitHub Actions default
  behavior — no extra action required for FR-006).
- The overall run's pass/fail appears as a status check on the associated pull request's
  latest commit (FR-007) — this is GitHub's default behavior for any workflow triggered by
  `pull_request`, requiring no additional configuration.
- Branch-protection enforcement of this status check (blocking merge on failure) is a
  repository setting, out of scope for this feature (spec.md Assumptions).

## Parity with local execution

This workflow runs the exact same three commands, against the exact same `Dockerfile.test`
image, as `scripts/docker-test.ps1` (contracts/docker-test-command.md) — see SC-004.
