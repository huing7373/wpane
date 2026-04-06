package internal

import (
	"fmt"
	"os"
	"path/filepath"
)

func guardsDir() string {
	return filepath.Join(WpaneHome(), "guards")
}

func guardPath(paneID string) string {
	return filepath.Join(guardsDir(), "pane_"+paneID)
}

func MarkRead(paneID string) error {
	dir := guardsDir()
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	return os.WriteFile(guardPath(paneID), nil, 0o644)
}

func HasGuard(paneID string) bool {
	_, err := os.Stat(guardPath(paneID))
	return err == nil
}

func ClearGuard(paneID string) {
	os.Remove(guardPath(paneID))
}

func RequireGuard(paneID string) error {
	if !HasGuard(paneID) {
		return fmt.Errorf("must read the pane before interacting. Run: wpane read %s", paneID)
	}
	return nil
}
