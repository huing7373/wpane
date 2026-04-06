package internal

import "testing"

func TestFindWezterm_ReturnsPathOrError(t *testing.T) {
	path, err := FindWezterm()
	if err != nil {
		if path != "" {
			t.Errorf("expected empty path on error, got %q", path)
		}
		return
	}
	if path == "" {
		t.Error("expected non-empty path when no error")
	}
}

func TestBuildArgs(t *testing.T) {
	tests := []struct {
		name     string
		sub      []string
		expected []string
	}{
		{
			name:     "simple command",
			sub:      []string{"list"},
			expected: []string{"cli", "list"},
		},
		{
			name:     "command with flags",
			sub:      []string{"get-text", "--pane-id", "3", "--start-line", "-50"},
			expected: []string{"cli", "get-text", "--pane-id", "3", "--start-line", "-50"},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := BuildArgs(tt.sub...)
			if len(got) != len(tt.expected) {
				t.Fatalf("expected %v, got %v", tt.expected, got)
			}
			for i := range got {
				if got[i] != tt.expected[i] {
					t.Fatalf("expected %v, got %v", tt.expected, got)
				}
			}
		})
	}
}
