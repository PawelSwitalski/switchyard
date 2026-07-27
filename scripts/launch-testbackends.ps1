<#
Builds cmd/testbackend if needed and launches a default 3-instance fixture set
(ports 9001-9003) in the background as a single command (FR-009, SC-004).
#>

$ErrorActionPreference = "Stop"

$repoRoot = Resolve-Path (Join-Path $PSScriptRoot "..")
$binPath = Join-Path $repoRoot "testbackend.exe"
$defaultPorts = @(9001, 9002, 9003)

if (-not (Test-Path $binPath)) {
    Write-Host "Building testbackend..."
    & go build -o $binPath (Join-Path $repoRoot "cmd/testbackend")
}

$portsArg = ($defaultPorts -join ",")
Write-Host "Starting testbackend on ports $portsArg..."
Start-Process -FilePath $binPath -ArgumentList "--ports=$portsArg" -NoNewWindow -PassThru | Out-Null

$deadline = (Get-Date).AddSeconds(2)
foreach ($port in $defaultPorts) {
    $ready = $false
    while ((Get-Date) -lt $deadline) {
        try {
            $client = New-Object System.Net.Sockets.TcpClient
            $client.Connect("127.0.0.1", $port)
            $client.Close()
            $ready = $true
            break
        } catch {
            Start-Sleep -Milliseconds 50
        }
    }
    if (-not $ready) {
        throw "testbackend instance on port $port was not ready within 2 seconds"
    }
}

Write-Host "All instances ready: $portsArg"
