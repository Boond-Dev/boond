param(
    [Parameter(Mandatory = $true)]
    [string]$AppDir
)

$ErrorActionPreference = 'Stop'
$overrides = Join-Path $PSScriptRoot 'overrides'
if (-not (Test-Path $overrides)) { throw "overrides directory not found: $overrides" }
if (-not (Test-Path $AppDir)) { throw "app directory not found: $AppDir" }

Copy-Item -Path (Join-Path $overrides '*') -Destination $AppDir -Recurse -Force
Write-Host "Applied Boond connection overrides to $AppDir"
Write-Host "Build with BOOND_SELFHOST=true and BOOND_CSP_HOSTS=<your public host>."
