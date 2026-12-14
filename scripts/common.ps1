# Helpers the other scripts dot-source.

# Use-Go puts Go on PATH when only scoop's shims have it.
function Use-Go {
 if (Get-Command go -ErrorAction SilentlyContinue) { return }
 $shims = Join-Path $env:USERPROFILE 'scoop\shims'
 if (Test-Path -LiteralPath (Join-Path $shims 'go.exe')) { $env:Path = "$shims;$env:Path"; return }
 throw 'Go was not found; install it with: scoop install go'
}

# Get-NsgoTarget names nsgo's build target for this machine.
function Get-NsgoTarget {
 if ($env:PROCESSOR_ARCHITECTURE -eq 'ARM64') { return 'windows_arm64' }
 return 'windows_x64'
}

# Get-AppRoot is the NSGo app's directory, where nsgo build runs and writes dist/.
function Get-AppRoot([string]$projectRoot) {
 return Join-Path $projectRoot 'apps\terminal'
}

# Get-BuiltApp finds the executable nsgo build wrote for the target, the newest version first.
function Get-BuiltApp([string]$projectRoot, [string]$target) {
 $directory = Get-ChildItem -LiteralPath (Join-Path (Get-AppRoot $projectRoot) 'dist') -Directory -Filter "*-$target" -ErrorAction SilentlyContinue |
  Sort-Object LastWriteTime -Descending | Select-Object -First 1
 if (!$directory) { throw "No build for $target in apps/terminal/dist/; run scripts/build.ps1" }
 $executable = Join-Path $directory.FullName 'DR Terminal.exe'
 if (!(Test-Path -LiteralPath $executable -PathType Leaf)) { throw "Executable not found after build: $executable" }
 return $executable
}

# Stop-BuiltApp stops copies of DR Terminal, and the dr servers they started, run from
# apps/terminal/dist/, leaving others, such as an installed copy, alone. They hold their
# executables open, so a build could not replace them. Stopping a server ends its sessions.
function Stop-BuiltApp([string]$projectRoot) {
 $dist = [IO.Path]::GetFullPath((Join-Path (Get-AppRoot $projectRoot) 'dist')) + [IO.Path]::DirectorySeparatorChar
 Get-Process -Name 'DR Terminal', 'dr' -ErrorAction SilentlyContinue |
  Where-Object { $_.Path -and $_.Path.StartsWith($dist, [StringComparison]::OrdinalIgnoreCase) } |
  ForEach-Object {
   Write-Output "Stopping the running $($_.ProcessName) ($($_.Id))"
   Stop-Process -Id $_.Id -Force
   $_.WaitForExit(5000) | Out-Null
  }
}
