package internal

import (
	"os"
	"testing"
)

func setupTestGuards(t *testing.T) func() {
	t.Helper()
	dir := t.TempDir()
	old := os.Getenv("WPANE_HOME")
	os.Setenv("WPANE_HOME", dir)
	return func() {
		if old == "" {
			os.Unsetenv("WPANE_HOME")
		} else {
			os.Setenv("WPANE_HOME", old)
		}
	}
}

func TestGuardSetAndCheck(t *testing.T) {
	cleanup := setupTestGuards(t)
	defer cleanup()

	if HasGuard("3") {
		t.Error("guard should not exist before MarkRead")
	}
	if err := MarkRead("3"); err != nil {
		t.Fatal(err)
	}
	if !HasGuard("3") {
		t.Error("guard should exist after MarkRead")
	}
}

func TestGuardClear(t *testing.T) {
	cleanup := setupTestGuards(t)
	defer cleanup()

	MarkRead("3")
	ClearGuard("3")

	if HasGuard("3") {
		t.Error("guard should not exist after ClearGuard")
	}
}

func TestRequireGuard(t *testing.T) {
	cleanup := setupTestGuards(t)
	defer cleanup()

	err := RequireGuard("3")
	if err == nil {
		t.Error("expected error when guard not set")
	}

	MarkRead("3")
	err = RequireGuard("3")
	if err != nil {
		t.Errorf("expected no error after MarkRead, got: %v", err)
	}
}
