package main

import (
	"fmt"
	"os"
)

func cmdLayout(args []string) {
	if len(args) < 1 {
		fmt.Fprintln(os.Stderr, "usage: wpane layout <tiled|horizontal|vertical>")
		os.Exit(1)
	}

	layout := args[0]
	switch layout {
	case "tiled", "horizontal", "vertical":
		fmt.Fprintln(os.Stderr, "error: layout rearrangement is not supported by wezterm cli")
		fmt.Fprintln(os.Stderr, "hint: configure layouts in your wezterm.lua config file")
		os.Exit(1)
	default:
		fmt.Fprintf(os.Stderr, "error: unknown layout %q (options: tiled, horizontal, vertical)\n", layout)
		os.Exit(1)
	}
}
