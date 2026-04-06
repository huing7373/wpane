package main

import (
	"fmt"
	"os"
	"wpane/internal"
)

func cmdFind(args []string) {
	if len(args) < 1 {
		fmt.Fprintln(os.Stderr, "usage: wpane find <label>")
		os.Exit(1)
	}

	paneID, err := internal.FindLabel(args[0])
	if err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		os.Exit(1)
	}
	fmt.Println(paneID)
}
