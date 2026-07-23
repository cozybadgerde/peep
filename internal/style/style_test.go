package style_test

import (
	"testing"

	"github.com/charmbracelet/lipgloss"

	"github.com/cozybadgerde/peep/internal/palette"
	"github.com/cozybadgerde/peep/internal/style"
)

// Color emission depends on the terminal profile, which Lip Gloss strips under
// `go test`. So we assert on the parsed style's attributes via getters rather
// than on rendered ANSI.

func mocha(t *testing.T) palette.Palette {
	t.Helper()
	p, ok := palette.Get("catppuccin-mocha")
	if !ok {
		t.Fatal("catppuccin-mocha must be registered")
	}
	return p
}

func TestParseAttributes(t *testing.T) {
	st, ok := style.Parse("bold italic underline dimmed", palette.None())
	if !ok {
		t.Fatal("expected styled = true")
	}
	if !st.GetBold() || !st.GetItalic() || !st.GetUnderline() || !st.GetFaint() {
		t.Errorf("attributes not all set: %+v", st)
	}
}

func TestParsePaletteColor(t *testing.T) {
	st, ok := style.Parse("bold pink", mocha(t))
	if !ok {
		t.Fatal("expected styled = true")
	}
	if !st.GetBold() {
		t.Error("bold not set")
	}
	if got := st.GetForeground(); got != lipgloss.Color("#f5c2e7") {
		t.Errorf("foreground = %v, want mocha pink", got)
	}
}

func TestParseAnsiFallback(t *testing.T) {
	// "blue" is not a none-palette color but resolves via the ANSI table.
	st, ok := style.Parse("blue", palette.None())
	if !ok {
		t.Fatal("expected styled = true")
	}
	if got := st.GetForeground(); got != lipgloss.Color("4") {
		t.Errorf("foreground = %v, want ANSI 4", got)
	}
}

func TestParseLiteralHexAndBackground(t *testing.T) {
	st, ok := style.Parse("#ff0000 bg:blue", palette.None())
	if !ok {
		t.Fatal("expected styled = true")
	}
	if got := st.GetForeground(); got != lipgloss.Color("#ff0000") {
		t.Errorf("foreground = %v, want #ff0000", got)
	}
	if got := st.GetBackground(); got != lipgloss.Color("4") {
		t.Errorf("background = %v, want ANSI 4", got)
	}
}

func TestParseUnknownAndEmpty(t *testing.T) {
	if _, ok := style.Parse("", palette.None()); ok {
		t.Error("empty tokens should not style")
	}
	if _, ok := style.Parse("notacolor alsobogus", palette.None()); ok {
		t.Error("unknown tokens should degrade to no-op")
	}
}

func TestApplyUnstyledReturnsInput(t *testing.T) {
	if got := style.Apply("hello", "", palette.None()); got != "hello" {
		t.Errorf("Apply with no tokens = %q, want input", got)
	}
}
