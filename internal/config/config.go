// Package config loads Peep's TOML config with sensible built-in defaults.
// Precedence: --config flag, then $XDG_CONFIG_HOME/peep/peep.toml, then the
// system-wide /etc/peep/peep.toml, then the built-in default. The first file
// found is used in full (merged over the built-in default), so a user's own
// config wins over the system-wide one. There is deliberately no
// current-directory lookup: Peep often runs in a prompt or login banner, so
// reading ./peep.toml would let an untrusted working directory dictate the
// output.
package config

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/BurntSushi/toml"
)

// AdaptivePalette is the Palette value that follows the terminal background,
// choosing between PaletteDark and PaletteLight. It is a mode, not a registered
// palette, so it is resolved at render time rather than by palette lookup.
const AdaptivePalette = "adaptive"

// Config is the resolved, ready-to-render configuration. Fields lists which
// fields render and in what order; FieldConf holds the per-field appearance,
// keyed by field name. PaletteDark/PaletteLight are the targets for an
// "adaptive" Palette and are unused otherwise.
type Config struct {
	Separator    string
	Palette      string
	PaletteDark  string
	PaletteLight string
	Fields       []string
	MarginTop    int
	MarginBottom int
	FieldConf    map[string]FieldConfig
}

// FieldConfig is one [name] table: the icon/style/format overrides plus the
// raw table (Options) so a field can read its own keys, e.g. disk's "mount".
type FieldConfig struct {
	Icon    string
	Style   string
	Format  string
	Options map[string]any
}

// Default is the built-in configuration, parsed from the embedded default.toml.
// It is used when no config file is found, and as the base any file is layered
// over (so absent keys keep these values). Formats are not configured here; they
// come from each field's DefaultFormat at render time. A malformed embedded
// default is a build-time programming error, so it panics rather than returning
// an error (builtin_test.go guards against shipping one).
func Default() Config {
	data, err := Builtin("default.toml")
	if err != nil {
		panic("config: embedded default.toml unavailable: " + err.Error())
	}
	var raw map[string]any
	if err := toml.Unmarshal(data, &raw); err != nil {
		panic("config: embedded default.toml is invalid: " + err.Error())
	}
	cfg, err := applyRaw(Config{FieldConf: map[string]FieldConfig{}}, raw, "builtin/default.toml")
	if err != nil {
		panic("config: embedded default.toml is invalid: " + err.Error())
	}
	return cfg
}

// maxConfigBytes caps the user config read. Peep often runs at every shell
// login, so a pathologically large file must not stall the shell; 1 MiB is far
// beyond any real Peep config.
const maxConfigBytes = 1 << 20

// Load reads the config at path, layering it over Default. A blank path means
// "no file" and returns Default unchanged.
func Load(path string) (Config, error) {
	cfg := Default()
	if path == "" {
		return cfg, nil
	}

	// #nosec G304 -- path is the user's own config (--config flag or discovery).
	data, err := os.ReadFile(path)
	if err != nil {
		return cfg, fmt.Errorf("config %s: %w", path, err)
	}
	if len(data) > maxConfigBytes {
		return cfg, fmt.Errorf("config %s: file too large (%d bytes, max %d)",
			path, len(data), maxConfigBytes)
	}
	var raw map[string]any
	if err := toml.Unmarshal(data, &raw); err != nil {
		return cfg, fmt.Errorf("config %s: %w", path, err)
	}
	cfg, err = applyRaw(cfg, raw, path)
	if err != nil {
		return cfg, err
	}
	// The renderer trusts what Load returns, so config mistakes (typos, unknown
	// fields, bad palette) are caught here rather than degrading at the line.
	if problems := validate(cfg, raw); len(problems) > 0 {
		return cfg, &ValidationError{Path: path, Problems: problems}
	}
	return cfg, nil
}

// knownTopLevelKeys are the non-field top-level config keys. It is the single
// source the validator checks against and that config show must mirror; adding
// a scalar key means adding it here and wiring applyRaw + effectiveTOML (a test
// guards the config show side).
var knownTopLevelKeys = []string{
	"separator", "palette", "palette_dark", "palette_light",
	"fields", "margin_top", "margin_bottom",
}

// KnownTopLevelKeys returns the non-field top-level config keys Peep accepts.
func KnownTopLevelKeys() []string {
	return append([]string(nil), knownTopLevelKeys...)
}

// universalFieldKeys are the appearance keys every [field] table accepts,
// regardless of field. mergeFieldConfig assigns them; validateTable derives its
// type check and allowed-set from this one list.
var universalFieldKeys = []string{"icon", "style", "format"}

// applyRaw layers a decoded TOML document over cfg: the scalar keys overwrite,
// and every other top-level table is merged onto that field's config by name.
// It is shared by Default (over an empty base, from the embedded default) and
// Load (over Default, from the user's file).
func applyRaw(cfg Config, raw map[string]any, path string) (Config, error) {
	if s, ok := raw["separator"].(string); ok {
		cfg.Separator = s
	}
	if s, ok := raw["palette"].(string); ok {
		cfg.Palette = s
	}
	if s, ok := raw["palette_dark"].(string); ok {
		cfg.PaletteDark = s
	}
	if s, ok := raw["palette_light"].(string); ok {
		cfg.PaletteLight = s
	}
	// BurntSushi decodes TOML integers as int64. applyRaw stays mechanical: a
	// wrong type or a negative is left for validate to report from raw.
	if n, ok := raw["margin_top"].(int64); ok {
		cfg.MarginTop = int(n)
	}
	if n, ok := raw["margin_bottom"].(int64); ok {
		cfg.MarginBottom = int(n)
	}
	if v, ok := raw["fields"]; ok {
		list, err := toStringSlice(v)
		if err != nil {
			return cfg, fmt.Errorf("config %s: fields: %w", path, err)
		}
		cfg.Fields = list
	}

	// Every remaining top-level table is a field's appearance config, keyed by
	// the table name. Each table is merged over that field's defaults (so
	// setting one key keeps the rest); tables for fields not in cfg.Fields are
	// simply unused.
	for key, v := range raw {
		tbl, ok := v.(map[string]any)
		if !ok {
			continue // separator / palette / fields are scalars, not tables
		}
		cfg.FieldConf[key] = mergeFieldConfig(cfg.FieldConf[key], tbl)
	}

	return cfg, nil
}

// mergeFieldConfig overlays the present keys of a [name] table onto a field's
// base (default) config, so omitted keys keep their defaults.
func mergeFieldConfig(base FieldConfig, tbl map[string]any) FieldConfig {
	if s, ok := tbl["icon"].(string); ok {
		base.Icon = s
	}
	if s, ok := tbl["style"].(string); ok {
		base.Style = s
	}
	if s, ok := tbl["format"].(string); ok {
		base.Format = s
	}
	opts := map[string]any{}
	for k, v := range base.Options {
		opts[k] = v
	}
	for k, v := range tbl {
		opts[k] = v
	}
	base.Options = opts
	return base
}

func toStringSlice(v any) ([]string, error) {
	arr, ok := v.([]any)
	if !ok {
		return nil, fmt.Errorf("must be an array of strings")
	}
	out := make([]string, 0, len(arr))
	for _, e := range arr {
		s, ok := e.(string)
		if !ok {
			return nil, fmt.Errorf("must be an array of strings")
		}
		out = append(out, s)
	}
	return out, nil
}

// systemConfigPath is the system-wide config an admin can set as a host default
// for every login. /etc is root-owned and trusted, so unlike a current-directory
// lookup it carries no untrusted-input risk. It is a var so tests can point it
// at a temp file instead of the real /etc.
var systemConfigPath = "/etc/peep/peep.toml"

// Find returns the first existing config path by precedence - the user's XDG
// config, then the system-wide /etc/peep/peep.toml - or "" if none. It does not
// look in the current directory (see the package doc); a project-local file
// needs an explicit --config.
func Find() string {
	dir := os.Getenv("XDG_CONFIG_HOME")
	if dir == "" {
		if home, err := os.UserHomeDir(); err == nil {
			dir = filepath.Join(home, ".config")
		}
	}
	if dir != "" {
		p := filepath.Join(dir, "peep", "peep.toml")
		// #nosec G703 -- p is the user's own XDG config path; reading it is intended.
		if _, err := os.Stat(p); err == nil {
			return p
		}
	}
	// System-wide fallback: used only when the user has no config of their own.
	// #nosec G703 -- a fixed, root-owned system path; reading it is intended.
	if _, err := os.Stat(systemConfigPath); err == nil {
		return systemConfigPath
	}
	return ""
}
