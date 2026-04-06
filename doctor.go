package main

import (
	"encoding/json"
	"fmt"
	"os"
	"wpane/internal"
)

func cmdDoctor(args []string) {
	ok := true

	// 1. Check wezterm installed
	path, err := internal.FindWezterm()
	if err != nil {
		fmt.Println("[fail] wezterm not found in PATH")
		ok = false
	} else {
		fmt.Printf("[ok] wezterm installed: %s\n", path)
	}

	// 2. Check wezterm running
	if err == nil {
		output, err := internal.Run("list", "--format", "json")
		if err != nil {
			fmt.Println("[fail] wezterm not running or cannot connect")
			ok = false
		} else {
			var panes []json.RawMessage
			json.Unmarshal([]byte(output), &panes)
			fmt.Printf("[ok] wezterm running: %d panes active\n", len(panes))
		}
	}

	// 3. Check WEZTERM_PANE
	pane := os.Getenv("WEZTERM_PANE")
	if pane == "" {
		fmt.Println("[warn] WEZTERM_PANE not set (not running inside wezterm)")
	} else {
		fmt.Printf("[ok] current pane: %s\n", pane)
	}

	// 4. Check labels
	labels, err := internal.LoadLabels()
	if err != nil {
		fmt.Printf("[fail] labels: %v\n", err)
		ok = false
	} else {
		fmt.Printf("[ok] labels: %d entries\n", len(labels))
	}

	if !ok {
		os.Exit(1)
	}
}
