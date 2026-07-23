package main

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"

	"github.com/cozybadgerde/peep/internal/config"
)

// resolvePalette must return a concrete palette verbatim (no detection) and, for
// "adaptive", fall back to the dark palette when color is off or the writer is
// not a terminal - which is the case for a buffer, so no tty query happens.
func TestResolvePalette(t *testing.T) {
	var buf bytes.Buffer

	if got := resolvePalette(&buf, config.Config{Palette: "dracula"}, false); got != "dracula" {
		t.Errorf("concrete palette = %q, want dracula", got)
	}

	adaptive := config.Config{
		Palette:      config.AdaptivePalette,
		PaletteDark:  "catppuccin-mocha",
		PaletteLight: "catppuccin-latte",
	}
	// Non-terminal writer -> color off -> dark fallback, no query.
	if got := resolvePalette(&buf, adaptive, false); got != "catppuccin-mocha" {
		t.Errorf("adaptive (no tty) = %q, want catppuccin-mocha", got)
	}
	// --no-color also yields the dark fallback.
	if got := resolvePalette(&buf, adaptive, true); got != "catppuccin-mocha" {
		t.Errorf("adaptive (--no-color) = %q, want catppuccin-mocha", got)
	}
}

// TestRenderMargins checks that margin_top/margin_bottom pad the field line with
// blank lines, and that omitting them leaves the single-line output unchanged. A
// static "note" field gives a deterministic line ("hi"), and --no-color keeps it
// unstyled.
func TestRenderMargins(t *testing.T) {
	cases := []struct {
		name string
		body string
		want string
	}{
		{
			name: "no margins",
			body: "fields = [\"note\"]\n[note]\nvalue = \"hi\"\n",
			want: "hi\n",
		},
		{
			name: "asymmetric margins",
			body: "fields = [\"note\"]\nmargin_top = 2\nmargin_bottom = 1\n[note]\nvalue = \"hi\"\n",
			want: "\n\nhi\n\n",
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			cfg := filepath.Join(t.TempDir(), "peep.toml")
			if err := os.WriteFile(cfg, []byte(tc.body), 0o644); err != nil {
				t.Fatal(err)
			}
			out, err := run(t, "--no-color", "--config", cfg)
			if err != nil {
				t.Fatalf("run = %v, want nil", err)
			}
			if out != tc.want {
				t.Errorf("output = %q, want %q", out, tc.want)
			}
		})
	}
}
