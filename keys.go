package main

import (
	"fmt"
	"os"
	"wpane/internal"
)

func cmdKeys(args []string) {
	if len(args) < 2 {
		fmt.Fprintln(os.Stderr, "usage: wpane keys <target> <key>...")
		os.Exit(1)
	}

	target := args[0]
	keys := args[1:]

	paneID, err := internal.ResolveTarget(target)
	if err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		os.Exit(1)
	}

	if err := internal.RequireGuard(paneID); err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		os.Exit(1)
	}

	var buf []byte
	for _, key := range keys {
		buf = append(buf, []byte(internal.ResolveKey(key))...)
	}

	if err := internal.SendBytes(paneID, buf); err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		os.Exit(1)
	}

	internal.ClearGuard(paneID)
}
