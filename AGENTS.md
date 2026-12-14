# DR Terminal (水杉终端)

A Windows-only terminal emulator and persistent multiplexer built with [NSGo](https://github.com/nsgo-dev/nsgo) and `libghostty-vt`. It began as a fork of `nsgo-dev/weft-app` and is developed independently; NSGo is its only upstream.

## Repository Layout

- `pkg/protocol` — JSON-RPC control protocol, framed binary data/mirror streams, and schema types.
- `pkg/layout` — Binary split-tree and floating-layer layout engine.
- `pkg/osc` — Streaming parser for OSC extensions (OSC 7501 Program Status, OSC 7577 Resume Records, OSC 9/777 Notifications, OSC 7 CWD, OSC 0/2 Title).
- `pkg/config` — Lua 5.1 configuration & action scripting engine (`init.lua`, `dr.bind`, `dr.unbind`, `dr.mode`, `dr.action`, `dr.call`, `dr.client.queue`).
- `pkg/server` — Persistent server (local socket, TCP, WebSocket, ConPTY + `base/terminal.Mirror`, block creators, event pub/sub, tunnels, filesystem transfer, undo close, focus history). `dr exec` wraps commands per pane shell dialect (PowerShell, cmd, POSIX) in `exec_wrap.go`.
- `pkg/client` — Multi-transport client (local socket, TCP, WebSocket, SSH) and `MirrorConn` adapter for `base/terminal.Options.Conn`.
- `pkg/cli` & `cmd/dr` — The `dr` CLI and headless server binary.
- `apps/terminal` — The NSGo GUI app.
- `docs/public/{en,zh}` — Bilingual user and developer documentation.

## Rules

- Windows only (x64 and arm64). Stay pure Go with zero cgo.
- Build and test with `scripts/build.ps1` (nsgo check, vet, tests, then nsgo build; `-SkipTests` skips the first three); `scripts/lcompile.ps1 -Run` also runs the app. CI runs on `windows-latest`.
- Tests must not assume a POSIX shell: use `cmd.exe` or `powershell.exe -NoLogo -NoProfile` panes.
- Never touch or collide with a user's live `%LocalAppData%\dr-terminal\server.sock` during tests; isolate via `--socket` / `DR_SOCKET` / temp dirs.
- Report any NSGo framework bugs or missing capabilities to `nsgo-dev/nsgo` (PRs from the `fanlusky/nsgo` fork), implement & merge upstream fixes, and update `go.mod`.
