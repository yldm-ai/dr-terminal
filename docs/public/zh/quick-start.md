---
title: 快速开始
description: 在 Windows 上编译水杉终端、启动持久化服务端守护进程、运行原生 GUI 应用并创建你的第一个复用会话。
---

几分钟内即可在 Windows（x64 或 arm64）上运行水杉终端。

## 环境要求

- x64 或 arm64 的 **Windows**
- **[Go](https://go.dev/dl/)**（版本见 `go.mod`）。水杉终端为纯 Go 实现，无需 C 编译器或 `CGO_ENABLED=1`。

## 编译应用与 CLI

克隆仓库并用构建脚本编译：

```powershell
git clone https://github.com/yldm-ai/dr-terminal.git
cd dr-terminal

.\scripts\trun.ps1                 # 检查、测试、编译，然后运行应用，关闭应用后脚本结束
.\scripts\trun.ps1 -SkipTests      # 跳过检查与测试，直接编译运行
.\scripts\build.ps1                # 检查、测试并编译到 apps\terminal\dist\（支持 -SkipTests、-Run）
```

也可以直接用 Go 编译 CLI：

```powershell
go build -o dist\dr.exe ./cmd/dr
```

把 `dist` 加入 `PATH`（或将 `dr.exe` 复制到 `PATH` 中的目录），然后验证：

```powershell
dr version
```

## 启动持久化服务端

在后台启动本地水杉终端守护进程。服务端默认监听用户级本地套接字 `%LocalAppData%\dr-terminal\server.sock`，同时支持开启 TCP 或 WebSocket 端口：

```powershell
# 后台启动本地服务端
dr server start

# 查看运行状态、PID 与套接字路径
dr server status
```

:::note[隔离实例与自定义套接字]
在开发或运行测试时，请使用 `--socket C:\path\to\dr.sock` 或设置 `DR_SOCKET` 环境变量，避免与个人日常会话冲突。
:::

### 开启 WebSocket 或通过 SSH 远程接入

如需让远程客户端通过 WebSocket 接入（由应用启动的服务端默认监听 **`7502`** 端口）：

```powershell
# 前台运行无头服务端，同时监听本地套接字与 WebSocket（端口 7502）
dr server run --socket "$env:LOCALAPPDATA\dr-terminal\server.sock" --ws 0.0.0.0:7502
```

访问其他机器上的水杉终端服务端时无需暴露额外端口——`dr --server ssh://user@hostname`（或设置 `DR_SERVER=ssh://user@hostname`）会调用本机 OpenSSH 客户端通过 `ssh -T user@hostname dr server stdio` 桥接流量。

## 创建第一个会话

使用 CLI 创建会话、分屏并查看当前状态：

```powershell
# 在当前目录创建名为 dev 的会话
dr new --name dev --cwd .

# 向右分屏创建一个新窗格
dr split --split=right

# 列出所有会话
dr ls
```

新窗格优先启动 `pwsh.exe`（已安装时），否则依次回退到 `powershell.exe`、`%COMSPEC%` 与 `cmd.exe`。如需运行 Git Bash、WSL 或其他程序，把它作为窗格命令传入即可（例如 `dr split --split=right -- wsl.exe`）。

## 启动原生 GUI 应用

从 `apps/terminal` 运行 NSGo 应用。应用会自动启动或附着到本地水杉终端服务端：

```powershell
# 运行应用（启动或附着到后台服务端）
go run ./apps/terminal

# 独立运行应用，不连接也不启动服务端
go run ./apps/terminal --standalone
```

也可以直接运行编译好的 `dist\dr-terminal.exe`。

## Shell 补全与 Agent Hook

`dr completion` 可生成 `bash`、`zsh` 与 `fish` 的补全脚本，可在 Git Bash 或 WSL 中使用。也可以按需安装 Claude Code / Codex / Gemini CLI 原生状态 Hook：

```bash
# 在 Git Bash 或 WSL 中为当前 Shell 启用 bash 补全
source <(dr completion bash)

# 可选：一键安装 AI 编程 Agent 原生状态 Hook
dr agent hooks install all
```

## 初始化 Lua 配置

生成 `%AppData%\dr-terminal\init.lua`（或通过 `DR_CONFIG` 指定路径）配置 Ghostty 配色主题、字体与和弦快捷键，并执行校验：

```powershell
dr config init
dr config check
```

更多关于 `dr.setting`、`dr.bind`、`dr.mode` 与 `dr.action` 的说明请参见[Lua 配置与快捷键](config/)。
