<#
.SYNOPSIS
    Builds Panesthesia for development and launches it.

.DESCRIPTION
    Checks the tools, builds a development build (wails3 task build DEV=true: the frontend,
    the bindings and the Go app, with the web inspector), and starts bin\panesthesia.exe.

    Panesthesia runs one copy at a time, and Windows won't replace a program that is running.
    So if this build is already running the script says so and stops, unless -Restart is
    given, which closes the running copy first.

.PARAMETER Dev
    Runs `wails3 dev` instead: the app with the frontend reloading as its files change.
    Stop it with Ctrl+C.

.PARAMETER Restart
    Closes a running Panesthesia before building and launching the new one.

.PARAMETER NoLaunch
    Builds, and doesn't launch.

.EXAMPLE
    ./run-dev.ps1
    ./run-dev.ps1 -Restart
    ./run-dev.ps1 -Dev
#>
[CmdletBinding()]
param(
    [switch]$Dev,
    [switch]$Restart,
    [switch]$NoLaunch
)

$ErrorActionPreference = 'Stop'
Set-Location -LiteralPath $PSScriptRoot

function Assert-Command([string]$Name, [string]$Hint) {
    if (-not (Get-Command $Name -ErrorAction SilentlyContinue)) {
        throw "$Name isn't on the PATH. $Hint"
    }
}

Assert-Command go 'Install Go: https://go.dev/dl/'
Assert-Command npm 'Install Node.js: https://nodejs.org/'

# Wails is pinned to the version go.mod names (ADR 0001); the build refuses any other wails3.
$pinned = (go list -m -f '{{.Version}}' github.com/wailsapp/wails/v3).Trim()
$install = "go install github.com/wailsapp/wails/v3/cmd/wails3@$pinned"
Assert-Command wails3 "Install it with: $install"
$found = (& wails3 version 2>&1 | Out-String).Trim()
if ($found -ne $pinned) {
    throw "The wails3 on the PATH is '$found', not $pinned, the version go.mod pins. Install it with: $install"
}

$exe = Join-Path $PSScriptRoot 'bin\panesthesia.exe'
$running = Get-Process -Name panesthesia -ErrorAction SilentlyContinue |
    Where-Object { $_.Path -and $_.Path -eq $exe }
if ($running) {
    if (-not $Restart) {
        throw "Panesthesia is running from $exe. Close it, or run this again with -Restart to close it first."
    }
    Write-Host 'Closing the running Panesthesia...' -ForegroundColor Yellow
    # Asked first, so that it can close its browser and leave the profile tidy.
    $running | ForEach-Object { [void]$_.CloseMainWindow() }
    $running | Wait-Process -Timeout 10 -ErrorAction SilentlyContinue
    $running | Where-Object { -not $_.HasExited } | Stop-Process -Force
    $running | Wait-Process -Timeout 5 -ErrorAction SilentlyContinue
}

if ($Dev) {
    Write-Host 'Running wails3 dev: Ctrl+C stops it.' -ForegroundColor Cyan
    wails3 task dev
    exit $LASTEXITCODE
}

Write-Host 'Building a development build...' -ForegroundColor Cyan
wails3 task build DEV=true
if ($LASTEXITCODE -ne 0) { throw "The build failed (exit code $LASTEXITCODE)." }
if (-not (Test-Path -LiteralPath $exe)) { throw "The build finished, but $exe isn't there." }

if ($NoLaunch) {
    Write-Host "Built $exe" -ForegroundColor Green
    exit 0
}
Write-Host "Launching $exe" -ForegroundColor Green
Start-Process -FilePath $exe -WorkingDirectory $PSScriptRoot
