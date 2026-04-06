package main

import (
	"fmt"
	"os"
	"wpane/internal"
)

func cmdClose(args []string) {
	if len(args) < 1 {
		fmt.Fprintln(os.Stderr, "usage: wpane close <target>")
		os.Exit(1)
	}

	paneID, err := internal.ResolveTarget(args[0])
	if err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		os.Exit(1)
	}

	if _, err := internal.Run("kill-pane", "--pane-id", paneID); err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		os.Exit(1)
	}

	internal.RemoveLabel(paneID)
}
