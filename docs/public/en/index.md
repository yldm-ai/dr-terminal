---
title: Introduction
description: Overview of DR Terminal — a persistent server-client terminal emulator and multiplexer for Windows, powered by NSGo and libghostty-vt.
---

**DR Terminal** is a Windows terminal emulator and persistent multiplexer with a server-client design, built in pure Go with [NSGo](https://github.com/nsgo-dev/nsgo) and `libghostty-vt`. It separates long-lived terminal sessions from every GUI and CLI client so your shells, builds, and AI coding agents keep running when you close or restart the window.

## Why DR Terminal?

Traditional terminal emulators couple the UI process to every PTY—closing the app tears down every running shell. Traditional multiplexers like `tmux` solve persistence, but force terminal emulation through nested escape translation and lack a native desktop UI or structured APIs for AI agents.

DR Terminal unifies both worlds in a single pure-Go architecture:

- **Made for Windows 11**: Windows 11 caption buttons with Snap Layouts, and inline input method composition (TSF) so the candidate window stays at the cursor while you type.
- **Persistent Server Daemon (`dr server`) & Snapshot Recovery**: Owns every PTY, binary split tree, floating layer, scrollback buffer, and OSC/agent state stream. Multiple clients stay in sync simultaneously via live terminal mirroring, and workspace snapshots restore layouts alongside dimmed scrollback transcripts across restarts.
- **PowerShell, cmd and POSIX shells**: New panes start `pwsh.exe`, then `powershell.exe`, then `%COMSPEC%`, then `cmd.exe`. Git Bash, WSL, or any other program can run as a pane command. `dr exec` runs a command in a live pane in that pane's own shell dialect (PowerShell, cmd, or POSIX for bash/sh/WSL).
- **Native `libghostty-vt` Emulation**: Modern VT emulation (24-bit color, Kitty graphics & keyboard protocols, synchronized updates, hyperlinks, wide graphemes) with zero cgo.
- **8-Agent Live Status, Prompt Queue & Attention Management**: Zero-config detection (`pkg/agent`) for Claude Code, Codex, Gemini CLI, OpenCode, Aider, Goose, Amp, and Cursor Agent—plus native hooks, OSC 7501/26/99/7577 support, one-click **Approve (`y`)** / **Deny (`n`)**, a per-pane FIFO Prompt Queue (`dr send --submit`), multi-agent inbox (`dr agent message`), Notification Ring borders, and the `Ctrl+Shift+U` Next Unread Agent jump.
- **Built-In Workspace Panes & Live Context**: Open native WebView **Browser** (`dr browser`), live **Git Diff** (`dr diff`), **Markdown** (`dr markdown`), and **File Viewer** (`dr view`) panes inside any split tree. Sidebar tabs show live Git branch/dirty badges, clickable **Listening Ports** chips open Browser splits, and sessions/tabs support drag-and-drop reordering.
- **Workspace Recipes, Quick Terminal & Productivity Tools**: Reusable layout templates (`dr recipe` with built-in `agent-dev`, `agent-review`, and `web-preview`), a global Quick Terminal (`Alt+\``), an optional system tray icon, Remote Control Guard (`allow_remote_control`), Terminal Inspector, Command Snippets, Quick-Select, Broadcast Input, Read-Only Lock, Layout Presets, and Vim Copy Mode.
- **Programmable Lua 5.1 Config & Config Import**: Live settings (`dr.setting`), chord keymaps (`ctrl+a>|`), exclusive modal bindings (`repeat`), Ghostty themes, custom JSON-RPC actions in `%AppData%\dr-terminal\init.lua`, and one-command import from Ghostty, Kitty, or Alacritty (`dr import`).
- **Multi-Transport Connectivity**: A local socket, TCP, WebSocket (`ws://` / `wss://` with per-device bearer tokens), and OpenSSH stdio bridging (`ssh -T ... dr server stdio`)—with remote server bootstrap (`dr server install`), port forwarding (`dr forward`), and file transfer (`dr cp`).

## Platform Support

DR Terminal runs on Windows only. The whole stack—server, client transports, layout engine, Lua VM, and NSGo GUI—is **pure Go with zero cgo**, so building it needs only Go.

| Platform | Binaries | Transports |
| --- | --- | --- |
| **Windows** (x64 & arm64) | `dr-terminal.exe` (NSGo GUI) + `dr.exe` (CLI & server) | Local socket, TCP, WebSocket, OpenSSH (`ssh://`) |

:::tip[Single Server, Multiple Attached Clients]
Multiple clients—such as several DR Terminal windows and a headless CLI script—can attach to the same DR Terminal session simultaneously. Every client receives synchronized terminal frames via `base/terminal.Mirror`.
:::

## Core Concepts

DR Terminal organizes your workspace into four primitives:

1. **Session**: A named workspace container (for example, `api-refactor` or `prod-ops`) with its own working directory, environment, and window list.
2. **Window (Tab)**: A tab inside a session holding a binary split tree of tiled blocks plus an optional layer of floating overlay blocks.
3. **Block (Pane)**: An individual terminal surface backed by a PTY (or a built-in Browser, Live Git Diff, Markdown, or File Viewer pane) with a unique ID such as `blk_01j9`, its own `libghostty-vt` mirror state, CWD, Git branch status, title, Prompt Queue, and live program/agent status.
4. **Client**: Any connected GUI instance, CLI invocation, or automation agent attached over the JSON-RPC control protocol and framed binary data stream.

## Next Steps

- Follow the [Quick Start](quick-start/) guide to build DR Terminal, launch the server, and open your first session.
- Browse the [CLI Reference](cli/) for every subcommand and JSON automation flag.
- Customize live settings, chord keymaps, and themes in [Lua Configuration](config/).
- Set up 8-agent live detection and hooks in [AI Agent Integration](agents/).
- Explore the internal protocol and mirroring design in [Architecture & Mirroring](architecture/).
