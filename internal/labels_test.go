package internal

import (
	"os"
	"path/filepath"
	"testing"
)

func setupTestLabels(t *testing.T) (string, func()) {
	t.Helper()
	dir := t.TempDir()
	old := os.Getenv("WPANE_HOME")
	os.Setenv("WPANE_HOME", dir)
	return dir, func() {
		if old == "" {
			os.Unsetenv("WPANE_HOME")
		} else {
			os.Setenv("WPANE_HOME", old)
		}
	}
}

func TestSetAndGetLabel(t *testing.T) {
	_, cleanup := setupTestLabels(t)
	defer cleanup()

	if err := SetLabel("3", "claude"); err != nil {
		t.Fatal(err)
	}
	paneID, err := FindLabel("claude")
	if err != nil {
		t.Fatal(err)
	}
	if paneID != "3" {
		t.Errorf("expected pane ID 3, got %s", paneID)
	}
}

func TestLabelOverwrite(t *testing.T) {
	_, cleanup := setupTestLabels(t)
	defer cleanup()

	SetLabel("3", "claude")
	SetLabel("5", "claude")

	paneID, _ := FindLabel("claude")
	if paneID != "5" {
		t.Errorf("expected pane ID 5 after overwrite, got %s", paneID)
	}
}

func TestFindLabelNotFound(t *testing.T) {
	_, cleanup := setupTestLabels(t)
	defer cleanup()

	_, err := FindLabel("nonexistent")
	if err == nil {
		t.Error("expected error for nonexistent label")
	}
}

func TestLoadAllLabels(t *testing.T) {
	_, cleanup := setupTestLabels(t)
	defer cleanup()

	SetLabel("3", "claude")
	SetLabel("5", "codex")

	labels, err := LoadLabels()
	if err != nil {
		t.Fatal(err)
	}
	if labels["3"] != "claude" || labels["5"] != "codex" {
		t.Errorf("unexpected labels: %v", labels)
	}
}

func TestRemoveLabel(t *testing.T) {
	_, cleanup := setupTestLabels(t)
	defer cleanup()

	SetLabel("3", "claude")
	RemoveLabel("3")

	_, err := FindLabel("claude")
	if err == nil {
		t.Error("expected error after removing label")
	}
}

func TestWpaneHome(t *testing.T) {
	dir := t.TempDir()
	os.Setenv("WPANE_HOME", dir)
	defer os.Unsetenv("WPANE_HOME")

	got := WpaneHome()
	if got != dir {
		t.Errorf("expected %s, got %s", dir, got)
	}
}

func TestWpaneHomeDefault(t *testing.T) {
	os.Unsetenv("WPANE_HOME")
	got := WpaneHome()
	home, _ := os.UserHomeDir()
	expected := filepath.Join(home, ".wpane")
	if got != expected {
		t.Errorf("expected %s, got %s", expected, got)
	}
}
