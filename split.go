package main

import (
	"fmt"
	"os"
	"strings"
	"wpane/internal"
)

func cmdSplit(args []string) {
	splitArgs := []string{"split-pane"}
	for _, a := range args {
		if a == "--horizontal" {
			splitArgs = append(splitArgs, "--horizontal")
		}
	}

	output, err := internal.Run(splitArgs...)
	if err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		os.Exit(1)
	}

	fmt.Println(strings.TrimSpace(output))
}
