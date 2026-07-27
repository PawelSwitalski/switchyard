---

description: "Task list for Dockerized Test Execution and CI Automation"
---

# Tasks: Dockerized Test Execution and CI Automation

**Input**: Design documents from `specs/002-move-test-docker/`
**Prerequisites**: plan.md, spec.md, research.md, data-model.md, contracts/, quickstart.md (all present)

**Tests**: this feature adds no new Go code, so no unit/contract test tasks are generated.
Its "tests" are the quickstart.md validation scenarios themselves (running the actual
Docker/CI tooling end-to-end), which are included below as explicit tasks per user story,
since spec.md's Independent Test criteria are exactly that kind of validation.

**Organization**: tasks are grouped by user story (spec.md priorities P1/P2/P3) so each
story is independently implementable and verifiable, per plan.md's Project Structure.

## Format: `[ID] [P?] [Story] Description`

- **[P]**: can run in parallel (different files/actions, no unmet dependencies)
- **[Story]**: which user story this task belongs to (US1, US2, US3)
- File paths are exact, per plan.md's Project Structure

## Path Conventions

Root-level tooling additions to the existing single Go module: `Dockerfile.test`,
`scripts/docker-test.ps1`, `.github/workflows/ci.yml`. No changes to `cmd/testbackend/`.

---

## Phase 1: Setup

**Purpose**: create the one shared artifact every user story depends on

- [X] T001 Create `Dockerfile.test` at the repository root: `FROM golang:1.22-bookworm`,
      set a fixed `WORKDIR` (e.g. `/workspace`), no `COPY` of source — the repository is
      bind-mounted at `docker run` time instead (research.md §1-2; data-model.md Docker
      Test Environment)

**Checkpoint**: `Dockerfile.test` exists; ready for the Foundational build-verification gate

---

## Phase 2: Foundational (Blocking Prerequisites)

**Purpose**: confirm the shared Docker Test Environment actually works before any user
story script or workflow is built on top of it

**⚠️ CRITICAL**: no user story work can begin until this phase is complete

- [X] T002 Verify `Dockerfile.test` builds successfully: run
      `docker build -f Dockerfile.test -t switchyard-test .` from the repository root and
      confirm it completes with no error, and that the resulting image has a working C
      toolchain (`docker run --rm switchyard-test gcc --version` succeeds) (FR-002)
      (depends on T001)

**Checkpoint**: `switchyard-test` image builds and has a working cgo toolchain —
foundation ready for user story work

---

## Phase 3: User Story 1 - Run the full test gate reproducibly regardless of the host machine (Priority: P1) 🎯 MVP

**Goal**: a maintainer on any machine, including one with no C compiler, can run one
documented command and get a real `go test -race ./...` result

**Independent Test**: on a machine with no C compiler installed, run
`./scripts/docker-test.ps1` and confirm `go test -race ./...` executes to completion and
reports a real pass/fail result

- [X] T003 [US1] Implement `scripts/docker-test.ps1`: build `switchyard-test` from
      `Dockerfile.test`, then run `go build ./...`, `go vet ./...`, and
      `go test -race ./...` as three separate `docker run` invocations against the
      bind-mounted repository, printing which specific step failed and exiting non-zero
      on the first failure (FR-001, FR-002, FR-006; contracts/docker-test-command.md)
      (depends on T002)
- [X] T004 [P] [US1] Validate quickstart.md step 1: run `./scripts/docker-test.ps1` and
      confirm the full gate (build, vet, test -race) passes within ~5 minutes on a clean
      Docker cache (SC-001) (depends on T003)
- [X] T005 [P] [US1] Validate quickstart.md step 2: run `go test ./...` natively (no
      Docker) and confirm it still works unaffected, since Docker adds the `-race` gate
      without removing the existing fast local path (FR-003) (depends on T003)
- [X] T006 [US1] Validate quickstart.md step 3: temporarily break an assertion in
      `cmd/testbackend/instance_test.go`, run `./scripts/docker-test.ps1`, confirm the
      failure is attributed specifically to the **test** step (not build or vet) with
      `go test`'s own failure output visible, then revert the change (FR-006) (depends on
      T003)
- [X] T015 [US1] Validate quickstart.md's Docker-build-failure edge case: temporarily
      introduce a syntax error into `Dockerfile.test` (e.g. an invalid instruction), run
      `./scripts/docker-test.ps1`, confirm the failure is reported as an **image build
      failure** distinct from a test failure, then revert the change (depends on T003)

**Checkpoint**: User Story 1 is fully functional and independently testable — this is the MVP

---

## Phase 4: User Story 2 - Catch regressions automatically on every push and pull request (Priority: P2)

**Goal**: pushing a commit or opening a pull request automatically runs the full
Dockerized test gate with no manual action

**Independent Test**: push a commit with a deliberately failing test and confirm the CI
workflow runs automatically and reports a failing status; push a fix and confirm success,
with no manual trigger

- [X] T007 [US2] Implement `.github/workflows/ci.yml`: a `test` job on `ubuntu-latest`
      with `timeout-minutes: 10`, triggered on `push` (any branch) and `pull_request`
      (targeting `main`); steps are `actions/checkout@v4` followed by
      `docker build -f Dockerfile.test -t switchyard-test .` and the same three
      `docker run` invocations (go build / go vet / go test -race) as
      `scripts/docker-test.ps1`, using only that official action or plain shell `run:`
      steps — no other marketplace actions (FR-004, FR-005, FR-008, FR-010;
      contracts/ci-workflow.md) (depends on T002)
- [ ] T008 [US2] Validate quickstart.md step 4: push the `002-move-test-docker` branch and
      confirm the CI workflow starts automatically (visible under the repository's Actions
      tab) with no manual trigger, running the same steps as T003 (FR-004; SC-002)
      (depends on T007)
- [X] T009 [US2] Confirm `.github/workflows/ci.yml`'s three `docker run` steps are
      command-for-command identical to `scripts/docker-test.ps1`'s three steps, so CI's
      per-step failure attribution (FR-006) is guaranteed by construction rather than
      requiring a separate live-failure CI run (depends on T007, T003)
- [ ] T013 [US2] Validate FR-008 timeout enforcement: temporarily lower
      `timeout-minutes` in `.github/workflows/ci.yml` to `1`, push a commit whose test
      sleeps longer than that (e.g. `time.Sleep(2 * time.Minute)` in a throwaway test),
      confirm the GitHub Actions run is terminated and marked failed at ~1 minute rather
      than hanging, then revert both the timeout value and the sleeping test (depends on
      T007)

**Checkpoint**: User Stories 1 AND 2 both work independently

---

## Phase 5: User Story 3 - See CI status directly on a pull request (Priority: P3)

**Goal**: a maintainer sees the CI result inline on a pull request, without leaving the PR
page

**Independent Test**: open a pull request against a branch with the CI workflow enabled
and confirm a status check appears reflecting the latest run's pass/fail state

- [ ] T010 [US3] Validate quickstart.md step 5: open a pull request from
      `002-move-test-docker` into `main` and confirm a CI status check appears directly on
      the PR, reflecting the latest commit's pass/fail result (FR-007; SC-003) (depends on
      T008)
- [ ] T014 [US3] Validate SC-003 and User Story 2 Acceptance Scenario 2 end-to-end: on the
      pull request opened in T010, push one additional commit containing a deliberately
      failing test and confirm the PR's CI status check updates to failed within the
      normal run time; then push a fix commit and confirm the status check flips back to
      passing (depends on T010)

**Checkpoint**: all three user stories are independently functional

---

## Phase 6: Polish & Cross-Cutting Concerns

**Purpose**: final parity and compliance verification across the whole feature

- [ ] T011 [P] Validate quickstart.md step 6: compare the local `docker-test.ps1` result
      against the CI run for the same commit SHA and confirm they agree (SC-004) (depends
      on T004, T008)
- [X] T012 [P] Final compliance review: confirm no `docker-compose.yml` was added anywhere
      in the repository (FR-009 / Clarifications — Dockerfile-only until a second service
      needs orchestrating) and that every step in `.github/workflows/ci.yml` is either
      `actions/checkout` or a plain `run:` step (FR-010) (depends on T007)

---

## Dependencies & Execution Order

### Phase Dependencies

- **Setup (Phase 1)**: no dependencies — start immediately
- **Foundational (Phase 2)**: depends on Setup — BLOCKS all user stories
- **User Stories (Phase 3-5)**: all depend on Foundational completion
  - US1 and US2 can proceed in parallel once Foundational is done (different files:
    `scripts/docker-test.ps1` vs. `.github/workflows/ci.yml`); US3 depends on US2's
    workflow existing and having run at least once (T008)
  - **Exception**: T009 (US2) depends on T003 (US1) being done first, since it verifies
    command-for-command parity against `scripts/docker-test.ps1` — US2's *implementation*
    (T007) can start in parallel with US1, but T009 specifically cannot run until T003
    exists.
- **Polish (Phase 6)**: depends on US1 and US2 both being complete

### Within Each User Story

- Implementation task before its own validation tasks (validation exercises the behavior
  just added)
- Validation tasks that check independent things (e.g. T004 vs. T005) can run in parallel

---

## Parallel Example: User Story 1 + User Story 2

```bash
# Once T002 (Foundational) is done, these touch different files and have no
# dependency on each other:
Task: "Implement scripts/docker-test.ps1"
Task: "Implement .github/workflows/ci.yml"
```

## Parallel Example: User Story 1 validation

```bash
# Once T003 is done, these check independent things:
Task: "Validate full gate passes within ~5 minutes (quickstart step 1)"
Task: "Validate native go test ./... still works (quickstart step 2)"
```

---

## Implementation Strategy

### MVP First (User Story 1 Only)

1. Complete Phase 1: Setup
2. Complete Phase 2: Foundational (CRITICAL — blocks all stories)
3. Complete Phase 3: User Story 1
4. **STOP and VALIDATE**: run `./scripts/docker-test.ps1` and confirm quickstart.md steps 1-3
5. This alone fixes the actual problem that motivated the feature (no cgo on the host
   blocking `-race`), even before CI automation exists

### Incremental Delivery

1. Setup + Foundational → a Docker Test Environment that builds and has a working cgo toolchain
2. Add User Story 1 → local Dockerized test gate → validate via quickstart.md steps 1-3
3. Add User Story 2 → automatic CI on push/PR → validate via quickstart.md step 4
4. Add User Story 3 → PR status visibility → validate via quickstart.md step 5
5. Polish → local/CI parity check + FR-009/FR-010 compliance review

---

## Notes

- [P] tasks touch different files/actions and have no unmet dependency on each other
- Every task names its exact file path — no ambiguity about where tooling goes
- Constitution Principle V (No Premature Abstraction) applies directly to T012's
  compose-file check: a `docker-compose.yml` appearing before a second service exists
  would itself be a defect, not just unnecessary
- Commit after each task or logical group; run `./scripts/docker-test.ps1` before each
  commit once it exists (T003), matching the constitution's Development Workflow gate
