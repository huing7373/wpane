package internal

import (
	"bytes"
	"fmt"
	"os"
	"os/exec"
	"runtime"
	"strings"
)

func FindWezterm() (string, error) {
	name := "wezterm"
	if runtime.GOOS == "windows" {
		name = "wezterm.exe"
	}
	path, err := exec.LookPath(name)
	if err != nil {
		return "", fmt.Errorf("wezterm not found in PATH: %w", err)
	}
	return path, nil
}

func BuildArgs(sub ...string) []string {
	return append([]string{"cli"}, sub...)
}

func Run(args ...string) (string, error) {
	wez, err := FindWezterm()
	if err != nil {
		return "", err
	}
	cmd := exec.Command(wez, BuildArgs(args...)...)
	cmd.Env = os.Environ()
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	if err := cmd.Run(); err != nil {
		msg := strings.TrimSpace(stderr.String())
		if msg == "" {
			msg = err.Error()
		}
		return "", fmt.Errorf("wezterm cli %s: %s", args[0], msg)
	}
	return stdout.String(), nil
}

func SendBytes(paneID string, data []byte) error {
	wez, err := FindWezterm()
	if err != nil {
		return err
	}
	cmd := exec.Command(wez, "cli", "send-text", "--pane-id", paneID, "--no-paste")
	cmd.Env = os.Environ()
	cmd.Stdin = bytes.NewReader(data)
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	if err := cmd.Run(); err != nil {
		msg := strings.TrimSpace(stderr.String())
		if msg == "" {
			msg = err.Error()
		}
		return fmt.Errorf("wezterm cli send-text: %s", msg)
	}
	return nil
}
