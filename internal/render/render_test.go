package render

import (
	"strings"
	"testing"

	"github.com/cozybadgerde/peep/internal/palette"
)

// Color emission depends on the terminal profile (Lip Gloss strips ANSI when
// stdout is not a TTY, as under `go test`), so these tests assert the
// deterministic layout: substitution, trimming, and joining.

func TestLineSubstituteAndTrim(t *testing.T) {
	segs := []Segment{
		// empty icon must not leave a leading gap
		{Icon: "", Format: "{icon} {name} {version}", Vars: map[string]string{"name": "macOS", "version": "26"}},
		{Icon: "M", Format: "{icon} {used}/{total}", Vars: map[string]string{"used": "8G", "total": "16G"}},
	}
	got := Line(segs, " | ", palette.None())
	want := "macOS 26 | M 8G/16G"
	if got != want {
		t.Errorf("Line = %q, want %q", got, want)
	}
}

func TestLineKeepsInnerSpacing(t *testing.T) {
	// Padding inside a format is intentional and must survive.
	segs := []Segment{
		{Icon: "M", Format: "{icon}    {used}/{total}", Vars: map[string]string{"used": "8G", "total": "16G"}},
	}
	got := Line(segs, " | ", palette.None())
	want := "M    8G/16G"
	if got != want {
		t.Errorf("Line = %q, want %q", got, want)
	}
}

func TestLineEmpty(t *testing.T) {
	if got := Line(nil, " | ", palette.None()); got != "" {
		t.Errorf("empty segments should yield empty string, got %q", got)
	}
}

func TestLineDropsBlankSegments(t *testing.T) {
	segs := []Segment{
		{Format: "{icon}", Icon: ""}, // collapses to "" -> dropped
		{Format: "{value}", Vars: map[string]string{"value": "x"}},
	}
	if got := Line(segs, " | ", palette.None()); got != "x" {
		t.Errorf("Line = %q, want %q", got, "x")
	}
}

func TestLineNonePaletteNeverEmitsEscapes(t *testing.T) {
	segs := []Segment{{Format: "{value}", Style: "bold pink", Vars: map[string]string{"value": "x"}}}
	got := Line(segs, " | ", palette.None())
	if strings.Contains(got, "\x1b") {
		t.Errorf("none palette must not emit ANSI escapes, got %q", got)
	}
}
