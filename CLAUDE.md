# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## Project

wpane is a Go CLI tool for cross-platform pane management and cross-pane AI agent communication, wrapping WezTerm's CLI. It enables agents to read, type, and send keys to any terminal pane.

## Build & Test

```bash
go build -o wpane .          # build
go test ./...                # run all tests
go test -v ./...             # verbose tests
go test -run TestName ./internal  # single test
go vet ./...                 # lint
```

Cross-compile: `GOOS=windows GOARCH=amd64 go build -o wpane.exe .`

## Architecture

Pure Go, zero external dependencies (stdlib only). ~1,000 lines total.

**Entry point**: `main.go` — switch-based command dispatcher, one `cmd<Name>` function per command.

**Command files** (root package): One file per command (`read.go`, `typecmd.go`, `keys.go`, `split.go`, `focus.go`, `close.go`, `list.go`, `layout.go`, `name.go`, `find.go`, `id.go`, `doctor.go`). Each parses its own args from `os.Args` and calls into `internal/`.

**`internal/` package**: Core logic with five files:
- `wezterm.go` — all WezTerm CLI subprocess calls (`wezterm cli list`, `wezterm cli get-text`, `wezterm cli send-text`, etc.)
- `labels.go` — pane label persistence in `~/.wpane/labels.json`
- `guard.go` — read-before-act safety enforcement via guard files in `~/.wpane/guards/`
- `target.go` — resolves targets (numeric pane ID or label string) to WezTerm pane IDs
- `keymap.go` — maps friendly key names (Enter, C-c, etc.) to WezTerm escape sequences

**Key design pattern**: Every write command (`type`, `keys`) requires a prior `read` on the same pane (enforced by guard files). Each write clears the guard, forcing another read before the next interaction.

**State directory**: `~/.wpane/` (overridable via `WPANE_HOME` env var) holds `labels.json` and `guards/` directory.
