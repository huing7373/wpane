package main

import (
	"fmt"
	"os"
	"strings"
	"wpane/internal"
)

func cmdType(args []string) {
	if len(args) < 2 {
		fmt.Fprintln(os.Stderr, "usage: wpane type <target> <text>")
		os.Exit(1)
	}

	target := args[0]
	text := strings.Join(args[1:], " ")

	paneID, err := internal.ResolveTarget(target)
	if err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		os.Exit(1)
	}

	if err := internal.RequireGuard(paneID); err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		os.Exit(1)
	}

	if err := internal.SendBytes(paneID, []byte(text)); err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		os.Exit(1)
	}

	internal.ClearGuard(paneID)
}
