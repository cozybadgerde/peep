package config

import (
	"fmt"
	"sort"
	"strings"

	"github.com/cozybadgerde/peep/internal/field"
	"github.com/cozybadgerde/peep/internal/palette"
)

// ValidationError reports one or more config problems found by Load. It lists
// every problem, not just the first, so a single pass fixes them all.
type ValidationError struct {
	Path     string
	Problems []string
}

func (e *ValidationError) Error() string {
	noun := "problem"
	if len(e.Problems) != 1 {
		noun = "problems"
	}
	var b strings.Builder
	fmt.Fprintf(&b, "config %s: %d %s:", e.Path, len(e.Problems), noun)
	for _, p := range e.Problems {
		fmt.Fprintf(&b, "\n  - %s", p)
	}
	return b.String()
}

// validate checks a loaded config against what Peep actually accepts: known
// fields and palette, no duplicate or mistyped keys. It is deliberately strict
// so the renderer can trust what Load returns, but stays purely structural -
// whether a disk mount exists or a probe succeeds is a runtime concern the
// render path still handles gracefully. raw is the decoded document, needed to
// see what applyRaw drops: unknown top-level keys and wrong-typed values.
func validate(cfg Config, raw map[string]any) []string {
	var problems []string
	problems = append(problems, validateTopLevelKeys(raw)...)
	problems = append(problems, validateMargins(raw)...)
	problems = append(problems, validatePalettes(cfg)...)
	problems = append(problems, validateFields(cfg.Fields)...)
	problems = append(problems, validateTables(raw)...)
	problems = append(problems, validateTablelessFieldRules(cfg.Fields, raw)...)
	return problems
}

// validateTablelessFieldRules runs a field's own config rule for every rendered
// field that has no [name] table at all. validateTables covers fields whose
// table is present; without this pass a field listed in `fields` with no table -
// e.g. a static field carrying no "value" - would pass validation and then
// degrade at render, defeating the point of catching it up front.
func validateTablelessFieldRules(fields []string, raw map[string]any) []string {
	var problems []string
	seen := map[string]bool{}
	for _, name := range fields {
		if seen[name] {
			continue // duplicates are reported by validateFields; check each once
		}
		seen[name] = true
		if _, hasTable := raw[name].(map[string]any); hasTable {
			continue // validateTables already ran this field's rule
		}
		f, ok := field.New(name)
		if !ok {
			continue // unknown field, already reported by validateFields
		}
		problems = append(problems, validateFieldRule(name, f, nil)...)
	}
	return problems
}

// validateTopLevelKeys flags any top-level key that is neither a known scalar
// (knownTopLevelKeys) nor a registered field's table.
func validateTopLevelKeys(raw map[string]any) []string {
	known := map[string]bool{}
	for _, k := range knownTopLevelKeys {
		known[k] = true
	}
	var problems []string
	for _, key := range sortedKeys(raw) {
		if known[key] {
			continue
		}
		if _, ok := field.New(key); !ok {
			problems = append(problems, fmt.Sprintf("unknown key %q", key))
		}
	}
	return problems
}

// validateMargins checks margin_top/margin_bottom are non-negative integers.
// Read from raw because applyRaw drops a wrong-typed value.
func validateMargins(raw map[string]any) []string {
	var problems []string
	for _, key := range []string{"margin_top", "margin_bottom"} {
		v, ok := raw[key]
		if !ok {
			continue
		}
		if n, ok := v.(int64); !ok || n < 0 {
			problems = append(problems, fmt.Sprintf("%q must be a non-negative integer", key))
		}
	}
	return problems
}

// validatePalettes checks the main palette (a known name or "adaptive") and the
// adaptive targets. Adaptive needs both targets set; any target set, even when
// unused, must name a known palette so a typo surfaces.
func validatePalettes(cfg Config) []string {
	var problems []string
	if cfg.Palette == AdaptivePalette {
		if cfg.PaletteDark == "" || cfg.PaletteLight == "" {
			problems = append(problems,
				`palette "adaptive" requires palette_dark and palette_light`)
		}
	} else if _, ok := palette.Get(cfg.Palette); !ok {
		problems = append(problems, fmt.Sprintf("unknown palette %q (available: %s, adaptive)",
			cfg.Palette, palette.AvailableList()))
	}
	for _, t := range []struct{ key, val string }{
		{"palette_dark", cfg.PaletteDark},
		{"palette_light", cfg.PaletteLight},
	} {
		if t.val == "" {
			continue
		}
		if _, ok := palette.Get(t.val); !ok {
			problems = append(problems, fmt.Sprintf("unknown palette %q for %s (available: %s)",
				t.val, t.key, palette.AvailableList()))
		}
	}
	return problems
}

// validateFields checks every rendered field is registered and listed once.
func validateFields(fields []string) []string {
	var problems []string
	seen := map[string]bool{}
	for _, name := range fields {
		switch {
		case seen[name]:
			problems = append(problems, fmt.Sprintf("field %q is listed more than once", name))
		default:
			if _, ok := field.New(name); !ok {
				problems = append(problems, fmt.Sprintf("unknown field %q (available: %s)",
					name, field.AvailableList()))
			}
		}
		seen[name] = true
	}
	return problems
}

// validateTables runs the per-[field] table checks for every field table in raw.
func validateTables(raw map[string]any) []string {
	var problems []string
	for _, name := range sortedKeys(raw) {
		tbl, ok := raw[name].(map[string]any)
		if !ok {
			continue // a scalar key, handled elsewhere
		}
		f, ok := field.New(name)
		if !ok {
			continue // unknown table name, already reported
		}
		problems = append(problems, validateTable(name, f, tbl)...)
	}
	return problems
}

// validateTable checks one [name] field table.
func validateTable(name string, f field.Field, tbl map[string]any) []string {
	var problems []string
	problems = append(problems, validateUniversalKeyTypes(name, tbl)...)
	problems = append(problems, validateUnknownKeys(name, f, tbl)...)
	problems = append(problems, validateFieldRule(name, f, tbl)...)
	return problems
}

// validateUniversalKeyTypes checks that the appearance keys present on every
// field (icon, style, format, …) hold strings.
func validateUniversalKeyTypes(name string, tbl map[string]any) []string {
	var problems []string
	for _, key := range universalFieldKeys {
		if v, ok := tbl[key]; ok {
			if _, isString := v.(string); !isString {
				problems = append(problems, fmt.Sprintf("field %q: %q must be a string", name, key))
			}
		}
	}
	return problems
}

// validateUnknownKeys flags any table key outside the universal set plus the
// field's own declared keys - catching a mistype like "iocn".
func validateUnknownKeys(name string, f field.Field, tbl map[string]any) []string {
	allowed := map[string]bool{}
	for _, key := range universalFieldKeys {
		allowed[key] = true
	}
	if k, ok := f.(field.Keyed); ok {
		for _, key := range k.Keys() {
			allowed[key] = true
		}
	}
	var problems []string
	for _, key := range sortedKeys(tbl) {
		if !allowed[key] {
			problems = append(problems, fmt.Sprintf("field %q: unknown key %q", name, key))
		}
	}
	return problems
}

// validateFieldRule runs a field's own config rule when it declares one (e.g. a
// static field requires a value).
func validateFieldRule(name string, f field.Field, tbl map[string]any) []string {
	v, ok := f.(field.Validator)
	if !ok {
		return nil
	}
	if err := v.Validate(field.Context{Options: tbl}); err != nil {
		return []string{fmt.Sprintf("field %q: %v", name, err)}
	}
	return nil
}

func sortedKeys(m map[string]any) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return keys
}
