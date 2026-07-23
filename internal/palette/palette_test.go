package palette

import "testing"

func TestGet(t *testing.T) {
	for _, name := range []string{
		"catppuccin-mocha", "catppuccin-latte", "catppuccin-frappe",
		"catppuccin-macchiato", "dracula", "none",
	} {
		if _, ok := Get(name); !ok {
			t.Errorf("%q should be registered", name)
		}
	}
	if _, ok := Get("nope"); ok {
		t.Error("unknown palette should not resolve")
	}
}

func TestColor(t *testing.T) {
	mocha, _ := Get("catppuccin-mocha")
	if got := mocha.Color("pink"); got != "#f5c2e7" {
		t.Errorf("mocha pink = %q", got)
	}
	if got := mocha.Color("nope"); got != "" {
		t.Errorf("undefined color should be empty, got %q", got)
	}
}

// The whole point of parsing palettes from files is to keep their curated color
// order (a map alone would not). Pin that the order survives, intact and
// complete, for the discovery command to rely on.
func TestBuiltinOrderPreserved(t *testing.T) {
	mocha, _ := Get("catppuccin-mocha")
	if len(mocha.Order) != len(mocha.Colors) {
		t.Fatalf("order has %d names, colors has %d", len(mocha.Order), len(mocha.Colors))
	}
	if mocha.Order[0] != "rosewater" {
		t.Errorf("first color = %q, want rosewater", mocha.Order[0])
	}
	if last := mocha.Order[len(mocha.Order)-1]; last != "base" {
		t.Errorf("last color = %q, want base", last)
	}
}

func TestEmpty(t *testing.T) {
	if !None().Empty() {
		t.Error("none palette should be empty")
	}
	mocha, _ := Get("catppuccin-mocha")
	if mocha.Empty() {
		t.Error("catppuccin-mocha should not be empty")
	}
}
