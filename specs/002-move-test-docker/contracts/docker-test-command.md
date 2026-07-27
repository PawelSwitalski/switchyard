# Contract: local Docker test command

## `scripts/docker-test.ps1`

**Prerequisites**: Docker Desktop/Engine installed and running; run from the repository
root.

**Behavior**:

1. Build the test image: `docker build -f Dockerfile.test -t switchyard-test .`
   - On failure: print an error identifying this as an **image build failure** (not a
     test failure — see spec.md Edge Cases) and exit non-zero immediately.
2. Run `go build ./...` inside the image, with the repository bind-mounted.
   - On failure: print an error identifying the **build step** as the point of failure
     and exit non-zero. Later steps do not run.
3. Run `go vet ./...` inside the image.
   - On failure: print an error identifying the **vet step** and exit non-zero. The test
     step does not run.
4. Run `go test -race ./...` inside the image.
   - On failure: print an error identifying the **test step** and exit non-zero,
     preserving `go test`'s own output (which test(s) failed).
5. If all four steps succeed, print a success message and exit 0.

**No flags/arguments**: the script takes no parameters — it always runs the full gate.
Running an individual step manually against the built image (e.g. for debugging a single
test) is supported directly via `docker run`, without going through the script:

```powershell
docker run --rm -v "${PWD}:/workspace" -w /workspace switchyard-test `
  go test -race ./cmd/testbackend/... -run TestSomething -v
```

## Exit codes

| Code | Meaning |
|---|---|
| `0` | Image built and all three gate steps (build, vet, test -race) passed. |
| non-zero | Image build failed, or one of build/vet/test failed — the printed message names which. |
