package palette

import (
	"embed"
	"io/fs"
	"strings"

	"github.com/BurntSushi/toml"
)

// builtinFS holds the palettes that ship inside the binary: one
// builtin/<name>.toml per palette, a flat table of color-name = "#hex" entries.
// The filename stem is the palette name. They are parsed and registered at
// startup, so adding a palette is dropping a file here, no Go change.
//
//go:embed builtin/*.toml
var builtinFS embed.FS

// init parses and registers every embedded palette. A malformed embedded
// palette is a build-time programming error, so it panics rather than degrading
// (builtin_test.go guards against shipping one).
func init() {
	entries, err := fs.ReadDir(builtinFS, "builtin")
	if err != nil {
		panic("palette: embedded builtin dir unavailable: " + err.Error())
	}
	for _, e := range entries {
		name, ok := strings.CutSuffix(e.Name(), ".toml")
		if !ok {
			continue
		}
		p, err := parseBuiltin(name)
		if err != nil {
			panic("palette: embedded " + e.Name() + " is invalid: " + err.Error())
		}
		Register(p)
	}
}

// parseBuiltin reads one embedded palette file into a Palette. The color order
// is taken from the TOML key order (via MetaData.Keys), so the curated ramp
// survives parsing; a non-string value fails the decode.
func parseBuiltin(name string) (Palette, error) {
	data, err := builtinFS.ReadFile("builtin/" + name + ".toml")
	if err != nil {
		return Palette{}, err
	}
	colors := map[string]string{}
	meta, err := toml.Decode(string(data), &colors)
	if err != nil {
		return Palette{}, err
	}
	order := make([]string, 0, len(colors))
	for _, key := range meta.Keys() {
		order = append(order, key[0])
	}
	return Palette{Name: name, Colors: colors, Order: order}, nil
}
