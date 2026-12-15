---
title: Lua Configuration & Keymaps
description: Configure DR Terminal with Lua 5.1 in init.lua — live settings, chord keymaps, exclusive modes, Ghostty themes, and scripted custom actions.
---

DR Terminal embeds a sandboxed, pure-Go **Lua 5.1** scripting engine (`pkg/config`) for settings, keymaps, modal workflows, and custom actions. On startup (and whenever you run `dr config reload`), DR Terminal evaluates `%AppData%\dr-terminal\init.lua` and applies settings live in the GUI without restarting your sessions.

## Configuration Location

The default path is `%AppData%\dr-terminal\init.lua`. Set `DR_CONFIG` to use a different file.

Manage your configuration from the CLI:

- `dr config path` — print the active `init.lua` path.
- `dr config init [--force] [PATH]` — write a starter `init.lua` configuration file.
- `dr config get [KEY]` — inspect all evaluated Lua settings (or a single key).
- `dr config check [PATH]` (alias `validate`) — validate Lua syntax, key specs, and prefix conflicts without reloading.
- `dr config doctor` — audit `init.lua`, server health, automatic shell integration, and native agent hooks.
- `dr config reload` — hot-reload `init.lua` on the running DR Terminal server and GUI.

## Core Lua API

### `dr.setting(key, value)` (alias `dr.set`)

Configure appearance, terminal emulation, and pane UI behavior. Both `dr.setting(...)` and `dr.set(...)` are identical and applied live when `init.lua` loads or reloads:

```lua title="init.lua"
dr.setting("color_scheme", "dark")          -- "dark", "light", or "system"
dr.setting("dark_theme", "TokyoNight")
dr.setting("light_theme", "GitHub Light Default")
dr.setting("font_family", "JetBrains Mono")      -- English (Latin) text
dr.setting("cjk_font_family", "Microsoft YaHei") -- Chinese text the English font lacks
dr.setting("font_size", 13.5)               -- 9..32
dr.setting("cursor_style", "bar")           -- "block", "bar", or "underline"
dr.setting("cursor_blink", true)

-- Animated cursor & particle effects (as in Ndx / Neovide; Settings → Cursor)
dr.setting("cursor_animation", true)
dr.setting("cursor_animation_length", 0.15)    -- seconds
dr.setting("cursor_trail_size", 1.0)           -- 0..1
dr.setting("cursor_smooth_blink", false)
dr.setting("cursor_vfx_mode", "railgun")       -- "", railgun, torpedo, pixiedust, sonicboom, ripple, wireframe
dr.setting("cursor_vfx_opacity", 200)          -- 0..255
dr.setting("cursor_vfx_particle_lifetime", 0.5) -- seconds
dr.setting("cursor_vfx_particle_density", 0.7)
dr.setting("cursor_vfx_particle_speed", 10)
dr.setting("pane_headers", "auto")          -- "auto", "always", or "never"
dr.setting("scrollback_mb", 10)             -- 1..256

-- dr.set(...) is an alias for dr.setting(...)
dr.set("active_pane_border", true)
dr.set("inactive_pane_dimming", false)
dr.set("show_status_bar", true)

-- Quick Terminal, system tray icon & Remote Control Guard
dr.setting("quick_terminal_enabled", true)
dr.setting("quick_terminal_hotkey", "alt+grave") -- default: Alt+`
dr.setting("show_tray_icon", true)
dr.setting("allow_remote_control", true)         -- set false to block remote UI actions
```

Other supported live GUI settings include `theme` (sets both dark and light themes), `tint_with_theme`, `language`, `minimum_contrast`, `option_as_meta`, `allow_clipboard_read`, `allow_clipboard_write`, `no_link_highlight`, `pane_padding_x`, `pane_padding_y`, `transparent`, `autobalance_splits`, `show_tab_activity`, and `show_system_notifications`.

### Quick Terminal, System Tray Icon & Remote Control Guard

- **`quick_terminal_enabled`** (`false` by default) & **`quick_terminal_hotkey`** (`"alt+grave"` by default): Enables a top-docked drop-down Quick Terminal panel that hides on blur and toggles globally from any application via the configured hotkey (or `client.quick_terminal.toggle`).
- **`show_tray_icon`** (`false` by default): Displays a system tray icon showing live agent alert counts (`DR Terminal (N!)` when panes are blocked, `DR Terminal (N)` when working) with quick actions to toggle Quick Terminal, jump to the next unread agent, open a new window, or open Settings.
- **`allow_remote_control`** (`true` by default): Acts as a **Remote Control Guard** for incoming remote UI commands (`client.perform`). When set to `false` (via `init.lua` or **Settings → Interface → Allow Remote UI Control**), remote CLI/client UI actions targeting that window are blocked and surfaced as a notice.

### `dr.bind(keySpec, actionName, args?)` & `dr.unbind(keySpec)`

Register or remove keybindings in the keymap. A `keySpec` can be a single keystroke (`mod+d`, `shift+mod+z`), a multi-step chord joined with `>` (`ctrl+a>|`, `ctrl+a>-`), or a mode-scoped binding prefixed with `mode/` (`repeat/h`). The `mod` modifier resolves to `ctrl`.

```lua title="init.lua"
-- Split panes using a tmux-style ctrl+a prefix chord
dr.bind("ctrl+a>|", "pane.split", { direction = "right" })
dr.bind("ctrl+a>-", "pane.split", { direction = "below" })
dr.bind("ctrl+a>z", "pane.zoom")
dr.bind("ctrl+a>x", "pane.close")

-- Directional focus navigation
dr.bind("ctrl+a>h", "pane.focus", { direction = "left" })
dr.bind("ctrl+a>j", "pane.focus", { direction = "down" })
dr.bind("ctrl+a>k", "pane.focus", { direction = "up" })
dr.bind("ctrl+a>l", "pane.focus", { direction = "right" })

-- Built-in utility bindings
dr.bind("shift+mod+t", "pane.undo_close")
dr.bind("ctrl+a>s",    "pane.swap_next")

-- Remove a built-in binding you do not want
dr.unbind("shift+mod+w")
```

:::tip[Inspecting Resolved Keymaps]
Run `dr keymap` (or `dr keymap --mode repeat`) to inspect every active binding, mode, config generation, and SHA-256 hash loaded from `init.lua`. Run `dr actions` to list available action names.
:::

### `dr.mode(name, opts?)`

Declare a named keymap mode and bind keys inside it using `mode/key` notation. Setting `exclusive = true` isolates input inside the mode so unbound keys are not forwarded to the active PTY until `client.mode.exit` runs. You can also pass `blocked = { ... }` to suppress specific strokes inside a non-exclusive mode.

```lua title="init.lua"
-- Declare an exclusive resize mode
dr.mode("repeat", { exclusive = true })

-- Enter the mode with ctrl+a>r
dr.bind("ctrl+a>r", "client.mode.enter", { name = "repeat" })

-- Mode-scoped bindings use "mode/key" syntax
dr.bind("repeat/h",      "pane.resize", { direction = "left", amount = 5 })
dr.bind("repeat/j",      "pane.resize", { direction = "down", amount = 5 })
dr.bind("repeat/k",      "pane.resize", { direction = "up", amount = 5 })
dr.bind("repeat/l",      "pane.resize", { direction = "right", amount = 5 })
dr.bind("repeat/escape", "client.mode.exit")
dr.bind("repeat/enter",  "client.mode.exit")
```

### `dr.action(specTable)`

Register custom Lua actions that appear in the GUI Command Palette under the **Lua** group and can be bound with `dr.bind(...)` or invoked via `dr do <name>`. Inside `run(ctx, args)`:

- `ctx` provides `session_id`, `tab_id`, `pane_id`, `mode`, and `client_id`.
- `dr.call(method, params?)` synchronously invokes any server JSON-RPC method and returns the decoded Lua table.
- `dr.client.queue(actionName, args?)` enqueues ordered client/server actions without blocking the Lua script.

```lua title="init.lua"
dr.action({
  name = "workspace.dev",
  title = "Open Dev Split",
  description = "Open a side-by-side split pane to the right",
  run = function(ctx)
    dr.client.queue("pane.split", { direction = "right" })
  end,
})

dr.action({
  name = "goto_session",
  title = "Go to Session by Index",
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

## Ghostty Theme Compatibility

DR Terminal ships with built-in Ghostty color themes and natively parses Ghostty theme files (`background`, `foreground`, `cursor-color`, `selection-background`, and `palette = 0=#...` through `15=#...`):

```lua title="init.lua"
-- Follow the Windows light/dark setting and pick separate dark and light Ghostty themes
dr.setting("color_scheme", "system")
dr.setting("dark_theme", "TokyoNight Storm")
dr.setting("light_theme", "Catppuccin Latte")

-- Or set a single theme for both modes
dr.setting("theme", "Catppuccin Mocha")
```

## Importing Ghostty, Kitty & Alacritty Settings

Migrate your existing terminal setup in one command without rewriting settings by hand:

By default, `dr import` reads each app's config from `%USERPROFILE%\.config\` (or `%XDG_CONFIG_HOME%` when set): `ghostty\config`, `kitty\kitty.conf`, and `alacritty\alacritty.toml`. Pass `--path` to read a file from anywhere else.

```powershell
# Preview the generated Lua snippet from %USERPROFILE%\.config\ghostty\config
dr import ghostty

# Append imported settings directly into %AppData%\dr-terminal\init.lua
dr import ghostty --apply
dr import kitty --path C:\path\to\kitty.conf --apply
dr import alacritty --path "$env:APPDATA\alacritty\alacritty.toml" --apply
```

In the app, you can also click **Import Ghostty Config** under **Settings → Interface** (`Import ~/.config/ghostty/config`) to apply your Ghostty font, theme, cursor, opacity, `option_as_meta`, scrollback, padding, and clipboard settings live.

## Workspace Recipes & Scrollback Snapshot Recovery

### Workspace Recipes

Save any session's multi-tab and split-pane layout (including terminal commands, working directories, and built-in Browser, Diff, Markdown, or File panes) as a reusable JSON recipe named `<name>.json` in the `recipes` folder of the server's state directory (`%LocalAppData%\dr-terminal\recipes\` for the default server). Three starter recipes ship out of the box:

- **`agent-dev`** — Coding agent pane on the left, dev server top-right, tests bottom-right.
- **`agent-review`** — Shell pane on the left alongside a live Git Diff viewer on the right.
- **`web-preview`** — Dev terminal on the left with a built-in localhost Browser split on the right.

```powershell
dr recipe list
dr recipe open agent-dev --dir C:\src\project
dr recipe save backend-dev --description "API, worker, and git diff"
dr recipe delete backend-dev
```

Recipes can also be opened and saved directly from the GUI Command Palette (`client.recipe.open` / `client.recipe.save`).

### Scrollback Snapshot Recovery

When the DR Terminal server persists workspace snapshots across restarts, each terminal pane stores its split tree position, working directory, launch command, and up to 150 lines (24 KB) of recent scrollback. On restart, DR Terminal restores the layout and feeds the previous scrollback transcript dimmed above a `--- restored session ---` divider so you keep context immediately.

## Built-In Workspace Panes & Live Sidebar Context

DR Terminal extends split panes and the sidebar beyond plain shells:

- **Built-In Non-Terminal Split Panes**: Open a native WebView **Browser** (`dr browser open <url>`), live **Git Diff** viewer (`dr diff [--staged|--branch]` with Unstaged / Staged / Last Commit tabs and copy/refresh controls), **Markdown** preview (`dr markdown <file>`), or numbered **File Viewer** (`dr view <file>`) directly inside any split tree.
- **Live Sidebar Git & Listening Ports**: Each sidebar tab displays the active pane's live Git branch and dirty indicator (`*`), while the sidebar **PORTS** section surfaces local listening ports as clickable chips (`:3000`, `:5173`, etc.) that open a built-in WebView Browser split for `http://127.0.0.1:<port>`.
- **Drag-and-Drop Reordering**: Drag sessions vertically in the sidebar or tabs horizontally in the tab bar (and vertically in the sidebar tree) to reorder your workspace without disturbing running processes.

## Validating & Reloading Safely

Generate, inspect, validate, audit, and hot-reload your configuration without restarting running terminals:

```powershell
# Generate a starter %AppData%\dr-terminal\init.lua
dr config init

# Inspect evaluated settings
dr config get
dr config get dark_theme

# Audit config, server status, shell integration, and agent hooks
dr config doctor

# Validate syntax, key specs, and prefix conflicts, then reload live
dr config check && dr config reload
```

If `init.lua` contains a syntax or evaluation error, DR Terminal keeps the previous valid configuration active and reports the error location. Lua execution runs in a sandboxed VM (no file I/O or `os.execute`) with a 5-second timeout.
