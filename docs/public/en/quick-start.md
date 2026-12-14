---
title: Quick Start
description: Build DR Terminal on Windows, start the persistent server daemon, launch the native GUI app, and create your first multiplexed session.
---

Get DR Terminal running on Windows (x64 or arm64) in a few minutes.

## Prerequisites

- **Windows** on x64 or arm64
- **[Go](https://go.dev/dl/)** (see `go.mod` for the version). DR Terminal is pure Go, so no C compiler or `CGO_ENABLED=1` is required.

## Build the App & CLI

Clone the repository and build with the build script:

```powershell
git clone https://github.com/yldm-ai/dr-terminal.git
cd dr-terminal

.\scripts\lrun.ps1                 # checks, tests, builds, then runs the app until you close it
.\scripts\lrun.ps1 -SkipTests      # builds and runs without the checks and tests
.\scripts\build.ps1                # checks, tests and builds into apps\terminal\dist\ (-SkipTests, -Run)
```

Or build the CLI directly with Go:

```powershell
go build -o dist\dr.exe ./cmd/dr
```

Put `dist` on your `PATH` (or copy `dr.exe` somewhere that is), then verify:

```powershell
dr version
```

## Start the Persistent Server

Start the background DR Terminal daemon. By default the server listens on a per-user local socket at `%LocalAppData%\dr-terminal\server.sock` (and can also expose TCP or WebSocket endpoints):

```powershell
# Start the local daemon in the background
dr server start

# Check daemon health, PID, and socket path
dr server status
```

:::note[Custom Socket & Isolated Instances]
Use `--socket C:\path\to\dr.sock` or set `DR_SOCKET` when running isolated development or test servers so you never collide with your live personal sessions.
:::

### Exposing WebSocket or Connecting over SSH

To let remote clients attach over WebSocket (a server started by the app listens on port **`7502`** by default):

```powershell
# Run a headless server on the local socket + WebSocket (port 7502)
dr server run --socket "$env:LOCALAPPDATA\dr-terminal\server.sock" --ws 0.0.0.0:7502
```

You can also attach to a DR Terminal server on another machine over SSH without exposing extra ports—`dr --server ssh://user@hostname` (or `DR_SERVER=ssh://user@hostname`) bridges traffic through your local OpenSSH client via `ssh -T user@hostname dr server stdio`.

## Create Your First Session

Use the CLI to create a session, split a pane, and inspect active workspaces:

```powershell
# Create a new session rooted in your current project
dr new --name dev --cwd .

# Split the active pane to the right
dr split --split=right

# List all sessions
dr ls
```

New panes start `pwsh.exe` if it is installed, then fall back to `powershell.exe`, `%COMSPEC%`, and `cmd.exe`. To run Git Bash, WSL, or any other program instead, pass it as the pane command (for example `dr split --split=right -- wsl.exe`).

## Launch the Native GUI App

Run the NSGo app from `apps/terminal`. It starts or attaches to your local DR Terminal server:

```powershell
# Run the app (starts or attaches to the background server)
go run ./apps/terminal

# Run the app on its own, without connecting to or starting the server
go run ./apps/terminal --standalone
```

Or start the built `dist\dr-terminal.exe`.

## Shell Completions & Agent Hooks

`dr completion` generates scripts for `bash`, `zsh`, and `fish`, so completions are available in Git Bash or WSL. You can also install native status hooks for Claude Code, Codex, and Gemini CLI:

```bash
# In Git Bash or WSL: enable bash completions for the current shell
source <(dr completion bash)

# Optional: install native AI coding agent status hooks
dr agent hooks install all
```

## Configure Your Keymaps & Settings

Create `%AppData%\dr-terminal\init.lua` (or point `DR_CONFIG` to a custom file) to configure Ghostty themes, font, and prefix chords, then validate it:

```powershell
dr config init
dr config check
```

See [Lua Configuration](config/) for `dr.setting`, `dr.bind`, `dr.mode`, and `dr.action`.
