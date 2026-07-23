package config

import (
	"embed"
	"io/fs"
	"strings"
)

// builtinFS holds the config files that ship inside the binary: default.toml
// (the reference and built-in default) plus the named presets. They are the
// single source of truth - no runtime file lookup.
//
//go:embed builtin/*.toml
var builtinFS embed.FS

// Builtin returns the named embedded config file, e.g. "default.toml". It is
// the access point for the built-in default and presets, consumed by the
// default config and by config generation.
func Builtin(name string) ([]byte, error) {
	return builtinFS.ReadFile("builtin/" + name)
}

// Presets returns the names of the bundled presets - every embedded config
// except the built-in default - in sorted order (as returned by the embed FS).
func Presets() []string {
	entries, err := fs.ReadDir(builtinFS, "builtin")
	if err != nil {
		return nil
	}
	var names []string
	for _, e := range entries {
		name, ok := strings.CutSuffix(e.Name(), ".toml")
		if !ok || name == "default" {
			continue
		}
		names = append(names, name)
	}
	return names
}
