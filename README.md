[English](README.md) | [中文](README_CN.md)

# wpane

Cross-platform pane management and cross-pane communication for AI agents, powered by [WezTerm](https://wezfurlong.org/wezterm/).

> **This project is 100% developed by Claude.** From architecture design to every line of code, all built by Claude Code. You can fork this repo and let your own Claude continue developing on top of it, or simply give Claude the [SKILL.md](SKILL.md) and let it rebuild the whole thing from scratch to fit your needs.

- **For you** — split, focus, close, and label panes from the command line
- **For agents** — `wpane` lets any agent read, type, and send keys to any pane
- **Agent-to-agent** — Claude Code can prompt Codex in the next pane, and Codex replies back. Any agent that can run a command can participate.

```powershell
wpane read codex 20              # read the pane
wpane type codex "review src/auth.ts"  # type into it
wpane read codex 20              # verify text landed
wpane keys codex Enter           # press enter
```

## Install

### Prerequisites

- [WezTerm](https://wezfurlong.org/wezterm/install/windows.html) installed and running
- [Go](https://go.dev/dl/) 1.21+ (for building from source)

### Build from source

```bash
git clone https://github.com/user/wpane.git
cd wpane
go build -o wpane .
```

Add the output directory to your PATH, or move the binary to a directory already in PATH.

### Cross-compile

```bash
GOOS=windows GOARCH=amd64 go build -o wpane.exe .
GOOS=darwin  GOARCH=arm64 go build -o wpane .
GOOS=linux   GOARCH=amd64 go build -o wpane .
```

## Quick Start

1. Open WezTerm
2. Run `wpane doctor` to verify the environment
3. Run `wpane split` to create a new pane
4. Label it: `wpane name 1 worker`
5. Interact:

```powershell
wpane read worker 20
wpane type worker "echo hello world"
wpane read worker 20
wpane keys worker Enter
```

## Commands

### Communication

| Command | Description |
|---|---|
| `wpane read <target> [lines]` | Read pane output (default 50 lines) |
| `wpane type <target> <text>` | Type text into a pane (no Enter) |
| `wpane keys <target> <key>...` | Send special keys (Enter, Escape, C-c, etc.) |

### Management

| Command | Description |
|---|---|
| `wpane list` | List all panes with ID, label, size, title, cwd |
| `wpane split [--horizontal] [--name <label>]` | Split current pane, optionally name it, print new pane ID |
| `wpane focus <target>` | Focus a pane |
| `wpane close <target>` | Close a pane |

### Identity

| Command | Description |
|---|---|
| `wpane name <target> <label>` | Label a pane |
| `wpane find <label>` | Look up pane ID by label |
| `wpane id` | Print current pane's ID |

### Other

| Command | Description |
|---|---|
| `wpane doctor` | Check environment |
| `wpane version` | Print version |
| `wpane help` | Show help |

## Target Resolution

Targets can be:
- **Numeric** — WezTerm pane ID (e.g. `0`, `3`), used directly
- **Label** — any string set via `wpane name`, resolved automatically

```powershell
wpane name 3 codex       # label pane 3 as "codex"
wpane read codex 20      # now use the label instead of the ID
```

## Read Guard

wpane enforces a **read-before-act** safety protocol. You cannot type or send keys to a pane unless you have read it first. Each write clears the guard, requiring another read before the next interaction.

```
$ wpane type 1 "hello"
error: must read the pane before interacting. Run: wpane read 1
```

This prevents agents from blindly sending input without knowing the current state of a pane.

### Read-Act-Read Cycle

Every interaction follows this pattern:

```powershell
wpane read codex 20                    # 1. read — satisfy guard
wpane type codex "review src/auth.ts"  # 2. type — guard cleared after this
wpane read codex 20                    # 3. read — satisfy guard again
wpane keys codex Enter                 # 4. keys — submit
```

## Available Keys

| Key | Description |
|---|---|
| `Enter` | Return / submit |
| `Tab` | Tab |
| `Escape` | Escape |
| `Space` | Space |
| `Backspace` | Backspace |
| `Delete` | Delete |
| `Up` `Down` `Left` `Right` | Arrow keys |
| `C-a` through `C-z` | Ctrl combinations (e.g. `C-c` for Ctrl+C) |

Anything not in the table is sent as literal text.

## Agent-to-Agent Workflow

```powershell
# 1. Label yourself
wpane name $(wpane id) claude

# 2. Discover other panes
wpane list

# 3. Send a command to another agent (read-act-read)
wpane read codex 20
wpane type codex "Please review the changes in src/auth.ts"
wpane read codex 20
wpane keys codex Enter
```

## Architecture

wpane is a thin wrapper over `wezterm cli`. Each command maps to one or a few WezTerm CLI calls, plus two self-managed systems:

- **Labels** — pane name-to-ID mapping stored in `~/.wpane/labels.json`
- **Read Guard** — safety state tracked via files in `~/.wpane/guards/`

No direct communication with WezTerm internals. All interaction goes through the public `wezterm cli` interface.

## Requirements

- [WezTerm](https://wezfurlong.org/wezterm/) (any recent version)
- Windows, macOS, or Linux

## License

MIT
