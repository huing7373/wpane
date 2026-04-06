package main

import (
	"fmt"
	"os"
	"strconv"
	"wpane/internal"
)

func cmdRead(args []string) {
	if len(args) < 1 {
		fmt.Fprintln(os.Stderr, "usage: wpane read <target> [lines]")
		os.Exit(1)
	}

	target := args[0]
	lines := 50
	if len(args) >= 2 {
		n, err := strconv.Atoi(args[1])
		if err != nil || n <= 0 {
			fmt.Fprintf(os.Stderr, "error: invalid line count %q\n", args[1])
			os.Exit(1)
		}
		lines = n
	}

	paneID, err := internal.ResolveTarget(target)
	if err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		os.Exit(1)
	}

	startLine := fmt.Sprintf("-%d", lines)
	output, err := internal.Run("get-text", "--pane-id", paneID, "--start-line", startLine)
	if err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		os.Exit(1)
	}

	fmt.Print(output)

	if err := internal.MarkRead(paneID); err != nil {
		fmt.Fprintf(os.Stderr, "warning: could not set read guard: %v\n", err)
	}
}
