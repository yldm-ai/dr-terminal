---
title: 简介
description: 水杉终端概览——基于 NSGo 与 libghostty-vt 打造、面向 Windows 的持久化服务端-客户端终端模拟器与复用器。
---

**水杉终端**是一款面向 Windows、采用服务端-客户端架构的终端模拟器与持久化复用器，使用 [NSGo](https://github.com/nsgo-dev/nsgo) 与 `libghostty-vt` 以纯 Go 构建。它将长生命周期的终端会话与所有 GUI、CLI 客户端解耦，让 Shell、构建任务和 AI 编程 Agent 在关闭或重启窗口后继续运行。

## 为什么选择水杉终端？

传统终端模拟器将 UI 进程与 PTY 强绑定——关闭窗口就会终止所有子进程。而 `tmux` 等传统终端复用器虽然解决了持久化问题，却不得不引入嵌套转义序列转译，既缺乏原生桌面体验，也缺少面向 AI Agent 的结构化状态与控制接口。

水杉终端用一套纯 Go 零 cgo 架构将两者合二为一：

- **为 Windows 11 打造**：Windows 11 风格的标题栏按钮（支持贴靠布局），以及输入法内联预编辑（TSF），打字时候选窗始终停在光标处。
- **持久化服务端守护进程（`dr server`）与快照恢复**：统一托管所有 PTY、二分分屏树、浮动图层、回滚缓冲区与 OSC/Agent 状态流，支持多客户端实时镜像同步，并在重启后恢复分屏布局与暗化历史回滚上下文。
- **PowerShell、cmd 与 POSIX Shell**：新窗格依次尝试 `pwsh.exe`、`powershell.exe`、`%COMSPEC%`、`cmd.exe`；Git Bash、WSL 或任意程序都可以作为窗格命令运行。`dr exec` 会按窗格所用 Shell 的语法（PowerShell、cmd，或 bash/sh/WSL 的 POSIX 语法）在已有窗格中执行命令。
- **原生 `libghostty-vt` 仿真**：完整支持现代终端协议（24 位真彩色、Kitty 图形与键盘协议、同步刷新、超链接、宽字符字素簇），零 cgo。
- **8 款 AI Agent 实时检测、提示词队列与注意力管理**：内置零配置检测（`pkg/agent`）覆盖 Claude Code、Codex、Gemini CLI、OpenCode、Aider、Goose、Amp 与 Cursor Agent，支持原生 Hook、OSC 7501/26/99/7577、一键 **允许（`y`）** / **拒绝（`n`）**、单窗格 FIFO 提示词队列（`dr send --submit`）、多 Agent 收件箱（`dr agent message`）、通知边框环以及 `Ctrl+Shift+U` 跳转下一个未读 Agent。
- **内置非终端分屏窗格与实时侧边栏上下文**：在任意分屏树中原生打开 **WebView 浏览器**（`dr browser`）、实时 **Git Diff**（`dr diff`）、**Markdown 预览**（`dr markdown`）与 **文件查看器**（`dr view`）；侧边栏实时展示 Git 分支/脏状态与可点击的 **监听端口**（点击即开内置浏览器分屏），并支持拖拽重排会话与标签页。
- **工作区模板、Quick Terminal 与效率工具**：支持可复用布局模板（`dr recipe`，内置 `agent-dev`、`agent-review`、`web-preview`）、全局下拉 Quick Terminal（`Alt+\``）、系统托盘图标、远程控制守卫（`allow_remote_control`）、Terminal Inspector、命令片段（Snippets）、Quick-Select、广播输入、只读锁定、布局预设与 Vim 复制模式。
- **可编程 Lua 5.1 配置与配置导入**：在 `%AppData%\dr-terminal\init.lua` 中配置实时生效选项（`dr.setting`）、和弦快捷键（`ctrl+a>|`）、独占模式（`repeat`）、Ghostty 配色主题与 JSON-RPC 自定义动作，并支持通过 `dr import` 一键导入 Ghostty、Kitty 或 Alacritty 配置。
- **多传输协议互联**：本地走套接字，远程支持 TCP、WebSocket（`ws://` / `wss://` 配合单设备 Bearer Token）以及 OpenSSH stdio 桥接（`ssh -T ... dr server stdio`），内置远端一键部署（`dr server install`）、端口转发（`dr forward`）与文件传输（`dr cp`）。

## 平台支持

水杉终端只支持 Windows。服务端、传输层、布局引擎、Lua 虚拟机与 NSGo 图形界面均为 **纯 Go 零 cgo** 实现，编译只需要 Go。

| 平台 | 产物 | 传输方式 |
| --- | --- | --- |
| **Windows**（x64 与 arm64） | `dr-terminal.exe`（NSGo 图形界面）+ `dr.exe`（CLI 与服务端） | 本地套接字、TCP、WebSocket、OpenSSH（`ssh://`） |

:::tip[一个服务端，多个客户端实时同步]
多个水杉终端窗口与后台自动化 CLI 可以同时附着到同一个水杉终端会话。每个客户端均通过 `base/terminal.Mirror` 实时同步终端帧状态。
:::

## 核心概念

水杉终端将工作区抽象为四个层次：

1. **Session（会话）**：命名工作区容器（例如 `api-refactor` 或 `prod-ops`），包含独立的工作目录、环境变量和窗口列表。
2. **Window（窗口 / 标签页）**：会话内的标签页，持有一棵平铺窗格的二分分屏树以及可选的浮动悬浮图层。
3. **Block（窗格 / 块）**：由 PTY（或内置 Browser、实时 Git Diff、Markdown、File Viewer 窗格）驱动的独立表面，拥有唯一 ID（如 `blk_01j9`）、独立的 `libghostty-vt` 镜像状态、当前目录、Git 分支状态、标题、提示词队列与实时程序/Agent 状态。
4. **Client（客户端）**：通过 JSON-RPC 控制协议和分帧二进制数据流接入的任意 GUI 窗口、CLI 命令或自动化 Agent。

## 下一步

- 阅读[快速开始](quick-start/)，编译水杉终端、启动服务端并创建第一个会话。
- 查阅[CLI 参考](cli/)，了解全部子命令与 `--json` 自动化参数。
- 通过[Lua 配置与快捷键](config/)定制实时配置、和弦键位、独占模式与 Ghostty 主题。
- 查看[AI Agent 集成与 OSC 7501](agents/)，启用 8 款 Agent 状态监测与原生 Hook。
- 深入[架构与终端镜像](architecture/)，理解服务端镜像、传输层与零 cgo 设计。
