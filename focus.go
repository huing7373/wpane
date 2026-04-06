package main

import (
	"fmt"
	"os"
	"wpane/internal"
)

func cmdFocus(args []string) {
	if len(args) < 1 {
		fmt.Fprintln(os.Stderr, "usage: wpane focus <target>")
		os.Exit(1)
	}

	paneID, err := internal.ResolveTarget(args[0])
	if err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		os.Exit(1)
	}

	if _, err := internal.Run("activate-pane", "--pane-id", paneID); err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		os.Exit(1)
	}
}
