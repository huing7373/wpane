// main.go
package main

import (
	"fmt"
	"os"
)

const version = "0.1.0"

func main() {
	if len(os.Args) < 2 {
		printUsage()
		os.Exit(1)
	}

	switch os.Args[1] {
	case "list":
		cmdList(os.Args[2:])
	case "read":
		cmdRead(os.Args[2:])
	case "type":
		cmdType(os.Args[2:])
	case "keys":
		cmdKeys(os.Args[2:])
	case "name":
		cmdName(os.Args[2:])
	case "find":
		cmdFind(os.Args[2:])
	case "id":
		cmdID(os.Args[2:])
	case "split":
		cmdSplit(os.Args[2:])
	case "focus":
		cmdFocus(os.Args[2:])
	case "close":
		cmdClose(os.Args[2:])
	case "layout":
		cmdLayout(os.Args[2:])
	case "doctor":
		cmdDoctor(os.Args[2:])
	case "version":
		fmt.Println("wpane", version)
	case "help":
		printUsage()
	default:
		fmt.Fprintf(os.Stderr, "error: unknown command %q\n", os.Args[1])
		printUsage()
		os.Exit(1)
	}
}

func printUsage() {
	fmt.Println(`wpane — cross-platform pane management for AI agents (powered by wezterm)

Usage: wpane <command> [args]

Communication:
  read   <target> [lines]     Read pane output (default 50 lines)
  type   <target> <text>      Type text into a pane (no Enter)
  keys   <target> <key>...    Send special keys (Enter, Escape, C-c, etc.)

Management:
  list                        List all panes
  split  [--horizontal] [--name <label>]  Split current pane
  focus  <target>             Focus a pane
  close  <target>             Close a pane
  layout <tiled|horizontal|vertical>  Rearrange panes

Identity:
  name   <target> <label>     Label a pane
  find   <label>              Look up pane by label
  id                          Print current pane ID

Other:
  doctor                      Check environment
  version                     Print version
  help                        Show this help`)
}
