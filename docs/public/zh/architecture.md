---
title: 架构与终端镜像
description: 深入解析水杉终端的服务端-客户端架构、base/terminal.Mirror 终端镜像、多传输协议、二分分屏树、Agent 检测器与纯 Go 零 cgo 设计。
---

水杉终端采用清晰的 Go Monorepo 分层架构，面向 Windows x64 与 arm64，坚持 **纯 Go 零 cgo** 实现。

## 仓库模块结构

| 模块 | 职责 |
| --- | --- |
| `pkg/protocol` | JSON-RPC 2.0 控制协议、分帧二进制流（`dr.terminal.mirror.v1`、`dr.data.bytes.v1`）、配对结构以及水杉终端 Schema 类型定义 |
| `pkg/layout` | 二分分屏树布局引擎、浮动悬浮图层、缩放状态与几何计算 |
| `pkg/osc` | 流式 OSC 解析器，覆盖 OSC 7501（程序状态）、OSC 7577（续跑记录）、OSC 9 / 9;4 / 777（通知与进度）、OSC 52（剪贴板）、OSC 7（工作目录）与 OSC 0/2（标题） |
| `pkg/agent` | 8 款 AI 编程 Agent 零配置实时检测器、多信号状态融合以及 Claude Code / Codex / Gemini CLI 的幂等 Hook 安装器 |
| `pkg/config` | 沙箱化 Lua 5.1 配置引擎（`init.lua`、和弦前缀树、独占模式、自定义动作与 Ghostty 主题加载器） |
| `pkg/server` | 持久化水杉终端守护进程：PTY 生命周期、`base/terminal.Mirror` 镜像中心、Block Creators（`dr.terminal.shell`、`dr.fs`、`dr.tunnel.dial`、`dr.tunnel.listen`、`dr.onboarding`）、事件总线、设备配对、端口转发、文件传输、关闭撤销与焦点历史 |
| `pkg/client` | 多传输客户端（本地套接字、TCP、WebSocket、OpenSSH stdio 桥接）以及对接 `base/terminal.Options.Conn` 的 `MirrorConn` 适配器 |
| `pkg/cli` 与 `cmd/dr` | 统一 CLI 工具与无头服务端二进制 |
| `apps/terminal` | 基于 NSGo 构建的 Windows 原生 GUI 应用 |

## 服务端-客户端终端镜像

与 `screen` / `tmux` 将转义序列再做一次嵌套转译不同，水杉终端借助 NSGo 的 `base/terminal.Mirror`，在服务端与客户端之间直接同步 **`libghostty-vt` 终端状态镜像**：

1. **服务端 PTY、OSC 与 Agent 检测**：每个窗格（Block）在 `pkg/server` 中持有一个 PTY 及对应的 `base/terminal.Mirror` 实例。PTY 输出字节同步进入两条路径：
   - `pkg/osc` 流式解析器与 `pkg/agent.Detector`（融合多路信号提取状态、进度、续跑记录、目录、标题与通知，向事件总线发布 `block.status_changed`、`block.notification`、`block.resume_recorded` 等事件）；
   - 终端状态镜像（维护屏幕网格、回滚缓冲区、光标模式与脏区域增量）。
2. **分帧二进制传输（`pkg/protocol`）**：单条可靠传输连接复用为两类逻辑通道：
   - **控制通道**：承载 JSON-RPC 2.0 请求、响应与实时事件推送（`session.*`、`window.*`、`block.*`、`layout.*`、`tunnel.*`、`fs.*`、`pairing.*`）。
   - **数据 / 镜像通道**：按附着窗格隔离的分帧二进制流，传输终端镜像快照、增量差异帧、键盘输入与窗口尺寸变更事件。
3. **客户端 `MirrorConn` 适配器（`pkg/client`）**：NSGo 图形界面将 `pkg/client.MirrorConn` 直接挂载到 `base/terminal.Options.Conn`。客户端重新附着到运行中的会话时（例如关闭窗口后再次打开），服务端立刻下发完整镜像快照，首帧即可还原屏幕与回滚历史。

```text
┌────────────────────────────────────────────────────────────────┐
│                     持久化水杉终端服务端                          │
│  PTY ─▶ pkg/osc + pkg/agent (8 Agents) ─▶ 事件总线 (Pub/Sub)   │
│   │                                                            │
│   └──▶ base/terminal.Mirror ──▶ 二分分屏树与浮动图层            │
└───────────────────────────────┬────────────────────────────────┘
                                │ 分帧二进制流 + JSON-RPC 2.0
          ┌─────────────────────┼─────────────────────┐
          ▼                     ▼                     ▼
   本地套接字 / TCP      OpenSSH Stdio 桥接       WebSocket (:7502)
          │             (ssh -T ... stdio)        (Bearer Token)
          ▼                     ▼                     ▼
   水杉终端应用           远程 CLI 与 GUI           远程客户端
   与 dr CLI               (MirrorConn)            (MirrorConn)
```

## 多传输协议栈

`pkg/client` 与 `pkg/server` 在四种传输协议上复用同一套线协议：

- **本地套接字**：同一台机器上应用与 `dr` CLI 的默认通道。服务端监听套接字文件 `%LocalAppData%\dr-terminal\server.sock`（可通过 `--socket` 或 `DR_SOCKET` 覆盖）。
- **TCP**：适合局域网、Tailscale 或 WireGuard 内网直连。
- **WebSocket（`ws://` / `wss://`）**：供远程客户端接入（应用启动的服务端默认监听 `7502` 端口），支持配对签发的单设备 Bearer Token 或静态令牌鉴权，也可穿透 HTTPS 反向代理。
- **SSH（`ssh://[user@]host[:port]`）**：通过系统 OpenSSH 客户端建立 stdio 桥接（`ssh -T [user@]host dr server stdio`），原生复用 `~/.ssh/config`、`ProxyJump`、`ssh-agent` 与硬件密钥，在同一条 SSH 连接上复用终端镜像、`dr cp` 文件传输与 `dr forward` 端口转发。

## 二分分屏树与浮动图层

`pkg/layout` 使用纯确定性数据结构管理窗口布局：

- **二分分屏树（Binary Split Tree）**：平铺窗口是一棵二叉树，内部节点记录切分轴（水平 / 垂直）与归一化比例 `(0.0, 1.0)`，叶子节点指向 `BlockID`。`split`、`move`、`swap`、`resize` 与 `close` 均以原子操作更新树结构，并在 O(N) 时间内计算每个窗格的矩形坐标。
- **浮动图层（Floating Layer）**：每个窗口独立维护一组相对坐标 `(x, y, width, height)` 的悬浮窗格列表，便于在平铺工作区上方呼出临时终端、Git TUI 或 Agent 监控窗。
- **缩放、焦点历史与关闭撤销**：窗格缩放（Zoom）作为窗口级覆盖标记存在，不改动底层分屏树；焦点切换记录在有界历史栈中支持 `dr focus --back`；已关闭窗格保留在撤销环中，可通过 `pane.undo_close` / `dr session undo-close` 恢复原布局。

## 纯 Go 零 cgo 设计

全仓强制 `CGO_ENABLED=0` 是水杉终端的核心工程约束：

- 编译 Windows x64 与 arm64 版本只需要 Go（`scripts/build.ps1` 或直接 `go build`），不涉及 C 编译器。
- 无需安装 C 工具链，也不必让它与 Go 工具链保持同步。
- Lua 5.1 解释器（`gopher-lua`）、WebSocket 传输、OpenSSH stdio 桥接、通过 NSGo 驱动的终端仿真以及 JSON-RPC 分帧协议均无需 cgo。
