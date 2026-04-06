package internal

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
)

func WpaneHome() string {
	if v := os.Getenv("WPANE_HOME"); v != "" {
		return v
	}
	home, _ := os.UserHomeDir()
	return filepath.Join(home, ".wpane")
}

func labelsPath() string {
	return filepath.Join(WpaneHome(), "labels.json")
}

func LoadLabels() (map[string]string, error) {
	data, err := os.ReadFile(labelsPath())
	if err != nil {
		if os.IsNotExist(err) {
			return map[string]string{}, nil
		}
		return nil, err
	}
	var labels map[string]string
	if err := json.Unmarshal(data, &labels); err != nil {
		return nil, fmt.Errorf("corrupt labels.json: %w", err)
	}
	return labels, nil
}

func saveLabels(labels map[string]string) error {
	dir := WpaneHome()
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	data, err := json.MarshalIndent(labels, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(labelsPath(), data, 0o644)
}

func SetLabel(paneID, label string) error {
	labels, err := LoadLabels()
	if err != nil {
		return err
	}
	for id, l := range labels {
		if l == label {
			delete(labels, id)
		}
	}
	labels[paneID] = label
	return saveLabels(labels)
}

func FindLabel(label string) (string, error) {
	labels, err := LoadLabels()
	if err != nil {
		return "", err
	}
	for id, l := range labels {
		if l == label {
			return id, nil
		}
	}
	return "", fmt.Errorf("no pane with label %q", label)
}

func RemoveLabel(paneID string) error {
	labels, err := LoadLabels()
	if err != nil {
		return err
	}
	delete(labels, paneID)
	return saveLabels(labels)
}

func CleanLabels(validIDs map[string]bool) error {
	labels, err := LoadLabels()
	if err != nil {
		return err
	}
	changed := false
	for id := range labels {
		if !validIDs[id] {
			delete(labels, id)
			changed = true
		}
	}
	if changed {
		return saveLabels(labels)
	}
	return nil
}
