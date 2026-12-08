package main

import (
	"strings"
	"testing"

	"github.com/cozybadgerde/peep/internal/palette"
)

func TestCompletionHelp(t *testing.T) {
	for _, args := range [][]string{
		{"--help"},
		{"completion", "--help"},
		{"completion", "-h"},
	} {
		t.Run(strings.Join(args, " "), func(t *testing.T) {
			out, err := run(t, args...)
			if err != nil {
				t.Fatalf("run = %v, want nil", err)
			}
			if !strings.Contains(out, "completion") {
				t.Errorf("help does not mention completion:\n%s", out)
			}
		})
	}
}

func TestCompletionScript(t *testing.T) {
	out, err := run(t, "completion", "bash")
	if err != nil {
		t.Fatalf("run = %v, want nil", err)
	}
	if !strings.Contains(out, "peep") || !strings.Contains(out, "bash") {
		t.Errorf("output does not look like a bash completion script:\n%s", out)
	}
}

// TestPaletteShowCompletion exercises our dynamic completion: the
// --generate-shell-completion callback (added only when shell completion is
// enabled) must make `palette show` offer every registered palette name. This
// also proves completion is wired - the callback flag would be unknown
// otherwise.
func TestPaletteShowCompletion(t *testing.T) {
	out, err := run(t, "palette", "show", "--generate-shell-completion")
	if err != nil {
		t.Fatalf("run = %v, want nil", err)
	}
	for _, name := range palette.Available() {
		if !strings.Contains(out, name) {
			t.Errorf("completion candidates missing %q:\n%s", name, out)
		}
	}
}
