# Checks, tests and builds DR Terminal for this machine into apps/terminal/dist/:
# the app (nsgo build) and, beside it, the dr CLI the app starts its server with.
# -SkipTests skips nsgo check, go vet and the tests. -Run then starts the app on its
# own, not attached to this console; remaining arguments go to the app, such as
# --standalone to run without the background dr server.
[CmdletBinding()]
param(
    [switch]$SkipTests,
    [switch]$Run,
    [Parameter(ValueFromRemainingArguments = $true)]
    [string[]]$AppArgs = @()
)
$ErrorActionPreference = 'Stop'
$projectRoot = Split-Path $PSScriptRoot -Parent
. (Join-Path $PSScriptRoot 'common.ps1')
Use-Go
$env:CGO_ENABLED = '0'
$target = Get-NsgoTarget
$appRoot = Get-AppRoot $projectRoot
Push-Location $projectRoot
try {
    if (!$SkipTests) {
        Push-Location $appRoot
        try {
            go tool nsgo check -target $target
            if ($LASTEXITCODE) { throw 'Check failed' }
        } finally { Pop-Location }
        go vet ./pkg/... ./cmd/... ./apps/terminal/...
        if ($LASTEXITCODE) { throw 'Vet failed' }
        go test ./pkg/... ./cmd/...
        if ($LASTEXITCODE) { throw 'Tests failed' }
        go tool nsgo test ./apps/terminal/...
        if ($LASTEXITCODE) { throw 'App tests failed' }
    }
    # A copy started from dist/ holds its executable open; stop it so the build can replace it.
    Stop-BuiltApp $projectRoot
    Push-Location $appRoot
    try {
        go tool nsgo build -target $target -installers=false
        if ($LASTEXITCODE) { throw 'Build failed' }
    } finally { Pop-Location }
    $executable = Get-BuiltApp $projectRoot $target
    $env:GOARCH = if ($target -eq 'windows_arm64') { 'arm64' } else { 'amd64' }
    go build -trimpath -o (Join-Path (Split-Path $executable) 'dr.exe') ./cmd/dr
    if ($LASTEXITCODE) { throw 'CLI build failed' }
} finally {
    Remove-Item Env:GOARCH -ErrorAction SilentlyContinue
    Pop-Location
}
Write-Output "Built: $executable"
if (!$Run) { exit 0 }

# Started on its own, not attached to this console: the script returns at once.
$startArgs = @{ FilePath = $executable; WorkingDirectory = (Split-Path $executable) }
if ($AppArgs.Count) { $startArgs.ArgumentList = $AppArgs }
Start-Process @startArgs
Write-Output "Started $executable"