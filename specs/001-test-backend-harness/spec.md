# Feature Specification: Test Backend Harness

**Feature Branch**: `001-test-backend-harness`

**Created**: 2026-07-27

**Status**: Draft

**Input**: User description: "Milestone 0 test harness from PLAN.md — cmd/testbackend: N HTTP servers with configurable latency/failure, a flippable /healthz endpoint, and a script to launch several backends together. This harness is the fixture every later switchyard milestone (routing, load balancing, health checking, hot reload) is tested against."

## Clarifications

### Session 2026-07-27

- Q: Should this harness's own launch mechanism (FR-009) be Docker-based now, or plain OS
  processes for now, with Dockerization happening later once the proxy exists? → A: Plain
  OS-process launch script only for this feature; Docker Compose is introduced later, once the
  proxy is being tested against these backends.
- Q: What should happen when the harness tries to bind a port that's already in use? → A: Fail
  immediately with a clear error identifying the conflicting port; no instances start.
- Q: What should happen when a backend instance is configured with an invalid latency or
  failure-rate value (e.g., negative, or a failure rate over 100%)? → A: Reject at startup with
  a clear error naming the invalid field; the instance does not start.
- Q: What happens to a request already in flight on an instance when that instance is marked
  unhealthy mid-request? → A: The in-flight request completes normally; only the health
  endpoint's status changes.

## User Scenarios & Testing *(mandatory)*

### User Story 1 - Tell backend instances apart (Priority: P1)

A developer building or testing switchyard starts several backend instances at once and sends
requests through the proxy (or directly). For every response, the developer needs to know
exactly which backend instance produced it, so that routing and load-balancing behavior can be
verified.

**Why this priority**: without a way to distinguish instances, no later milestone (routing,
load balancing, failover) can be tested at all — this is the minimum viable fixture.

**Independent Test**: start 3 backend instances and send a request to each one directly; each
response identifies its own instance and reflects the request it actually received.

**Acceptance Scenarios**:

1. **Given** 3 backend instances are running on sequential ports, **When** a request is sent to
   each instance directly, **Then** each response identifies the port it was served from.
2. **Given** a backend instance receives a request with a specific path and headers, **When**
   the response is inspected, **Then** it echoes back the same path and the headers the instance
   actually received.
3. **Given** 3 backend instances are running, **When** two different instances are queried,
   **Then** their responses are distinguishable from one another.

---

### User Story 2 - Simulate slow or failing backends (Priority: P2)

A developer wants to test how switchyard's load balancing and health checking behave when a
backend is slow or unreliable, without writing a special-purpose backend for each scenario.

**Why this priority**: load-balancing strategies (e.g., least-connections) and passive health
detection can only be verified by observing behavior against controllable failure and latency
conditions.

**Independent Test**: start a backend instance configured with added latency and a non-zero
failure rate, send a batch of requests, and confirm the observed latency and failure rate match
what was configured.

**Acceptance Scenarios**:

1. **Given** a backend instance is configured with an artificial response delay, **When** a
   request is sent to it, **Then** the response arrives no sooner than the configured delay.
2. **Given** a backend instance is configured with a failure rate and a failure status code,
   **When** a batch of requests is sent to it, **Then** approximately that fraction of responses
   carry the configured failure status and the remainder succeed normally.

---

### User Story 3 - Flip a backend's health without stopping it (Priority: P3)

A developer wants to verify that switchyard's active health checking removes an unhealthy
backend from rotation and restores it later, without killing and restarting a process (which
would also drop its connections and defeat the test).

**Why this priority**: this is what makes automated, repeatable failover testing possible; it
depends on User Story 1 already existing (instances must be distinguishable and addressable)
but is not required for the most basic routing tests.

**Independent Test**: start a backend instance, confirm its health endpoint reports healthy,
flip it to unhealthy via an admin action, confirm the health endpoint now reports unhealthy,
then flip it back and confirm it reports healthy again — all without restarting the process.

**Acceptance Scenarios**:

1. **Given** a running backend instance, **When** its health endpoint is queried, **Then** it
   reports healthy by default.
2. **Given** a running backend instance, **When** an admin action marks it unhealthy, **Then**
   its health endpoint immediately reports unhealthy while the instance keeps running and keeps
   serving normal (non-health) requests.
3. **Given** a backend instance previously marked unhealthy, **When** it is restored, **Then**
   its health endpoint reports healthy again.

---

### Edge Cases

- What happens when the admin action to mark a backend unhealthy is invoked on an instance that
  is already unhealthy?
- What happens when zero instances are requested?

## Requirements *(mandatory)*

### Functional Requirements

- **FR-001**: The harness MUST be able to start a configurable number of independent backend
  instances, each listening on its own port.
- **FR-001a**: If any instance's port is already in use, the harness MUST fail immediately with
  an error identifying the conflicting port, and MUST NOT start any instance in that set.
- **FR-002**: Each backend instance MUST identify itself in every response it sends (at minimum,
  the port it is listening on), so a caller can determine which instance handled the request.
- **FR-003**: Each backend instance MUST echo back the request path and the headers it received,
  so header-forwarding and path-rewriting behavior can be verified from the response alone.
- **FR-004**: Each backend instance MUST support a configurable artificial response delay,
  applied to every request it serves, to allow latency-dependent behavior to be tested.
- **FR-005**: Each backend instance MUST support a configurable failure rate and failure status
  code, causing that fraction of requests to receive the configured failure response instead of
  a normal one.
- **FR-005a**: If an instance's configured delay or failure rate is invalid (e.g., negative, or
  a failure rate exceeding 100%), the harness MUST reject the configuration at startup with an
  error naming the invalid field, and that instance MUST NOT start.
- **FR-006**: Each backend instance MUST expose a health-check endpoint that reports healthy by
  default.
- **FR-007**: Each backend instance MUST expose an admin action that flips its own reported
  health status to unhealthy, and a corresponding action that restores it to healthy — both
  without restarting the instance's process or disrupting other running instances.
- **FR-008**: A backend instance's health-check endpoint MUST reflect its current health status
  (healthy or unhealthy) at the time it is queried.
- **FR-008a**: Marking an instance unhealthy MUST only change what its health-check endpoint
  reports; any request already in flight on that instance at the time MUST be allowed to
  complete normally.
- **FR-009**: The harness MUST provide a single operation that launches a full set of backend
  instances together as plain OS processes (not containers), so it can be used as a repeatable
  fixture at the start of a test run. Containerized (Docker) launch is out of scope for this
  feature and is expected to be introduced once the harness is exercised together with the
  proxy in a later milestone.
- **FR-010**: Backend instances MUST run independently of one another, such that configuring,
  failing, or marking one instance unhealthy has no effect on any other running instance.

### Key Entities

- **Backend Instance**: a single simulated backend server. Key attributes: the port it listens
  on, its configured response delay, its configured failure rate and failure status, and its
  current health status (healthy/unhealthy).
- **Instance Set**: the group of backend instances launched together for a test run; exists only
  for the duration of that run.

## Success Criteria *(mandatory)*

### Measurable Outcomes

- **SC-001**: A developer can start multiple backend instances and identify which instance
  produced any given response with 100% accuracy, using only the response contents.
- **SC-002**: When a backend instance is configured with a given failure rate, the observed
  failure rate over 100 requests is within 5 percentage points of the configured value.
- **SC-003**: Flipping a running backend instance's health status is reflected on its next
  health-check request, with no process restart and no interruption to its ability to serve
  normal requests.
- **SC-004**: A developer can launch a full multi-instance test fixture with a single command,
  and all instances are ready to serve requests within 2 seconds.
- **SC-005**: A developer can run a complete failover test scenario (start instances, fail one,
  observe it become unavailable, restore it, observe it become available again) without ever
  stopping a process.

## Assumptions

- This harness is a development/testing tool used to exercise switchyard; it is not part of the
  switchyard production binary and is not deployed alongside it.
- The harness runs only in local development and CI environments, so its admin and health
  endpoints do not require authentication.
- Unless configured otherwise, a simulated failure response uses HTTP 503 (Service Unavailable).
- Ports for a set of instances are assigned sequentially starting from a configurable base port.
- "Launching a full set of backend instances together" refers to a single developer-facing
  operation (e.g., one script or one command), not a requirement on how that operation is
  implemented.
