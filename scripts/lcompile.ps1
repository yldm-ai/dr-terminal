# Compiles DR Terminal (scripts/build.ps1): nsgo check, vet and tests, then the build.
# -SkipTests skips the checks and tests. -Run then runs the app until it closes;
# remaining arguments go to the app, such as --standalone to run without the
# background dr server.
[CmdletBinding()]
param(
    [switch]$SkipTests,
    [switch]$Run,
    [Parameter(ValueFromRemainingArguments = $true)]
    [string[]]$AppArgs = @()
)

$ErrorActionPreference = 'Stop'

$projectRoot = Split-Path -Parent $PSScriptRoot
$buildScript = Join-Path $PSScriptRoot 'build.ps1'
. (Join-Path $PSScriptRoot 'common.ps1')

if (-not (Test-Path -LiteralPath $buildScript -PathType Leaf)) {
    throw "Build script not found: $buildScript"
}

& $buildScript -SkipTests:$SkipTests
if ($LASTEXITCODE) {
    throw "Build failed with exit code $LASTEXITCODE"
}

if (!$Run) { exit 0 }

$executable = Get-BuiltApp $projectRoot (Get-NsgoTarget)
Write-Output "Running $executable (close its window, or Ctrl+C here)"
# The app is a GUI program, which & would not wait for: wait for it here, and stop it if this script is interrupted.
$startArgs = @{ FilePath = $executable; WorkingDirectory = (Split-Path $executable); NoNewWindow = $true; PassThru = $true }
if ($AppArgs.Count) { $startArgs.ArgumentList = $AppArgs }
$app = Start-Process @startArgs
try {
    $app.WaitForExit()
    exit $app.ExitCode
} finally {
    if (!$app.HasExited) { Stop-Process -Id $app.Id -Force }
}
