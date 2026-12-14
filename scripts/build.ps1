# Checks, tests and builds DR Terminal for this machine into apps/terminal/dist/:
# the app (nsgo build) and, beside it, the dr CLI the app starts its server with.
# -SkipTests skips nsgo check, go vet and the tests. -Run then runs the app until it
# closes; remaining arguments go to the app, such as --standalone to run without the
# background dr server.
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

Write-Output "Running $executable (close its window, or Ctrl+C here)"
# The app is a GUI program, which & would not wait for: wait for it here, and stop it
# if this script is interrupted.
$startArgs = @{ FilePath = $executable; WorkingDirectory = (Split-Path $executable); NoNewWindow = $true; PassThru = $true }
if ($AppArgs.Count) { $startArgs.ArgumentList = $AppArgs }
$app = Start-Process @startArgs
try {
    $app.WaitForExit()
    exit $app.ExitCode
} finally {
    if (!$app.HasExited) { Stop-Process -Id $app.Id -Force }
}
