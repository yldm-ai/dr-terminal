---
title: Architecture & Mirroring
description: Deep dive into DR Terminal's server-client architecture, base/terminal.Mirror, multi-transport networking, binary split trees, agent detector, and pure-Go zero-cgo design.
---

DR Terminal is structured as a monorepo of composable Go packages with **zero cgo**, built for Windows on x64 and arm64.

## Monorepo Package Layout

| Package | Responsibility |
| --- | --- |
| `pkg/protocol` | JSON-RPC 2.0 control messages, framed binary streams (`dr.terminal.mirror.v1`, `dr.data.bytes.v1`), pairing payloads, and DR Terminal schema types |
| `pkg/layout` | Binary split-tree layout engine, floating overlay layer, zoom state, and geometry math |
| `pkg/osc` | Streaming parser for OSC 7501 (Program Status), OSC 7577 (Resume Records), OSC 9 / 9;4 / 777 (Notifications & Progress), OSC 52 (Clipboard), OSC 7 (CWD), and OSC 0/2 (Title) |
| `pkg/agent` | Zero-config live detector for 8 AI coding agents, multi-signal status fusion, and idempotent hook installer for Claude Code, Codex, and Gemini CLI |
| `pkg/config` | Sandboxed Lua 5.1 configuration engine (`init.lua`, chord trie, exclusive modes, custom actions, Ghostty theme loader) |
| `pkg/server` | Persistent DR Terminal daemon: PTY lifecycle, `base/terminal.Mirror` hub, block creators (`dr.terminal.shell`, `dr.fs`, `dr.tunnel.dial`, `dr.tunnel.listen`, `dr.onboarding`), pub/sub event bus, device pairing, port tunnels, file transfer, undo-close, and focus history |
| `pkg/client` | Multi-transport client (local socket, TCP, WebSocket, OpenSSH stdio bridge) and `MirrorConn` adapter for `base/terminal.Options.Conn` |
| `pkg/cli` & `cmd/dr` | Unified CLI and headless server binary |
| `apps/terminal` | Native NSGo GUI client for Windows |

## Server-Client Terminal Mirroring

Instead of forwarding raw escape sequences through a nested multiplexer layer like `screen` or `tmux`, DR Terminal runs **`libghostty-vt` terminal state mirroring** cleanly between server and client using NSGo's `base/terminal.Mirror`:

1. **Server-Side PTY, OSC & Agent Detector**: Each block owns a PTY paired with a `base/terminal.Mirror` instance inside `pkg/server`. Every byte read from the PTY is fed into:
   - the `pkg/osc` streaming parser and `pkg/agent.Detector` (extracting live status, progress, resume records, CWD, title, and notifications, and publishing `block.status_changed` / `block.notification` / `block.resume_recorded` events), and
   - the terminal mirror state, which tracks screen grids, scrollback, cursor modes, and dirty updates.
2. **Framed Binary Stream (`pkg/protocol`)**: Each client connection multiplexes a single reliable transport into:
   - **Control channel**: JSON-RPC 2.0 requests, responses, and pub/sub event notifications (`session.*`, `window.*`, `block.*`, `layout.*`, `tunnel.*`, `fs.*`, `pairing.*`).
   - **Data / Mirror channels**: Binary framed streams per attached block carrying compressed terminal mirror snapshots, incremental deltas, keyboard input, and resize events.
3. **Client-Side `MirrorConn` Adapter (`pkg/client`)**: The NSGo GUI wires `pkg/client.MirrorConn` directly into `base/terminal.Options.Conn`. When a client attaches to an already-running session (for example after you close and reopen the window), the server sends an immediate mirror snapshot so the screen renders complete on frame one without garbled redraws or missing scrollback.

```text
┌────────────────────────────────────────────────────────────────┐
│                  Persistent DR Terminal Server                 │
│  PTY ─▶ pkg/osc + pkg/agent (8 Agents) ─▶ Event Bus (Pub/Sub)  │
│   │                                                            │
│   └──▶ base/terminal.Mirror ──▶ Layout Tree & Floating Layer   │
└───────────────────────────────┬────────────────────────────────┘
                                │ Framed Binary + JSON-RPC 2.0
          ┌─────────────────────┼─────────────────────┐
          ▼                     ▼                     ▼
   Local Socket / TCP    OpenSSH Stdio Bridge   WebSocket (:7502)
          │               (ssh -T ... stdio)     (Bearer Token)
          ▼                     ▼                     ▼
   DR Terminal app        Remote CLI & GUI       Remote clients
   & dr CLI               (MirrorConn)           (MirrorConn)
```

## Multi-Transport Stack

`pkg/client` and `pkg/server` share the exact same wire protocol across four transports:

- **Local socket**: The default for the app and the `dr` CLI on the same machine. The server listens on a socket file at `%LocalAppData%\dr-terminal\server.sock` (override with `--socket` or `DR_SOCKET`).
- **TCP**: Direct LAN or VPN attachment (e.g., over Tailscale or WireGuard).
- **WebSocket (`ws://` / `wss://`)**: For remote clients (the server started by the app listens on port `7502` by default), authenticated via paired per-device bearer tokens or static bearer tokens, and compatible with HTTPS reverse proxies.
- **SSH (`ssh://[user@]host[:port]`)**: DR Terminal bridges the framed protocol over your system OpenSSH client via `ssh -T [user@]host dr server stdio`. This automatically inherits `~/.ssh/config`, `ProxyJump`, `ssh-agent`, and hardware keys while multiplexing terminal mirroring, `dr cp` file transfers, and `dr forward` tunnels over the same SSH connection.

## Binary Split Trees & Floating Layers

Layout management lives in `pkg/layout` as pure, deterministic data structures:

- **Binary Split Tree**: Every tiled window is a tree where internal nodes store a split axis (`horizontal` or `vertical`) and normalized ratio `(0.0, 1.0)`, and leaf nodes reference a `BlockID`. Operations like `split`, `move`, `swap`, `resize`, and `close` mutate the tree atomically and recalculate cell/pixel rectangles in O(N).
- **Floating Layer**: Each window also carries an ordered list of floating overlay blocks with relative geometry `(x, y, width, height)` so scratchpads, git TUIs, or agent monitors can float above tiled panes.
- **Zoom, Focus History & Undo Close**: Zooming a block sets a window-level override without mutating the underlying split tree. Focus transitions are pushed onto a bounded history stack (`dr focus --back`), and closed panes/windows are retained in an undo ring so `pane.undo_close` / `dr session undo-close` restores layout geometry cleanly.

## Pure Go, Zero cgo

Keeping `CGO_ENABLED=0` across the entire repository is a hard architectural rule:

- Building for Windows x64 and arm64 needs only Go (`scripts/build.ps1` or plain `go build`); no C compiler is involved.
- No C toolchain to install or keep in sync with the Go toolchain.
- Lua 5.1 interpretation (`gopher-lua`), WebSocket transport, OpenSSH stdio bridging, terminal VT mirroring via NSGo, and JSON-RPC framing all execute without cgo.
