# 水杉终端

<p align="center">
  <a href="README.md">English</a> |
  <strong>简体中文</strong>
</p>

水杉终端是一款 Windows 终端模拟器与常驻式终端复用器，使用 [NSGo](https://github.com/nsgo-dev/nsgo) 与 `libghostty-vt` 以纯 Go 构建。

## 亮点

- **为 Windows 11 打造**：Windows 11 风格的标题栏按钮（支持贴靠布局）、Mica 背景、输入法内联预编辑，打字时候选窗始终停在光标处。
- **会话常驻**：后台 `dr` 服务持有终端、会话、标签页、分屏、浮动窗格与回滚缓冲。关闭或重启窗口不会中断正在运行的 Shell、构建任务或 AI 编程 Agent。
- **PowerShell、cmd 与 POSIX Shell**：新窗格依次尝试 pwsh、Windows PowerShell、`%COMSPEC%`；Git Bash、WSL 或任意程序都可以在窗格中运行。`dr exec` 会按窗格所用 Shell 的语法在已有窗格中执行命令，并返回输出与退出码。
- **AI Agent 控制台**：
  - 支持 OSC 7501 程序状态（`working`、`blocked`、`error`、`done`、`idle`）、OSC 7577 恢复记录、OSC 99 / 9 / 777 通知与 OSC 26 进度。
  - 为 **Claude Code、Codex CLI 与 Gemini CLI** 提供 Hook 与实时状态（`dr agent hooks install all`）。
  - 先进先出的提示词队列（`dr send --submit`），在 Agent 工作中或等待审批时暂存后续提示词。
  - 多 Agent 收件箱（`dr agent message` / `dr agent inbox`）。
- **内置窗格**：浏览器、实时 Git Diff、Markdown 预览与文件查看窗格（`dr browser|diff|markdown|view`），点击终端中的链接也能打开。
- **工作区配方与配置导入**：保存并恢复窗格布局（`dr recipe save|open`），导入 Ghostty、Kitty 或 Alacritty 配置（`dr import ghostty`），用 `dr config doctor` 诊断。
- **Lua 5.1 配置**：沙箱化的 `init.lua`，支持模式化组合键与自定义动作（`dr.bind`、`dr.action`、`dr.mode`）。客户端可通过本地套接字、TCP、WebSocket 或 SSH 连接。

## 编译与运行

需要安装 [Go](https://go.dev/dl/)（版本见 `go.mod`），不需要 C 编译器。

```powershell
.\scripts\lcompile.ps1             # 检查、测试并编译
.\scripts\lcompile.ps1 -Run        # 检查、测试、编译，然后运行应用，关闭应用后脚本结束
.\scripts\lcompile.ps1 -SkipTests -Run --standalone   # 跳过检查与测试；开关之后的参数会传给应用
.\scripts\build.ps1                # 只检查、测试并编译（支持 -SkipTests、-Run）
```

编译结果位于 `apps\terminal\dist\DR Terminal-<版本>-windows_<架构>\`：`DR Terminal.exe`、应用用来启动后台服务的 `dr.exe` CLI，以及 `ghostty-vt.dll`。重新编译时会先停止从该目录启动的应用和 `dr` 服务。

也可以直接用 Go：

```powershell
go run ./apps/terminal --standalone    # 运行应用，不使用后台服务
go build -o dist\dr.exe ./cmd/dr       # 编译 CLI
```

`--standalone` 让应用独立运行，不连接也不启动后台服务；去掉它，应用会使用后台服务，没有时自动启动一个。

## CLI 速查

```powershell
# 会话、分屏与在窗格中执行命令
dr server start
dr new dev
dr split --split=right -- npm run dev
dr exec -- go test ./...                  # 在已有 Shell 窗格中执行并返回退出码
dr run --wait --keep-open -- go test ./... # 命令结束后保留窗格

# AI Agent、提示词队列与 Agent 间消息
dr agent hooks install all                # 接入 Claude Code、Codex CLI 与 Gemini CLI 的 Hook
dr send --submit "run the full test suite"
dr agent message --from reviewer "tests passed"

# 内置窗格、配方与配置迁移
dr browser http://127.0.0.1:4321
dr diff
dr markdown README.md
dr recipe save dev-stack
dr import ghostty --write
```

## 仓库结构

```
.
├── pkg/
│   ├── protocol/    # JSON-RPC 控制协议、二进制镜像/数据帧、数据模型
│   ├── layout/      # 分屏树与浮动窗格布局引擎
│   ├── osc/         # 流式 OSC 7501 / 7577 / 99 / 26 / 9 / 777 / 7 / 0 / 2 解析器
│   ├── shellint/    # zsh / bash / fish 的 Shell 集成（OSC 133 + OSC 7）
│   ├── sysinfo/     # Git 分支/脏状态与监听端口
│   ├── config/      # 沙箱化 Lua 5.1 init.lua 引擎、配方、配置导入
│   ├── server/      # 常驻服务端：终端、回滚快照、提示词队列
│   ├── client/      # 本地套接字 / TCP / WebSocket / SSH 客户端与 MirrorConn
│   └── cli/         # dr CLI、Shell 补全与 Agent Skill 指南
├── cmd/dr/          # dr：CLI 与无界面服务端
├── apps/terminal/   # NSGo 应用
├── scripts/           # build.ps1、lcompile.ps1（一键编译，-Run 运行）、common.ps1
└── docs/public/{en,zh}
```

## 来源

水杉终端源自 [nsgo-dev/weft-app](https://github.com/nsgo-dev/weft-app)（MIT 许可）的分叉，此后独立开发，只面向 Windows。对 NSGo 框架本身的修复提交到上游 [nsgo-dev/nsgo](https://github.com/nsgo-dev/nsgo)。

## 许可证

[MIT](LICENSE)
