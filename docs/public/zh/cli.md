---
title: CLI 参考
description: 水杉终端全部命令行子命令、全局连接参数与 JSON 自动化接口完整参考。
---

`dr` CLI 通过 JSON-RPC 控制协议与本地或远程水杉终端服务端通信。所有子命令均支持 `--json` 结构化输出，便于 Shell 脚本与 AI 编程 Agent 调用。

## 全局参数

| 参数 | 环境变量 | 说明 |
| --- | --- | --- |
| `--socket <path>` | `DR_SOCKET` | 指定本地套接字文件路径（默认 `%LocalAppData%\dr-terminal\server.sock`） |
| `-S, --server <uri>` | `DR_SERVER` / `DR_HOST` | 指定已保存主机名或连接 URI（`unix://`、`tcp://`、`ws://`、`wss://`、`ssh://`） |
| `--token <secret>` | `DR_TOKEN` | 远程服务端认证令牌 |
| `-C, --client <id\|label>` | — | 指定目标客户端 ID 或标签 |
| `-s, --session <id\|name>` | `DR_SESSION` | 指定目标会话 ID、名称或从 1 开始的序号 |
| `-w, --window <id\|name>` | `DR_WINDOW` | 指定目标窗口（标签页）ID、名称或从 1 开始的序号 |
| `-b, --block <id\|name>` | `DR_BLOCK` | 指定目标窗格（Block）ID、名称或从 1 开始的序号 |
| `--json` | — | 以机器可读 JSON 格式输出 |
| `--autostart` / `--no-autostart` | — | 连接本地套接字时自动拉起守护进程（默认开启） |
| `--timeout <dur>` | — | RPC 请求超时时间（默认 `10s`） |
| `--color <mode>` | `NO_COLOR` | 彩色输出模式：`auto`、`always` 或 `never` |
| `-v, --verbose` | — | 开启详细诊断输出 |

## 工作区与命令执行

### `dr new`
创建新会话（`dr session new` 的别名），可选直接运行初始命令。

```powershell
dr new --name backend --cwd C:\src\api -- go run ./cmd/server
```

### `dr ls`（别名 `list`）
列出所有活动会话及其窗口/窗格计数、名称与状态摘要。

```bash
dr ls
dr ls --json
```

### `dr run`
在新窗口/窗格中运行命令。加上 `--wait` 会等待进程结束并输出退出码；加上 `--keep-open` 会在进程退出后保持窗格打开，显示退出状态并等待按 Enter 关闭。

```powershell
dr run --wait --dir C:\src\project --label tests -- go test -race ./...
dr run --keep-open --dir C:\src\project -- go build ./...
```

### `dr exec`
通过 `dr.terminal.exec` 在已有 Shell 窗格中同步执行命令，打印抓取到的输出并返回命令的精确退出码（`--timeout-sec`，默认 `60` 秒）。命令会按窗格所用 Shell 的语法包装：PowerShell、cmd，或 POSIX（bash、sh 与 WSL 窗格）。

```powershell
dr exec -b blk_01j9 -- go test ./pkg/...
dr exec -b blk_01j9 --timeout-sec 120 --json -- go vet ./...
```

### `dr pane`
简洁的窗格操作子命令组，涵盖命令执行与窗格管理（`run`/`exec`、`list`/`ls`、`capture`、`split`、`close`）。其中 `dr pane run` 与 `dr pane exec` 等价于 `dr exec`。

```bash
dr pane run -b blk_01j9 -- git status -sb
dr pane list --json
dr pane capture blk_01j9 --lines 80
dr pane split --split=right
dr pane close blk_01j9
```

### `dr split`
在二分分屏树中切分当前或指定窗格（`--split=right|left|above|below|up|down|auto`、`--ratio`、`--dir`/`--cwd`、`--float`）。

```powershell
dr split --split=right --ratio 0.45 --cwd C:\src\project
```

### `dr recipe`
管理可复用的工作区布局模板（`list`/`ls`、`save`、`open`/`apply`、`delete`/`rm`）。内置三套开箱即用模板（`agent-dev`、`agent-review`、`web-preview`），用户自定义模板以 `<name>.json` 保存在服务端的 `recipes` 文件夹中（默认服务端为 `%LocalAppData%\dr-terminal\recipes\`）。

```powershell
dr recipe list
dr recipe open agent-dev --dir C:\src\project
dr recipe open web-preview --new-session
dr recipe save my-stack --description "API, worker, and diff pane"
dr recipe delete my-stack
```

### `dr browser`、`dr diff`、`dr view`、`dr markdown`
在终端旁打开内置非终端分屏窗格（`--split right|down`，默认 `right`）：

- `dr browser open <url> [--split right|down]` — 打开原生 WebView 浏览器窗格（默认地址 `http://127.0.0.1:3000`）。
- `dr diff [--staged|--branch] [--split right|down] [--dir PATH]` — 打开实时 Git Diff 视图窗格（默认查看未暂存变更）。
- `dr view <file> [--split right|down]` — 打开带行号的只读文件查看器（`.md` / `.markdown` 文件自动切换为 Markdown 预览）。
- `dr markdown <file> [--split right|down]` — 打开渲染后的 Markdown 预览窗格。

```bash
dr browser open http://localhost:5173 --split right
dr diff --staged
dr view ./pkg/server/server.go --split down
dr markdown ./README.md
```

### `dr do`
在服务端或指定客户端（`-C`）执行内置或 Lua 定义的命名动作，也可通过 `--lua` 直接运行一段沙箱 Lua 脚本。

```bash
dr do pane.zoom          # 别名：toggle_zoom
dr do pane.undo_close    # 别名：undo_close
dr do client.tab.new
dr do client.unread.next
dr do pane.swap_next
dr do dr.terminal.clear
dr do --lua "dr.client.queue('pane.split', { direction = 'right' })"
```

### `dr send`
向终端窗格写入文本或括号粘贴内容（`--paste`）。若不提供文本参数则读取 stdin；添加 `--newline` 或 `--enter` 发送换行/回车。

面向 Agent 窗格时，可使用 `--submit` 或 `--submit-now` 走单窗格 FIFO **提示词队列（Prompt Queue）**（`dr.terminal.queue_prompt`）：

- `--submit`：窗格空闲时立即发送；窗格处于 `working` 或 `blocked` 时自动排队，并在当前轮次结束时按顺序自动派发。
- `--submit-now`：即使处于 `working` 状态也立即发送，但如果窗格处于 `blocked` 等待审批状态则会拒绝发送并返回冲突错误，防止误触发确认提示。

```bash
dr send -b blk_01j9 --enter "git status"
dr send -b blk_01j9 --submit "Run the full test suite next"
dr send -b blk_01j9 --submit-now "Stop and summarize changes"
```

### `dr send-key`
向终端窗格发送一个或多个命名按键（如 `ctrl+c`、`enter`、`escape`、`up`、`ctrl+a`）。

```bash
dr send-key -b blk_01j9 ctrl+c
dr send-key -b blk_01j9 escape
```

### `dr capture`
抓取窗格可见屏幕或回滚缓冲区内容（支持 `--format text|plain|ansi|html|vt|json`、`--ansi`、`--scrollback`、`--lines`、`--trim`）。

```bash
dr capture blk_01j9 --lines 120
dr capture blk_01j9 --scrollback --ansi
```

### `dr kill`
销毁一个或多个会话（按 ID、名称或 1-based 序号）。关闭单个窗格或标签页请使用 `dr block close` 或 `dr window close`。

```bash
dr kill dev
dr kill --session api-refactor
```

### `dr open`
通过已连接的水杉终端客户端打开一个或多个 URL / 文件路径（传入 `--local` 则直接在本机打开）。

```bash
dr open https://localhost:5173
dr open ./coverage.html
```

## 文件传输与端口转发

### `dr cp`
通过分帧二进制流在本地与远程水杉终端服务端之间拷贝文件或目录（`-r`）。远程路径格式为 `HOST:PATH`。

```bash
dr cp prod:/var/log/app.log ./app.log
dr cp -r ./dist prod:/tmp/dist
```

### `dr forward`（别名 `fwd`）
复用当前水杉终端连接进行本地（`-L`）或远程（`-R`）TCP/Unix 端口转发，在前台运行直到按 `Ctrl+C` 终止。

```bash
# 本地端口转发：本机 8080 -> 远端 127.0.0.1:8080
dr forward -L 8080:127.0.0.1:8080

# 远程端口转发：远端 9000 -> 本机 127.0.0.1:3000
dr forward -R 9000:127.0.0.1:3000
```

## 布局与导航

### `dr focus`
聚焦指定窗格或窗口、按方向移动焦点（`left`、`right`、`up`、`down`、`next`、`prev`），或沿焦点历史回退（`--back`）。

```bash
dr focus left
dr focus blk_01ja
dr focus --back
```

### `dr zoom`
切换或显式开启/关闭当前或指定窗格的缩放状态（`--on`、`--off`、`--toggle`）。

```bash
dr zoom
dr zoom blk_01j9 --on
```

### `dr move`
将窗格移动到另一窗格旁（`--beside TARGET --split=right|left|above|below`）、迁移到其他窗口（`--target-window`），或转为浮动图层（`--float`）。

```bash
dr move blk_01j9 --beside blk_01ja --split=right
dr move blk_01j9 --float
```

### `dr swap`
在不重启进程的前提下交换两个窗格在分屏树中的位置。

```bash
dr swap blk_01j9 blk_01ja
```

### `dr resize`
沿指定方向（`left`、`right`、`up`、`down`）调整窗格尺寸，支持 `--amount`（百分比步进，默认 `5`）、`--delta` 或显式 `--ratio`（`0.1`–`0.9`）。

```bash
dr resize --direction right --amount 8
dr resize -b blk_01j9 --direction right --ratio 0.6
```

## 资源对象管理

### `dr session`
管理会话生命周期与撤销恢复（`new`、`ls`/`list`、`inspect`、`rename`、`move`、`kill`、`undo-close`）。

```bash
dr session inspect dev --json
dr session rename dev api-refactor
dr session undo-close
```

### `dr window`
管理会话内的窗口标签页（`new`、`ls`/`list`、`inspect`、`focus`、`move`、`rename`、`close`/`kill`）。

```bash
dr window new --name logs
dr window focus --next
dr window rename win_02 tests
```

### `dr block`
底层窗格检查与生命周期命令（`new`、`ls`/`list`、`inspect`/`info`、`focus`、`types`、`send`、`send-key`、`capture`、`zoom`、`move`、`swap`、`stream`、`call`、`rename`、`close`/`kill`）。

```bash
dr block ls --json
dr block inspect blk_01j9 --json
dr block call blk_01j9 dr.terminal.clear
```

### `dr client`
管理已连接的 GUI / CLI 客户端（`ls`/`list`、`inspect`/`info`、`rename`）。如需向客户端派发 UI 动作，请使用 `dr do -C <client> <action>`。

```bash
dr client ls --json
dr client rename cli_01 work-laptop
```

## 自动化、Agent 与事件流

### `dr status`
向当前终端窗格显式上报 OSC 7501 程序/Agent 状态（`working`、`blocked`、`done`、`error`、`idle`、`clear`）。存在 `DR_SOCKET` 与 `DR_BLOCK` 时优先走服务端 RPC，否则输出 OSC 7501（加 `--osc` 强制输出到 stdout）。

```bash
dr status working "Running test suite" --agent claude --progress 60
dr status blocked "Approve migration?" --agent codex
dr status done "Build complete"
dr status clear
```

### `dr agent`
查看支持的 AI 编程 Agent、列出所有会话中活跃的 Agent、管理原生 Hook，或在多 Agent 之间收发收件箱消息（`list`/`ls`、`status`、`hooks print|install|uninstall|status|doctor`、`message`/`msg`、`inbox`）。

```bash
dr agent list
dr agent status --json
dr agent hooks print claude
dr agent hooks install all
dr agent hooks status
dr agent hooks doctor all
dr agent hooks uninstall gemini

# 多 Agent 收件箱消息协作
dr agent message blk_01ja --from reviewer --submit "Please re-run migrations"
dr agent inbox --block blk_01ja --unread --mark-read
```

`dr agent message <target> [--from NAME] [--reply-to ID] [--submit] <text>` 向目标窗格收件箱投递消息并发布 `agent.message` 事件，加上 `--submit` 时还会同步排入目标窗格的 Prompt Queue。`dr agent inbox [--block ID] [--unread] [--mark-read]` 用于查看单个窗格或全局收件箱消息。

### `dr events`
以 NDJSON（`--json`）流式订阅服务端实时事件，覆盖状态变化（`block.status_changed`）、续跑记录（`block.resume_recorded`）、通知（`block.notification`）、工作目录/标题更新与布局变更。

```bash
dr events --type block.status_changed --json
dr events --type block.status_changed,block.notification --json
```

### `dr wait`
等待目标窗格进程退出、窗口/会话关闭，或窗格进入指定程序状态（`--status done,blocked,error,idle`）。

```bash
dr wait blk_01j9 --status done,blocked --timeout 5m
```

### `dr api`
查看并直接调用 `pkg/server` 暴露的原始 JSON-RPC 2.0 方法（`list`/`ls`、`describe`、`call`）。

```bash
dr api list --json
dr api describe session.list
dr api call session.list
dr api session.list '{}'
```

### `dr actions`
列出服务端、Lua 配置、窗格与指定客户端（`-C`）的可用动作及其参数说明。

```bash
dr actions --json
```

## 服务端、配对、配置与工具

### `dr server`
管理持久化水杉终端守护进程（`run`、`start`、`status`、`logs`、`stop [--if-idle]`、`stdio`、`pair`、`install`）。

`dr server install ssh://USER@HOST [--label NAME] [--binary PATH] [--dry-run]` 用 `uname` 探测远端平台、将 `dr` 二进制上传到远端的 `~/.local/bin/dr`、执行 `dr server start --daemon` 启动远端服务并在本地注册主机快捷方式。远端主机需要 POSIX Shell；请用 `--binary` 上传为该主机编译的 `dr`。

```bash
dr server start
dr server status --json
dr server logs -n 100
dr server stop --if-idle
dr server install ssh://ops@10.0.4.12 --label prod
dr server install ssh://ops@10.0.4.12 --dry-run
```

### `dr pair`
通过配对码与 6 位验证码管理 WebSocket 设备配对（`open`、`status`、`confirm`、`reject`、`close`、`ls`/`list`、`remove`/`rm`），也可通过 `dr server pair` 调用。

```bash
dr pair open --ttl 5m
dr pair status
dr pair confirm
dr pair ls
dr pair remove <device-id>
```

### `dr config`
初始化、查看、校验、体检或热重载 `%AppData%\dr-terminal\init.lua`（或 `DR_CONFIG` 指定的文件）（`init`、`get`、`check`/`validate`、`doctor`、`reload`、`path`）。

`dr config doctor` 会一站式检查 `init.lua` 语法与键位配置、服务端运行状态、Shell 集成以及各编程 Agent 的原生 Hook 安装情况。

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
从 Ghostty、Kitty 或 Alacritty 配置文件导入终端设置（字体、配色主题、光标、透明度、`option_as_meta`、回滚缓冲、内边距与剪贴板策略）并生成水杉终端 Lua 配置（`ghostty`、`kitty`、`alacritty`）。默认打印生成的 Lua 片段，加上 `--apply` 直接追加到 `%AppData%\dr-terminal\init.lua`。不传 `--path` 时从 `%USERPROFILE%\.config\` 读取（`ghostty\config`、`kitty\kitty.conf`、`alacritty\alacritty.toml`）。

```powershell
dr import ghostty
dr import ghostty --apply
dr import kitty --path C:\path\to\kitty.conf --apply
dr import alacritty --path "$env:APPDATA\alacritty\alacritty.toml" --apply
```

### `dr keymap`
查看从 `init.lua` 解析出的生效快捷键、模式、配置文件路径、代数与 SHA-256 哈希。

```bash
dr keymap
dr keymap --mode repeat
```

### `dr hosts`
管理常用远程主机快捷方式（`ls`/`list`、`add`、`remove`/`rm`）。

```bash
dr hosts ls
dr hosts add prod ssh://ops@10.0.4.12
dr hosts remove prod
```

### `dr whoami`
显示调用者身份、服务端地址、PID、版本以及当前会话/窗口/窗格上下文。

```bash
dr whoami --json
```

### `dr terminfo`
查看或安装终端类型定义（`show`、`install`）。Windows 已内置 `xterm-256color`，因此 `install` 无需执行任何操作。

```powershell
dr terminfo show
```

### `dr completion`
生成 `bash`、`zsh` 或 `fish` 的命令行补全脚本（例如在 Git Bash 或 WSL 中使用）。没有 PowerShell 补全脚本。

```bash
source <(dr completion bash)
```

### `dr skill`
显示、安装或移除内置的 AI 编程 Agent Skill 指南（`show`、`setup`、`remove`）。

```bash
dr skill setup
```

### `dr version`
打印 CLI 版本、Commit、构建时间、API 修订号（`dr.v1`）与 Go 运行时版本。

```bash
dr version --json
```
