<#
Runs the project's full test gate (build, vet, test -race) inside the Dockerized test
environment, so the result doesn't depend on the host having a C toolchain (FR-001,
FR-002). Mirrors .github/workflows/ci.yml step-for-step (SC-004) — see
contracts/docker-test-command.md.
#>

$ErrorActionPreference = "Stop"

$repoRoot = Resolve-Path (Join-Path $PSScriptRoot "..")
$image = "switchyard-test"

Write-Host "Building $image from Dockerfile.test..."
docker build -f (Join-Path $repoRoot "Dockerfile.test") -t $image $repoRoot
if ($LASTEXITCODE -ne 0) {
    Write-Error "Image build failed (Dockerfile.test) — this is an ENVIRONMENT failure, not a test failure."
    exit 1
}

function Invoke-GateStep {
    param(
        [string]$Name,
        [string[]]$Command
    )
    Write-Host "Running $Name ($($Command -join ' '))..."
    docker run --rm -v "${repoRoot}:/workspace" $image @Command
    if ($LASTEXITCODE -ne 0) {
        Write-Error "$Name step FAILED."
        exit 1
    }
}

Invoke-GateStep -Name "build" -Command @("go", "build", "./...")
Invoke-GateStep -Name "vet" -Command @("go", "vet", "./...")
Invoke-GateStep -Name "test" -Command @("go", "test", "-race", "./...")

Write-Host "All gate steps passed: build, vet, test -race."
