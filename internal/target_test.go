package internal

import (
	"os"
	"testing"
)

func TestResolveTargetNumeric(t *testing.T) {
	paneID, err := ResolveTarget("3")
	if err != nil {
		t.Fatal(err)
	}
	if paneID != "3" {
		t.Errorf("expected 3, got %s", paneID)
	}
}

func TestResolveTargetLabel(t *testing.T) {
	dir := t.TempDir()
	old := os.Getenv("WPANE_HOME")
	os.Setenv("WPANE_HOME", dir)
	defer func() {
		if old == "" {
			os.Unsetenv("WPANE_HOME")
		} else {
			os.Setenv("WPANE_HOME", old)
		}
	}()

	SetLabel("5", "codex")

	paneID, err := ResolveTarget("codex")
	if err != nil {
		t.Fatal(err)
	}
	if paneID != "5" {
		t.Errorf("expected 5, got %s", paneID)
	}
}

func TestResolveTargetUnknownLabel(t *testing.T) {
	dir := t.TempDir()
	os.Setenv("WPANE_HOME", dir)
	defer os.Unsetenv("WPANE_HOME")

	_, err := ResolveTarget("nonexistent")
	if err == nil {
		t.Error("expected error for unknown label")
	}
}
