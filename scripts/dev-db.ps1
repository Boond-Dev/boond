#Requires -Version 7.0
<#
.SYNOPSIS
    Start only the Postgres service from docker-compose.yml and wait until healthy.

.DESCRIPTION
    Brings up the `postgres` service with `docker compose up -d postgres`, polls
    the container healthcheck until it reports `healthy`, then prints the
    connection URL to export as BOOND_DATABASE_URL.

    The pgdata volume is never removed. To wipe the development database, do it
    deliberately and manually: docker compose down -v.

.PARAMETER TimeoutSeconds
    How long to wait for the healthcheck before failing. Default 90.

.PARAMETER Stop
    Stop the Postgres service instead of starting it (volumes are kept).

.EXAMPLE
    pwsh -NoProfile -File scripts/dev-db.ps1

.EXAMPLE
    pwsh -NoProfile -File scripts/dev-db.ps1 -Stop
#>
[CmdletBinding()]
param(
    [ValidateRange(5, 600)]
    [int]$TimeoutSeconds = 90,

    [switch]$Stop
)

Set-StrictMode -Version Latest
$ErrorActionPreference = 'Stop'

$repoRoot = Split-Path -Parent $PSScriptRoot
$composeFile = Join-Path $repoRoot 'docker-compose.yml'
$databaseUrl = 'postgres://boond:boond@localhost:5432/boond?sslmode=disable'

function Assert-DockerCompose {
    if (-not (Get-Command docker -ErrorAction SilentlyContinue)) {
        throw 'docker was not found on PATH. Install Docker Desktop (or point BOOND_DATABASE_URL at an existing Postgres).'
    }

    & docker compose version *> $null
    if ($LASTEXITCODE -ne 0) {
        throw 'docker compose (v2) is required but not available.'
    }

    if (-not (Test-Path -LiteralPath $composeFile)) {
        throw "docker-compose.yml not found at $composeFile."
    }
}

function Invoke-Compose {
    param([Parameter(Mandatory)][string[]]$ComposeArgs)

    & docker compose @ComposeArgs
    if ($LASTEXITCODE -ne 0) {
        throw "docker compose $($ComposeArgs -join ' ') failed with exit code $LASTEXITCODE."
    }
}

Assert-DockerCompose
Push-Location -LiteralPath $repoRoot
try {
    if ($Stop) {
        Invoke-Compose -ComposeArgs @('stop', 'postgres')
        Write-Host 'Postgres stopped. Data volume kept.'
        return
    }

    Invoke-Compose -ComposeArgs @('up', '-d', 'postgres')

    # Poll the container's Docker healthcheck rather than guessing at startup.
    $deadline = (Get-Date).AddSeconds($TimeoutSeconds)
    $status = 'unknown'

    while ((Get-Date) -lt $deadline) {
        $containerId = @(& docker compose ps -q postgres 2>$null) |
            Where-Object { $_ } |
            Select-Object -First 1

        if ($containerId) {
            $rawStatus = @(& docker inspect --format '{{.State.Health.Status}}' "$containerId" 2>$null) |
                Where-Object { $_ } |
                Select-Object -First 1

            if ($rawStatus) {
                $status = "$rawStatus".Trim()
                if ($status -eq 'healthy') { break }
                if ($status -eq 'unhealthy') {
                    throw "Postgres reported unhealthy. Inspect it with: docker compose logs postgres"
                }
            }
        }

        Start-Sleep -Milliseconds 1000
    }

    if ($status -ne 'healthy') {
        throw "Timed out after ${TimeoutSeconds}s waiting for Postgres to become healthy (last status: $status). Check: docker compose logs postgres"
    }

    Write-Host 'Postgres is healthy.'
    Write-Host "  URL: $databaseUrl"
    Write-Host "  PowerShell: `$env:BOOND_DATABASE_URL = '$databaseUrl'"
    Write-Host '  Next: go run ./cmd/boond migrate'
}
finally {
    Pop-Location
}
