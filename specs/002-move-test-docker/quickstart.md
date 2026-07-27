# Quickstart: Dockerized Test Execution and CI Automation

Validates this feature end-to-end against spec.md's acceptance scenarios and success
criteria. Command/step details: see
[contracts/docker-test-command.md](./contracts/docker-test-command.md) and
[contracts/ci-workflow.md](./contracts/ci-workflow.md).

## Prerequisites

- Docker Desktop/Engine installed and running
- Run all commands from the repository root

## 1. Run the full test gate in Docker (User Story 1 / SC-001)

```powershell
./scripts/docker-test.ps1
```

**Expected**: the image builds, then `go build ./...`, `go vet ./...`, and `go test -race
./...` each run and report pass, all within about 5 minutes on a clean Docker cache. This
must succeed even on a machine with no C compiler installed on the host — that's the
scenario this feature exists to fix.

## 2. Confirm native `go test` still works (FR-003)

```powershell
go test ./...
```

**Expected**: still works as a fast local iteration path (without `-race`, since that still
requires cgo on the host) — Docker did not replace this, it added the authoritative
race-detector gate on top of it.

## 3. Confirm step-level failure identification (FR-006)

Temporarily break a test (e.g., change an assertion in
`cmd/testbackend/instance_test.go` to a value you know is wrong), then:

```powershell
./scripts/docker-test.ps1
```

**Expected**: the script reports failure specifically at the **test** step (not build or
vet), with `go test`'s own failure output visible. Revert the change afterward.

## 4. Push and confirm CI runs automatically (User Story 2 / SC-002)

```powershell
git push origin 002-move-test-docker
```

**Expected**: without any manual trigger, the "CI" GitHub Actions workflow starts running
against the pushed commit (visible under the repository's Actions tab), running the same
steps as step 1 above.

## 5. Open a PR and confirm the status check appears (User Story 3 / SC-003)

Open a pull request from `002-move-test-docker` into `main`.

**Expected**: a status check for the CI run appears directly on the PR, reflecting the
latest commit's pass/fail result, with no separate system to check.

## 6. Confirm local/CI parity (SC-004)

Compare the result of step 1 (local) against the CI run (step 4/5) for the same commit.

**Expected**: identical pass/fail outcome — both run the same three commands against the
same `Dockerfile.test` image, so there is nothing that could cause them to disagree.
