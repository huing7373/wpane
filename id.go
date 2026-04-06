package main

import (
	"fmt"
	"os"
)

func cmdID(args []string) {
	pane := os.Getenv("WEZTERM_PANE")
	if pane == "" {
		fmt.Fprintln(os.Stderr, "error: not running inside a wezterm pane (WEZTERM_PANE not set)")
		os.Exit(1)
	}
	fmt.Println(pane)
}
