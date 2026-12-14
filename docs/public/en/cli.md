---
title: CLI Reference
description: Complete reference for every DR Terminal CLI subcommand, global connection flag, and JSON automation interface.
---

The `dr` CLI controls local and remote DR Terminal servers over the JSON-RPC control protocol. Every command supports structured `--json` output for scripting and AI coding agents.

## Global Flags

| Flag | Environment | Description |
| --- | --- | --- |
| `--socket <path>` | `DR_SOCKET` | Connect to a specific local socket file (default `%LocalAppData%\dr-terminal\server.sock`) |
| `-S, --server <uri>` | `DR_SERVER` / `DR_HOST` | Connect to a saved host label or URI (`unix://`, `tcp://`, `ws://`, `wss://`, `ssh://`) |
| `--token <secret>` | `DR_TOKEN` | Bearer token for authenticated remote servers |
| `-C, --client <id\|label>` | — | Target client ID or label |
| `-s, --session <id\|name>` | `DR_SESSION` | Target session ID, label, or 1-based index |
| `-w, --window <id\|name>` | `DR_WINDOW` | Target window (tab) ID, label, or 1-based index |
| `-b, --block <id\|name>` | `DR_BLOCK` | Target block (pane) ID, label, or 1-based index |
| `--json` | — | Emit machine-readable JSON output |
| `--autostart` / `--no-autostart` | — | Auto-start local daemon when connecting to the local socket (default: true) |
| `--timeout <dur>` | — | RPC request timeout (default: `10s`) |
| `--color <mode>` | `NO_COLOR` | Color output: `auto`, `always`, or `never` |
| `-v, --verbose` | — | Enable verbose diagnostic output |

## Workspace & Execution

### `dr new`
Create a new session (alias of `dr session new`) and optionally run an initial command.

```powershell
dr new --name backend --cwd C:\src\api -- go run ./cmd/server
```

### `dr ls` (alias `list`)
List active sessions, window/block counts, labels, and status summaries.

```bash
dr ls
dr ls --json
```

### `dr run`
Run a command in a new window/block. Pass `--wait` to wait until the process exits and report its exit code, or `--keep-open` to keep the pane open after exit until Enter is pressed.

```powershell
dr run --wait --dir C:\src\project --label tests -- go test -race ./...
dr run --keep-open --dir C:\src\project -- go build ./...
```

### `dr exec`
Execute a command synchronously inside an existing shell pane via `dr.terminal.exec`, printing captured output and returning the command's exact exit code (`--timeout-sec`, default `60`). The command is wrapped in the pane's own shell dialect: PowerShell, cmd, or POSIX (for bash, sh, and WSL panes).

```powershell
dr exec -b blk_01j9 -- go test ./pkg/...
dr exec -b blk_01j9 --timeout-sec 120 --json -- go vet ./...
```

### `dr pane`
Concise pane command group for executing commands and managing blocks (`run`/`exec`, `list`/`ls`, `capture`, `split`, `close`). `dr pane run` and `dr pane exec` are aliases of `dr exec`.

```bash
dr pane run -b blk_01j9 -- git status -sb
dr pane list --json
dr pane capture blk_01j9 --lines 80
dr pane split --split=right
dr pane close blk_01j9
```

### `dr split`
Split the focused or target block into a binary split tree node (`--split=right|left|above|below|up|down|auto`, `--ratio`, `--dir`/`--cwd`, `--float`).

```powershell
dr split --split=right --ratio 0.45 --cwd C:\src\project
```

### `dr recipe`
Manage reusable workspace layout templates (`list`/`ls`, `save`, `open`/`apply`, `delete`/`rm`). Ships with built-in starter recipes (`agent-dev`, `agent-review`, `web-preview`) and stores user recipes as `<name>.json` in the server's `recipes` folder (`%LocalAppData%\dr-terminal\recipes\` for the default server).

```powershell
dr recipe list
dr recipe open agent-dev --dir C:\src\project
dr recipe open web-preview --new-session
dr recipe save my-stack --description "API, worker, and diff pane"
dr recipe delete my-stack
```

### `dr browser`, `dr diff`, `dr view`, `dr markdown`
Open built-in non-terminal split panes alongside your terminals (`--split right|down`, default `right`):

- `dr browser open <url> [--split right|down]` — open a native WebView browser pane (defaults to `http://127.0.0.1:3000`).
- `dr diff [--staged|--branch] [--split right|down] [--dir PATH]` — open a live Git Diff viewer (defaults to unstaged changes).
- `dr view <file> [--split right|down]` — open a read-only file viewer with line numbers (`.md` / `.markdown` files automatically use Markdown preview).
- `dr markdown <file> [--split right|down]` — open a rendered Markdown preview pane.

```bash
dr browser open http://localhost:5173 --split right
dr diff --staged
dr view ./pkg/server/server.go --split down
dr markdown ./README.md
```

### `dr do`
Perform a named server, client (`-C`), or Lua action, or evaluate an inline sandboxed Lua snippet via `--lua`.

```bash
dr do pane.zoom          # alias: toggle_zoom
dr do pane.undo_close    # alias: undo_close
dr do client.tab.new
dr do client.unread.next
dr do pane.swap_next
dr do dr.terminal.clear
dr do --lua "dr.client.queue('pane.split', { direction = 'right' })"
```

### `dr send`
Write text or bracketed paste (`--paste`) input to a terminal block. Reads stdin if no text is provided. Add `--newline` or `--enter` to send a line ending.

For agent panes, pass `--submit` or `--submit-now` to route through the per-pane FIFO **Prompt Queue** (`dr.terminal.queue_prompt`):

- `--submit` submits immediately when the pane is idle, or queues the prompt while `working`/`blocked` and flushes automatically on turn completion.
- `--submit-now` submits immediately even while `working`, but refuses with a conflict error while the pane is `blocked` awaiting approval.

```bash
dr send -b blk_01j9 --enter "git status"
dr send -b blk_01j9 --submit "Run the full test suite next"
dr send -b blk_01j9 --submit-now "Stop and summarize changes"
```

### `dr send-key`
Send one or more named keys (`ctrl+c`, `enter`, `escape`, `up`, `ctrl+a`, etc.) to a terminal block.

```bash
dr send-key -b blk_01j9 ctrl+c
dr send-key -b blk_01j9 escape
```

### `dr capture`
Capture the visible screen or scrollback buffer of a block (`--format text|plain|ansi|html|vt|json`, `--ansi`, `--scrollback`, `--lines`, `--trim`).

```bash
dr capture blk_01j9 --lines 120
dr capture blk_01j9 --scrollback --ansi
```

### `dr kill`
Destroy one or more sessions by ID, label, or 1-based index. (To close a single pane or tab, use `dr block close` or `dr window close`.)

```bash
dr kill dev
dr kill --session api-refactor
```

### `dr open`
Open one or more URLs or file paths via a connected DR Terminal client (or directly on the local machine with `--local`).

```bash
dr open https://localhost:5173
dr open ./coverage.html
```

## File Transfer & Tunnels

### `dr cp`
Copy files or directories (`-r`) between the local machine and a remote DR Terminal server over the framed binary stream. Remote paths use `HOST:PATH`.

```bash
dr cp prod:/var/log/app.log ./app.log
dr cp -r ./dist prod:/tmp/dist
```

### `dr forward` (alias `fwd`)
Forward local (`-L`) or remote (`-R`) TCP/Unix ports over the active DR Terminal connection. Runs in the foreground until interrupted (`Ctrl+C`).

```bash
# Local forward: localhost:8080 -> remote 127.0.0.1:8080
dr forward -L 8080:127.0.0.1:8080

# Remote forward: remote:9000 -> local 127.0.0.1:3000
dr forward -R 9000:127.0.0.1:3000
```

## Layout & Navigation

### `dr focus`
Focus a specific block or window, move focus in a direction (`left`, `right`, `up`, `down`, `next`, `prev`), or step back in focus history (`--back`).

```bash
dr focus left
dr focus blk_01ja
dr focus --back
```

### `dr zoom`
Toggle or explicitly enable/disable zoom (`--on`, `--off`, `--toggle`) on the active or specified block.

```bash
dr zoom
dr zoom blk_01j9 --on
```

### `dr move`
Move a block beside another block (`--beside TARGET --split=right|left|above|below`), to another window (`--target-window`), or convert it to a floating layer (`--float`).

```bash
dr move blk_01j9 --beside blk_01ja --split=right
dr move blk_01j9 --float
```

### `dr swap`
Swap the layout positions of two blocks in the split tree without restarting their processes.

```bash
dr swap blk_01j9 blk_01ja
```

### `dr resize`
Resize a pane along a direction (`left`, `right`, `up`, `down`) using `--amount` (percentage points, default `5`), `--delta`, or an explicit `--ratio` (`0.1`–`0.9`).

```bash
dr resize --direction right --amount 8
dr resize -b blk_01j9 --direction right --ratio 0.6
```

## Resource Management

### `dr session`
Manage sessions (`new`, `ls`/`list`, `inspect`, `rename`, `move`, `kill`, `undo-close`).

```bash
dr session inspect dev --json
dr session rename dev api-refactor
dr session undo-close
```

### `dr window`
Manage window tabs inside a session (`new`, `ls`/`list`, `inspect`, `focus`, `move`, `rename`, `close`/`kill`).

```bash
dr window new --name logs
dr window focus --next
dr window rename win_02 tests
```

### `dr block`
Low-level block inspection and lifecycle commands (`new`, `ls`/`list`, `inspect`/`info`, `focus`, `types`, `send`, `send-key`, `capture`, `zoom`, `move`, `swap`, `stream`, `call`, `rename`, `close`/`kill`).

```bash
dr block ls --json
dr block inspect blk_01j9 --json
dr block call blk_01j9 dr.terminal.clear
```

### `dr client`
Manage connected GUI/CLI clients (`ls`/`list`, `inspect`/`info`, `rename`). To trigger client-side UI actions, use `dr do -C <client> <action>`.

```bash
dr client ls --json
dr client rename cli_01 work-laptop
```

## Automation, Agents & Events

### `dr status`
Report explicit OSC 7501 program/agent status (`working`, `blocked`, `done`, `error`, `idle`, `clear`) to the current terminal block. Uses server RPC when `DR_SOCKET` and `DR_BLOCK` are present; otherwise writes OSC 7501 (or pass `--osc` to always emit OSC 7501 to stdout).

```bash
dr status working "Running test suite" --agent claude --progress 60
dr status blocked "Approve migration?" --agent codex
dr status done "Build complete"
dr status clear
```

### `dr agent`
Inspect supported AI coding agents, list live active agents across all sessions, manage native hooks, or exchange multi-agent inbox messages (`list`/`ls`, `status`, `hooks print|install|uninstall|status|doctor`, `message`/`msg`, `inbox`).

```bash
dr agent list
dr agent status --json
dr agent hooks print claude
dr agent hooks install all
dr agent hooks status
dr agent hooks doctor all
dr agent hooks uninstall gemini

# Multi-agent inbox messaging
dr agent message blk_01ja --from reviewer --submit "Please re-run migrations"
dr agent inbox --block blk_01ja --unread --mark-read
```

`dr agent message <target> [--from NAME] [--reply-to ID] [--submit] <text>` stores a message in the target block's inbox, publishes an `agent.message` event, and optionally queues it through the target pane's Prompt Queue when `--submit` is set. `dr agent inbox [--block ID] [--unread] [--mark-read]` lists inbox messages for a block (or across all blocks).

### `dr events`
Stream real-time server pub/sub events as NDJSON (`--json`)—covering block status transitions (`block.status_changed`), resume records (`block.resume_recorded`), notifications (`block.notification`), CWD/title updates, and layout changes.

```bash
dr events --type block.status_changed --json
dr events --type block.status_changed,block.notification --json
```

### `dr wait`
Wait until a target block exits, a window/session closes, or a block reaches a target program status (`--status done,blocked,error,idle`).

```bash
dr wait blk_01j9 --status done,blocked --timeout 5m
```

### `dr api`
Inspect and invoke raw JSON-RPC 2.0 methods exposed by `pkg/server` (`list`/`ls`, `describe`, `call`).

```bash
dr api list --json
dr api describe session.list
dr api call session.list
dr api session.list '{}'
```

### `dr actions`
List server, Lua config, block, and client (`-C`) actions with their descriptions and parameter schemas.

```bash
dr actions --json
```

## Daemon, Pairing, Config & Utilities

### `dr server`
Manage the persistent DR Terminal daemon (`run`, `start`, `status`, `logs`, `stop [--if-idle]`, `stdio`, `pair`, `install`).

`dr server install ssh://USER@HOST [--label NAME] [--binary PATH] [--dry-run]` probes the remote host with `uname`, uploads a `dr` binary to `~/.local/bin/dr` on that host, starts `dr server start --daemon`, and registers the host shortcut locally. The remote host needs a POSIX shell; use `--binary` to upload a `dr` built for that host.

```bash
dr server start
dr server status --json
dr server logs -n 100
dr server stop --if-idle
dr server install ssh://ops@10.0.4.12 --label prod
dr server install ssh://ops@10.0.4.12 --dry-run
```

### `dr pair`
Manage WebSocket device pairing with a pairing code and 6-digit verification (`open`, `status`, `confirm`, `reject`, `close`, `ls`/`list`, `remove`/`rm`). Also accessible as `dr server pair`.

```bash
dr pair open --ttl 5m
dr pair status
dr pair confirm
dr pair ls
dr pair remove <device-id>
```

### `dr config`
Initialize, inspect, validate, audit, or reload `%AppData%\dr-terminal\init.lua` (or the file named by `DR_CONFIG`) (`init`, `get`, `check`/`validate`, `doctor`, `reload`, `path`).

`dr config doctor` audits `init.lua` syntax and bindings, running server status, shell integration, and native agent hook installation across supported coding agents.

```bash
dr config init
dr config path
dr config get
dr config get dark_theme
dr config check
dr config doctor
dr config reload
```

### `dr import`
Import terminal settings (font, theme, cursor, opacity, option-as-meta, scrollback, padding, clipboard) from Ghostty, Kitty, or Alacritty into DR Terminal Lua settings (`ghostty`, `kitty`, `alacritty`). Prints the generated Lua snippet by default, or appends it to `%AppData%\dr-terminal\init.lua` when `--apply` is passed. Without `--path`, it reads from `%USERPROFILE%\.config\` (`ghostty\config`, `kitty\kitty.conf`, `alacritty\alacritty.toml`).

```powershell
dr import ghostty
dr import ghostty --apply
dr import kitty --path C:\path\to\kitty.conf --apply
dr import alacritty --path "$env:APPDATA\alacritty\alacritty.toml" --apply
```

### `dr keymap`
Display active keybindings, modes, config path, generation, and SHA-256 hash resolved from `init.lua`.

```bash
dr keymap
dr keymap --mode repeat
```

### `dr hosts`
Manage saved remote host shortcuts (`ls`/`list`, `add`, `remove`/`rm`).

```bash
dr hosts ls
dr hosts add prod ssh://ops@10.0.4.12
dr hosts remove prod
```

### `dr whoami`
Display caller identity, server endpoint, PID, version, and active session/window/block context.

```bash
dr whoami --json
```

### `dr terminfo`
Inspect or install the terminal info definition (`show`, `install`). On Windows, `xterm-256color` is built in, so `install` has nothing to do.

```powershell
dr terminfo show
```

### `dr completion`
Generate shell completion scripts for `bash`, `zsh`, or `fish` (for example in Git Bash or WSL). There is no PowerShell completion script.

```bash
source <(dr completion bash)
```

### `dr skill`
Display, install, or remove the built-in AI coding agent guide (`show`, `setup`, `remove`).

```bash
dr skill setup
```

### `dr version`
Print CLI version, commit, build timestamp, API revision (`dr.v1`), and Go runtime version.

```bash
dr version --json
```
