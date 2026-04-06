package main

import (
	"encoding/json"
	"fmt"
	"os"
	"text/tabwriter"
	"wpane/internal"
)

type weztermPane struct {
	PaneID   int    `json:"pane_id"`
	TabID    int    `json:"tab_id"`
	WindowID int    `json:"window_id"`
	Title    string `json:"title"`
	Cwd      string `json:"cwd"`
	Width    int    `json:"cols"`
	Height   int    `json:"rows"`
}

func cmdList(args []string) {
	output, err := internal.Run("list", "--format", "json")
	if err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		os.Exit(1)
	}

	var panes []weztermPane
	if err := json.Unmarshal([]byte(output), &panes); err != nil {
		fmt.Fprintf(os.Stderr, "error: failed to parse pane list: %v\n", err)
		os.Exit(1)
	}

	labels, _ := internal.LoadLabels()

	// Clean stale labels
	validIDs := make(map[string]bool)
	for _, p := range panes {
		validIDs[fmt.Sprintf("%d", p.PaneID)] = true
	}
	internal.CleanLabels(validIDs)

	w := tabwriter.NewWriter(os.Stdout, 0, 4, 2, ' ', 0)
	fmt.Fprintln(w, "ID\tLABEL\tSIZE\tTITLE\tCWD")
	for _, p := range panes {
		id := fmt.Sprintf("%d", p.PaneID)
		label := labels[id]
		if label == "" {
			label = "-"
		}
		size := fmt.Sprintf("%dx%d", p.Width, p.Height)
		title := p.Title
		if title == "" {
			title = "-"
		}
		cwd := p.Cwd
		if cwd == "" {
			cwd = "-"
		}
		fmt.Fprintf(w, "%s\t%s\t%s\t%s\t%s\n", id, label, size, title, cwd)
	}
	w.Flush()
}
