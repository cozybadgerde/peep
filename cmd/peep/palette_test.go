package main

import (
	"strings"
	"testing"

	"github.com/cozybadgerde/peep/internal/palette"
)

func TestPaletteList(t *testing.T) {
	out, err := run(t, "palette", "list")
	if err != nil {
		t.Fatalf("run = %v, want nil", err)
	}
	// Derive the expectation from the registry rather than a hard-coded list, so
	// adding or renaming a palette can't silently leave the test out of date.
	for _, name := range palette.Available() {
		if !strings.Contains(out, name) {
			t.Errorf("list output missing %q:\n%s", name, out)
		}
	}
	// Sorted: none comes after the catppuccin/dracula entries.
	lines := strings.Fields(out)
	for i := 1; i < len(lines); i++ {
		if lines[i-1] > lines[i] {
			t.Errorf("list is not sorted: %q before %q", lines[i-1], lines[i])
		}
	}
}

func TestPaletteShow(t *testing.T) {
	// The buffer writer is not a TTY, so output is plain (no ANSI) and the
	// colors print in source order.
	out, err := run(t, "palette", "show", "catppuccin-mocha")
	if err != nil {
		t.Fatalf("run = %v, want nil", err)
	}
	if strings.Contains(out, "\x1b[") {
		t.Errorf("non-TTY output should carry no ANSI escape:\n%q", out)
	}
	lines := strings.Split(strings.TrimRight(out, "\n"), "\n")
	if first := lines[0]; !strings.HasPrefix(first, "rosewater") || !strings.Contains(first, "#f5e0dc") {
		t.Errorf("first line = %q, want rosewater ... #f5e0dc", first)
	}
	if last := lines[len(lines)-1]; !strings.HasPrefix(last, "base") || !strings.Contains(last, "#1e1e2e") {
		t.Errorf("last line = %q, want base ... #1e1e2e", last)
	}
}

func TestPaletteShowMonochrome(t *testing.T) {
	out, err := run(t, "palette", "show", "none")
	if err != nil {
		t.Fatalf("run = %v, want nil", err)
	}
	if !strings.Contains(out, "monochrome") {
		t.Errorf("output = %q, want it to note none is monochrome", out)
	}
}

func TestPaletteShowUnknown(t *testing.T) {
	_, err := run(t, "palette", "show", "nope")
	if err == nil {
		t.Fatal("expected an error for an unknown palette")
	}
	if !strings.Contains(err.Error(), "unknown palette") {
		t.Errorf("error = %q, want it to mention an unknown palette", err)
	}
}

func TestPaletteShowRequiresName(t *testing.T) {
	_, err := run(t, "palette", "show")
	if err == nil {
		t.Fatal("expected an error when no palette name is given")
	}
	if !strings.Contains(err.Error(), "requires a palette name") {
		t.Errorf("error = %q, want it to ask for a palette name", err)
	}
}
