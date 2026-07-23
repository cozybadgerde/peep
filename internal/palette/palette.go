// Package palette maps human color names (e.g. "pink", "mauve") to hex
// strings. A palette is selected via the "palette" config key; the style
// parser resolves a style's color name against the active palette first, then
// falls back to standard ANSI names. Palettes are registered by name.
package palette

import (
	"sort"
	"strings"
)

// Palette is a named set of color-name -> hex mappings. Order lists the color
// names in source order, so callers can present a palette's curated ramp rather
// than a map's random iteration; Colors is the lookup used by Color.
type Palette struct {
	Name   string
	Colors map[string]string
	Order  []string
}

// Color returns the hex for name, or "" if this palette does not define it.
func (p Palette) Color(name string) string { return p.Colors[name] }

// Empty reports whether the palette defines no colors. The renderer treats an
// empty palette as monochrome and applies no styling at all.
func (p Palette) Empty() bool { return len(p.Colors) == 0 }

var registry = map[string]Palette{}

// none is the monochrome palette: no colors, selectable as palette = "none"
// and the value the --no-color flag / NO_COLOR env force at runtime.
var none = Palette{Name: "none"}

func init() { Register(none) }

// Register adds a palette under its Name. Call from a palette file's init().
func Register(p Palette) { registry[p.Name] = p }

// Get returns the palette by name, or false if unknown.
func Get(name string) (Palette, bool) {
	p, ok := registry[name]
	return p, ok
}

// Available lists registered palette names, sorted - used in error messages
// and config validation.
func Available() []string {
	names := make([]string, 0, len(registry))
	for n := range registry {
		names = append(names, n)
	}
	sort.Strings(names)
	return names
}

// None is the monochrome palette - the renderer emits plain text for it.
func None() Palette { return none }

// AvailableList returns the registered palette names as a comma-separated
// string, for "(available: ...)" messages.
func AvailableList() string { return strings.Join(Available(), ", ") }
