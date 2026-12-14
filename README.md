# DR Terminal

<p align="center">
  <strong>English</strong> |
  <a href="README.zh-CN.md">简体中文</a>
</p>

A Windows terminal emulator and persistent multiplexer, built in pure Go with [NSGo](https://github.com/nsgo-dev/nsgo) and `libghostty-vt`.

## Highlights

- **Made for Windows 11**: Windows 11 caption buttons with Snap Layouts, the Mica backdrop, and inline input method composition. The input method's candidate window stays at the cursor while you type.
- **Persistent sessions**: A background `dr` server owns the terminals, sessions, tabs, split panes, floating panes and scrollback. Close or restart the window without stopping running shells, builds or AI coding agents.
- **PowerShell, cmd and POSIX shells**: New panes start pwsh, then Windows PowerShell, then `%COMSPEC%`. Git Bash, WSL or any other program can run in a pane. `dr exec` runs a command in a live pane in that pane's own shell language and returns its output and exit code.
- **AI agent mission control**:
  - OSC 7501 program status (`working`, `blocked`, `error`, `done`, `idle`), OSC 7577 resume records, OSC 99 / 9 / 777 notifications and OSC 26 progress.
  - Hooks and live status for **Claude Code, Codex CLI and Gemini CLI** (`dr agent hooks install all`).
  - A FIFO prompt queue (`dr send --submit`) holds follow-up prompts while an agent is working or waiting for approval.
  - A multi-agent inbox (`dr agent message` / `dr agent inbox`).
- **Built-in panes**: Browser, live Git diff, Markdown preview and file viewer panes (`dr browser|diff|markdown|view`), also opened by clicking terminal links.
- **Recipes and config import**: Save and restore pane layouts (`dr recipe save|open`), import Ghostty, Kitty or Alacritty configs (`dr import ghostty`), and run diagnostics with `dr config doctor`.
- **Lua 5.1 configuration**: A sandboxed `init.lua` with modal chord keymaps and custom actions (`dr.bind`, `dr.action`, `dr.mode`). Clients connect over a local socket, TCP, WebSocket or SSH.

## Build and run

You need [Go](https://go.dev/dl/) (see `go.mod` for the version). No C compiler is needed.

```powershell
.\scripts\lcompile.ps1             # checks, tests and builds
.\scripts\lcompile.ps1 -Run        # checks, tests, builds, then runs the app until you close it
.\scripts\lcompile.ps1 -SkipTests -Run --standalone   # skips checks and tests; arguments after the switches go to the app
.\scripts\build.ps1                # checks, tests and builds only (-SkipTests, -Run)
```

The build goes to `apps\terminal\dist\DR Terminal-<version>-windows_<arch>\`: `DR Terminal.exe`, the `dr.exe` CLI it starts its server with, and `ghostty-vt.dll`. Rebuilding stops copies of the app, and the `dr` servers, started from that folder.

Or directly with Go:

```powershell
go run ./apps/terminal --standalone    # the app, without the background server
go build -o dist\dr.exe ./cmd/dr       # the CLI
```

`--standalone` runs the app without connecting to or starting the background server. Without it, the app uses the server, starting one if none is running.

## CLI quick reference

```powershell
# Sessions, splits and running commands in panes
dr server start
dr new dev
dr split --split=right -- npm run dev
dr exec -- go test ./...                  # runs in an existing shell pane and returns its exit code
dr run --wait --keep-open -- go test ./... # keeps the pane open after the command finishes

# AI agents, the prompt queue and messages between agents
dr agent hooks install all                # wires Claude Code, Codex CLI and Gemini CLI hooks
dr send --submit "run the full test suite"
dr agent message --from reviewer "tests passed"

# Built-in panes, recipes and config import
dr browser http://127.0.0.1:4321
dr diff
dr markdown README.md
dr recipe save dev-stack
dr import ghostty --write
```

## Repository layout

```
.
├── pkg/
│   ├── protocol/    # JSON-RPC control protocol, binary mirror/data frames, schema types
│   ├── layout/      # Split-tree and floating-pane layout engine
│   ├── osc/         # Streaming OSC 7501 / 7577 / 99 / 26 / 9 / 777 / 7 / 0 / 2 parser
│   ├── shellint/    # Shell integration for zsh / bash / fish (OSC 133 + OSC 7)
│   ├── sysinfo/     # Git branch/dirty state and listening ports
│   ├── config/      # Sandboxed Lua 5.1 init.lua engine, recipes, config import
│   ├── server/      # Persistent server: terminals, scrollback snapshots, prompt queue
│   ├── client/      # Client over a local socket, TCP, WebSocket or SSH, and MirrorConn
│   └── cli/         # The dr CLI, shell completions and the agent skill guide
├── cmd/dr/          # dr: the CLI and the headless server
├── apps/terminal/   # The NSGo app
├── scripts/           # build.ps1, lcompile.ps1 (compile, -Run to run), common.ps1
└── docs/public/{en,zh}
```

## Origin

DR Terminal began as a fork of [nsgo-dev/weft-app](https://github.com/nsgo-dev/weft-app) (MIT) and is developed independently, for Windows only. Fixes to NSGo itself go upstream to [nsgo-dev/nsgo](https://github.com/nsgo-dev/nsgo).

## License

[MIT](LICENSE)
