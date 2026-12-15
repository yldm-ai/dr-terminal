---
title: Lua 配置与快捷键
description: 使用 Lua 5.1 编写 init.lua——配置实时生效选项、和弦快捷键、独占模式、Ghostty 主题与自定义脚本动作。
---

水杉终端内置沙箱化、纯 Go 实现的 **Lua 5.1** 配置与动作脚本引擎（`pkg/config`）。启动时以及执行 `dr config reload` 时，水杉终端会加载并求值 `%AppData%\dr-terminal\init.lua`，并在不中断现有会话的前提下将配置实时应用到 GUI。

## 配置文件路径

默认路径为 `%AppData%\dr-terminal\init.lua`。设置 `DR_CONFIG` 可改用其他文件。

常用配置管理命令：

- `dr config path` — 打印当前生效的 `init.lua` 路径。
- `dr config init [--force] [PATH]` — 生成一份开箱即用的 `init.lua` 模板。
- `dr config get [KEY]` — 查看全部（或单个键）求值后的 Lua 设置项。
- `dr config check [PATH]`（别名 `validate`）— 校验语法、按键格式与前缀冲突，不影响当前配置。
- `dr config doctor` — 一站式检查 `init.lua`、服务端运行状态、自动 Shell 集成与原生 Agent Hook。
- `dr config reload` — 向运行中的水杉终端服务端与 GUI 热重载 `init.lua`。

## 核心 Lua API

### `dr.setting(key, value)`（别名 `dr.set`）

配置外观、终端仿真与窗格界面行为。`dr.setting(...)` 与别名 `dr.set(...)` 行为完全一致，加载或重载后直接在 GUI 实时生效：

```lua title="init.lua"
dr.setting("color_scheme", "dark")          -- "dark"、"light" 或 "system"
dr.setting("dark_theme", "TokyoNight")
dr.setting("light_theme", "GitHub Light Default")
dr.setting("font_family", "JetBrains Mono")      -- 英文字体
dr.setting("cjk_font_family", "Microsoft YaHei") -- 中文字体（英文字体缺少的字符）
dr.setting("font_size", 13.5)               -- 9..32
dr.setting("cursor_style", "bar")           -- "block"、"bar" 或 "underline"
dr.setting("cursor_blink", true)

-- 光标动画与粒子效果（与 Ndx / Neovide 一致；设置 → 光标）
dr.setting("cursor_animation", true)
dr.setting("cursor_animation_length", 0.15)    -- 秒
dr.setting("cursor_trail_size", 1.0)           -- 0..1
dr.setting("cursor_smooth_blink", false)
dr.setting("cursor_vfx_mode", "railgun")       -- ""、railgun、torpedo、pixiedust、sonicboom、ripple、wireframe
dr.setting("cursor_vfx_opacity", 200)          -- 0..255
dr.setting("cursor_vfx_particle_lifetime", 0.5) -- 秒
dr.setting("cursor_vfx_particle_density", 0.7)
dr.setting("cursor_vfx_particle_speed", 10)
dr.setting("pane_headers", "auto")          -- "auto"、"always" 或 "never"
dr.setting("scrollback_mb", 10)             -- 1..256

-- dr.set(...) 与 dr.setting(...) 等价
dr.set("active_pane_border", true)
dr.set("inactive_pane_dimming", false)
dr.set("show_status_bar", true)

-- Quick Terminal、系统托盘图标与远程控制守卫
dr.setting("quick_terminal_enabled", true)
dr.setting("quick_terminal_hotkey", "alt+grave") -- 默认：Alt+`
dr.setting("show_tray_icon", true)
dr.setting("allow_remote_control", true)         -- 设为 false 可阻止远程 UI 控制动作
```

其他支持实时应用的 GUI 设置键包括：`theme`（同时设置深/浅主题）、`tint_with_theme`、`language`、`minimum_contrast`、`option_as_meta`、`allow_clipboard_read`、`allow_clipboard_write`、`no_link_highlight`、`pane_padding_x`、`pane_padding_y`、`transparent`、`autobalance_splits`、`show_tab_activity` 与 `show_system_notifications`。

### Quick Terminal、系统托盘图标与远程控制守卫

- **`quick_terminal_enabled`**（默认 `false`）与 **`quick_terminal_hotkey`**（默认 `"alt+grave"`）：启用顶部停靠下拉式 Quick Terminal 面板（失焦自动隐藏），在任意应用中按下全局快捷键（或触发 `client.quick_terminal.toggle`）即可呼出或收起。
- **`show_tray_icon`**（默认 `false`）：在系统托盘显示图标并实时呈现 Agent 状态计数（存在阻塞审批时显示 `水杉终端 (N!)`，运行中显示 `水杉终端 (N)`），菜单内支持快速切换 Quick Terminal、跳转下一个未读 Agent、新建窗口与打开设置。
- **`allow_remote_control`**（默认 `true`）：作为 **远程控制守卫（Remote Control Guard）** 控制是否允许外部向本客户端派发远程 UI 动作（`client.perform`）。通过 `init.lua` 或 **设置 → 界面 → Allow Remote UI Control** 关闭后，远程 UI 控制请求会被拦截并弹出提示。

### `dr.bind(keySpec, actionName, args?)` 与 `dr.unbind(keySpec)`

注册或移除快捷键。`keySpec` 支持单步按键（如 `mod+d`、`shift+mod+z`）、用 `>` 拼接的多步和弦（如 `ctrl+a>|`、`ctrl+a>-`），以及带 `模式名/` 前缀的模式内绑定（如 `repeat/h`）。`mod` 修饰键解析为 `ctrl`。

```lua title="init.lua"
-- tmux 风格的 ctrl+a 前缀和弦分屏
dr.bind("ctrl+a>|", "pane.split", { direction = "right" })
dr.bind("ctrl+a>-", "pane.split", { direction = "below" })
dr.bind("ctrl+a>z", "pane.zoom")
dr.bind("ctrl+a>x", "pane.close")

-- 方向焦点切换
dr.bind("ctrl+a>h", "pane.focus", { direction = "left" })
dr.bind("ctrl+a>j", "pane.focus", { direction = "down" })
dr.bind("ctrl+a>k", "pane.focus", { direction = "up" })
dr.bind("ctrl+a>l", "pane.focus", { direction = "right" })

-- 常用内置动作绑定
dr.bind("shift+mod+t", "pane.undo_close")
dr.bind("ctrl+a>s",    "pane.swap_next")

-- 移除不需要的默认快捷键
dr.unbind("shift+mod+w")
```

:::tip[查看生效键位与可用动作]
运行 `dr keymap`（或 `dr keymap --mode repeat`）可查看从 `init.lua` 加载的全部快捷键、模式、配置代数与 SHA-256 哈希；运行 `dr actions` 可列出所有可用动作名。
:::

### `dr.mode(name, opts?)`

声明命名键盘模式，并用 `mode/key` 语法为该模式添加按键绑定。设置 `exclusive = true` 时，该模式下未绑定的按键不会透传给底层 PTY，直到触发 `client.mode.exit` 退出。非独占模式下还可通过 `blocked = { ... }` 屏蔽指定按键。

```lua title="init.lua"
-- 声明独占的 repeat 调整模式
dr.mode("repeat", { exclusive = true })

-- 按 ctrl+a>r 进入 repeat 模式
dr.bind("ctrl+a>r", "client.mode.enter", { name = "repeat" })

-- 使用 "模式名/按键" 注册模式内快捷键
dr.bind("repeat/h",      "pane.resize", { direction = "left", amount = 5 })
dr.bind("repeat/j",      "pane.resize", { direction = "down", amount = 5 })
dr.bind("repeat/k",      "pane.resize", { direction = "up", amount = 5 })
dr.bind("repeat/l",      "pane.resize", { direction = "right", amount = 5 })
dr.bind("repeat/escape", "client.mode.exit")
dr.bind("repeat/enter",  "client.mode.exit")
```

### `dr.action(specTable)`

注册自定义 Lua 动作。注册后的动作会自动出现在 GUI 命令面板的 **Lua** 分组中，也可通过 `dr.bind(...)` 绑定快捷键或使用 `dr do <name>` 触发。在 `run(ctx, args)` 回调内：

- `ctx` 包含当前上下文字段：`session_id`、`tab_id`、`pane_id`、`mode` 与 `client_id`。
- `dr.call(method, params?)` 同步调用任意服务端 JSON-RPC 方法并返回解码后的 Lua 表。
- `dr.client.queue(actionName, args?)` 向客户端追加有序动作队列，不阻塞脚本执行。

```lua title="init.lua"
dr.action({
  name = "workspace.dev",
  title = "打开开发分屏",
  description = "在右侧打开并排分屏",
  run = function(ctx)
    dr.client.queue("pane.split", { direction = "right" })
  end,
})

dr.action({
  name = "goto_session",
  title = "按序号切换会话",
  category = "Session",
  args = { index = "integer" },
  run = function(ctx, args)
    local res = dr.call("session.list")
    local target = res and res.sessions and res.sessions[args.index]
    if target then
      dr.client.queue("session.select", { session_id = target.session_id })
    end
  end,
})

dr.bind("ctrl+a>v", "workspace.dev")
```

## Ghostty 主题兼容

水杉终端内置精选 Ghostty 配色主题，并原生解析 Ghostty 主题文件（支持 `background`、`foreground`、`cursor-color`、`selection-background` 与 `palette = 0=#...` 至 `15=#...`）：

```lua title="init.lua"
-- 跟随 Windows 深浅色设置自动切换不同的 Ghostty 主题
dr.setting("color_scheme", "system")
dr.setting("dark_theme", "TokyoNight Storm")
dr.setting("light_theme", "Catppuccin Latte")

-- 或统一为深色与浅色模式设置同一主题
dr.setting("theme", "Catppuccin Mocha")
```

## 导入 Ghostty、Kitty 与 Alacritty 配置

无需手动重写配置，一条命令即可将现有终端设置迁移为水杉终端 Lua 配置：

`dr import` 默认从 `%USERPROFILE%\.config\`（设置了 `%XDG_CONFIG_HOME%` 时从该目录）读取各应用的配置：`ghostty\config`、`kitty\kitty.conf` 与 `alacritty\alacritty.toml`。配置文件在其他位置时用 `--path` 指定。

```powershell
# 预览从 %USERPROFILE%\.config\ghostty\config 转换出的 Lua 配置片段
dr import ghostty

# 直接追加写入 %AppData%\dr-terminal\init.lua
dr import ghostty --apply
dr import kitty --path C:\path\to\kitty.conf --apply
dr import alacritty --path "$env:APPDATA\alacritty\alacritty.toml" --apply
```

在应用中也可以前往 **设置 → 界面 → Import Ghostty Config**（点击 `Import ~/.config/ghostty/config`），将 Ghostty 的字体、主题、光标样式、透明度、`option_as_meta`、回滚大小、内边距与剪贴板设置实时导入到当前界面。

## 工作区模板与回滚快照恢复

### 工作区模板（Workspace Recipes）

将任意会话的多标签页与分屏树布局（含终端命令、工作目录以及内置 Browser、Diff、Markdown、File 窗格）保存为可复用的 JSON 模板 `<name>.json`，存放在服务端状态目录下的 `recipes` 文件夹中（默认服务端为 `%LocalAppData%\dr-terminal\recipes\`）。内置三套开箱即用模板：

- **`agent-dev`** — 左侧运行编程 Agent，右上角运行开发服务器，右下角运行测试。
- **`agent-review`** — 左侧 Shell 终端，右侧并排打开实时 Git Diff 视图。
- **`web-preview`** — 左侧开发终端，右侧打开内置 localhost 浏览器分屏。

```powershell
dr recipe list
dr recipe open agent-dev --dir C:\src\project
dr recipe save backend-dev --description "API, worker, and git diff"
dr recipe delete backend-dev
```

在 GUI 命令面板中也可直接打开或保存模板（`client.recipe.open` / `client.recipe.save`）。

### 回滚快照恢复（Scrollback Snapshot Recovery）

水杉终端服务端持久化工作区快照时，会为每个终端窗格保存分屏树结构、工作目录、启动命令以及最近最多 150 行（24 KB）的回滚输出。服务端重启恢复后，水杉终端会自动重建分屏布局并将历史输出以暗化样式回放至 `--- restored session ---` 分隔线之前，避免上下文丢失。

## 内置工作区窗格与实时侧边栏信息

水杉终端将分屏树与侧边栏能力延伸到纯终端之外：

- **内置非终端分屏窗格**：在任意分屏树中直接打开原生 WebView **浏览器**（`dr browser open <url>`）、实时 **Git Diff** 查看器（`dr diff [--staged|--branch]`，支持 Unstaged / Staged / Last Commit 切换与复制/刷新）、**Markdown 预览**（`dr markdown <file>`）以及带行号的 **只读文件查看器**（`dr view <file>`）。
- **侧边栏实时 Git 与监听端口**：侧边栏每个标签页自动展示当前聚焦窗格的 Git 分支名与脏工作区标记（`*`）；侧边栏 **PORTS** 区域实时列出本机监听端口筹码（如 `:3000`、`:5173`），点击即可在内置 WebView 浏览器分屏中打开对应 `http://127.0.0.1:<port>`。
- **拖拽重排会话与标签页**：在侧边栏纵向拖拽会话或标签页、在顶部标签栏横向拖拽标签页，即可在不中断进程的前提下调整工作区顺序。

## 校验与安全热重载

无需重启终端会话即可生成、查看、体检、校验并热重载配置：

```powershell
# 生成默认配置模板 %AppData%\dr-terminal\init.lua
dr config init

# 查看生效设置
dr config get
dr config get dark_theme

# 体检配置、服务端状态、Shell 集成与 Agent Hook
dr config doctor

# 校验语法、按键格式与前缀冲突后热重载
dr config check && dr config reload
```

若 `init.lua` 存在语法或运行期错误，水杉终端会保留上一份有效配置并报错定位。Lua 配置在沙箱 VM 中执行（禁用文件读写与 `os.execute`），默认求值超时 5 秒。
