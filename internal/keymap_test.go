package internal

import "testing"

func TestResolveKey(t *testing.T) {
	tests := []struct {
		input    string
		expected string
	}{
		{"Enter", "\r"},
		{"Tab", "\t"},
		{"Escape", "\x1b"},
		{"Space", " "},
		{"Backspace", "\x7f"},
		{"Delete", "\x1b[3~"},
		{"Up", "\x1b[A"},
		{"Down", "\x1b[B"},
		{"Left", "\x1b[D"},
		{"Right", "\x1b[C"},
		{"C-c", "\x03"},
		{"C-a", "\x01"},
		{"C-z", "\x1a"},
		{"C-l", "\x0c"},
		{"hello", "hello"},
		{"ls -la", "ls -la"},
	}
	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			got := ResolveKey(tt.input)
			if got != tt.expected {
				t.Errorf("ResolveKey(%q) = %q, want %q", tt.input, got, tt.expected)
			}
		})
	}
}
