package main

import (
	"strings"
	"testing"

	"github.com/cozybadgerde/peep/internal/palette"
)

// TestPaletteShowCompletion exercises our dynamic completion: the
// --generate-shell-completion callback (added only when shell completion is
// enabled) must make `palette show` offer every registered palette name. This
// also proves completion is wired - the callback flag would be unknown
// otherwise. The generated bash/zsh/fish scripts are urfave's own code and write
// to os.Stdout, so they are verified by hand rather than here.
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
