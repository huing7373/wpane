package main

import (
	"fmt"
	"os"
	"strings"
	"wpane/internal"
)

func cmdSplit(args []string) {
	splitArgs := []string{"split-pane"}
	var label string
	for i := 0; i < len(args); i++ {
		switch args[i] {
		case "--horizontal":
			splitArgs = append(splitArgs, "--horizontal")
		case "--name":
			if i+1 >= len(args) {
				fmt.Fprintln(os.Stderr, "error: --name requires a value")
				os.Exit(1)
			}
			i++
			label = args[i]
		}
	}

	output, err := internal.Run(splitArgs...)
	if err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		os.Exit(1)
	}

	paneID := strings.TrimSpace(output)

	if label != "" {
		if err := internal.SetLabel(paneID, label); err != nil {
			fmt.Fprintf(os.Stderr, "error setting label: %v\n", err)
			os.Exit(1)
		}
	}

	fmt.Println(paneID)
}
