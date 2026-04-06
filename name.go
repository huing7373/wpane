package main

import (
	"fmt"
	"os"
	"wpane/internal"
)

func cmdName(args []string) {
	if len(args) < 2 {
		fmt.Fprintln(os.Stderr, "usage: wpane name <target> <label>")
		os.Exit(1)
	}

	target := args[0]
	label := args[1]

	paneID, err := internal.ResolveTarget(target)
	if err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		os.Exit(1)
	}

	if err := internal.SetLabel(paneID, label); err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		os.Exit(1)
	}
}
