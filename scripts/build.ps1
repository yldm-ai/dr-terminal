<#
.SYNOPSIS
  Builds DR Terminal (the GUI app and the dr CLI) into dist\.

.EXAMPLE
  .\scripts\build.ps1          # build both
  .\scripts\build.ps1 -Run     # build both and start the app on its own (no background server)
  .\scripts\build.ps1 -Test    # vet and test instead of building
#>
param(
    [switch]$Run,
    [switch]$Test
)
$ErrorActionPreference = 'Stop'
Set-Location (Split-Path $PSScriptRoot -Parent)
$env:CGO_ENABLED = '0'

if ($Test) {
    go vet ./pkg/... ./cmd/... ./apps/terminal/...
    if ($LASTEXITCODE) { exit $LASTEXITCODE }
    go test ./pkg/... ./cmd/...
    if ($LASTEXITCODE) { exit $LASTEXITCODE }
    go tool nsgo test ./apps/terminal/...
    exit $LASTEXITCODE
}

New-Item -ItemType Directory -Force dist | Out-Null
go build -trimpath -ldflags '-H windowsgui' -o dist\dr-terminal.exe ./apps/terminal
if ($LASTEXITCODE) { exit $LASTEXITCODE }
go build -trimpath -o dist\dr.exe ./cmd/dr
if ($LASTEXITCODE) { exit $LASTEXITCODE }
Write-Host "Built dist\dr-terminal.exe and dist\dr.exe"

if ($Run) {
    Start-Process dist\dr-terminal.exe -ArgumentList '--standalone'
}
