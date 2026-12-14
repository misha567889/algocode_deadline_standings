package configs

import (
	"os"
	"path/filepath"
	"testing"
)

func TestDeadlineStatusConfig(t *testing.T) {
	for _, test := range []struct {
		name, yaml, status string
		minimum            int
	}{
		{"old config", "full_solve_text: АМНЯМ", "БАН", 0},
		{"null", "minimum_solved: null", "БАН", 0},
		{"zero", "minimum_solved: 0", "БАН", 0},
		{"custom", "minimum_solved: 7\nnot_solved_text: ДОЛГ", "ДОЛГ", 7},
	} {
		t.Run(test.name, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "config.yaml")
			if err := os.WriteFile(path, []byte(test.yaml), 0600); err != nil {
				t.Fatal(err)
			}
			config := ParseConfig(path)
			if config.NotSolvedText != test.status {
				t.Fatalf("not_solved_text = %q", config.NotSolvedText)
			}
			if config.MinimumSolved != test.minimum {
				t.Fatalf("minimum_solved was not decoded: %v", config.MinimumSolved)
			}
		})
	}
}
