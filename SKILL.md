# wpane

Cross-platform pane control and cross-pane agent communication for Wezterm. Use `wpane` for all cross-pane interactions on Windows, macOS, and Linux.

## Commands

| Command | Description | Example |
|---|---|---|
| `wpane list` | Show all panes with ID, label, size, title, cwd | `wpane list` |
| `wpane read <target> [lines]` | Read last N lines (default 50) | `wpane read codex 100` |
| `wpane type <target> <text>` | Type text without pressing Enter | `wpane type codex "hello"` |
| `wpane keys <target> <key>...` | Send special keys | `wpane keys codex Enter` |
| `wpane name <target> <label>` | Label a pane | `wpane name 3 codex` |
| `wpane find <label>` | Look up pane ID by label | `wpane find codex` |
| `wpane id` | Print this pane's ID | `wpane id` |
| `wpane split [--horizontal] [--name <label>]` | Split pane, optionally name it, print new pane ID | `wpane split --name worker` |
| `wpane focus <target>` | Focus a pane | `wpane focus codex` |
| `wpane close <target>` | Close a pane | `wpane close 3` |
| `wpane doctor` | Check environment (wezterm installed, running, etc.) | `wpane doctor` |

### Target Resolution

Targets can be:
- **Numeric**: Wezterm pane ID (e.g. `0`, `3`)
- **Label**: Any string set via `wpane name` — resolved automatically

### Available Keys

`Enter`, `Tab`, `Escape`, `Space`, `Backspace`, `Delete`, `Up`, `Down`, `Left`, `Right`, `C-a` through `C-z` (Ctrl combinations).

## Read Guard

The CLI enforces read-before-act. You cannot `type` or `keys` to a pane unless you have read it first.

1. `wpane read <target>` marks the pane as "read"
2. `wpane type/keys <target>` checks for that mark — errors if you haven't read
3. After a successful `type`/`keys`, the mark is cleared — you must read again before the next interaction

```
$ wpane type codex "hello"
error: must read the pane before interacting. Run: wpane read codex
```

## DO NOT WAIT OR POLL

Other panes may have agents that will reply to you. Do not sleep, poll, read the target pane in a loop, or wait for a response. Type your message, press Enter, and move on.

The ONLY time you read a target pane is:
- **Before** interacting with it (enforced by the read guard)
- **After typing** to verify your text landed before pressing Enter
- When interacting with a **non-agent pane** (plain shell, running process)

## Read-Act-Read Cycle

Every interaction follows **read -> act -> read -> act**. The CLI enforces this.

**Sending a command to another pane:**
```powershell
wpane read codex 20                    # 1. READ — satisfy read guard
wpane type codex "review src/auth.ts"  # 2. TYPE — type text, no Enter
wpane read codex 20                    # 3. READ — verify text landed
wpane keys codex Enter                 # 4. KEYS — submit
```

**Approving a prompt (non-agent pane):**
```powershell
wpane read worker 10                   # 1. READ — see the prompt
wpane type worker "y"                  # 2. TYPE
wpane read worker 10                   # 3. READ — verify
wpane keys worker Enter                # 4. KEYS — submit
wpane read worker 20                   # 5. READ — see the result
```

## Agent-to-Agent Workflow

```powershell
# 1. Label yourself
wpane name $(wpane id) claude

# 2. Discover other panes
wpane list

# 3. Send a message (read-act-read)
wpane read codex 20
wpane type codex "Please review the changes in src/auth.ts"
wpane read codex 20
wpane keys codex Enter
```

## Tips

- **Read guard is enforced** — you MUST read before every `type`/`keys`
- **Every action clears the read mark** — after `type`, read again before `keys`
- **Never wait or poll** — agent panes reply into YOUR pane
- **Label panes early** — easier than using numeric IDs
- **`read` defaults to 50 lines** — pass a higher number for more context
- **Non-agent panes** are the exception — you DO need to read them to see output
- Use `wpane doctor` to diagnose connection issues
