// Package field defines the unit of system info and the registry that maps
// config names to implementations. Adding a field = one new file here that
// calls Register in its init(); nothing else in the codebase changes.
package field

import (
	"sort"
	"strings"
)

// Context carries everything a field needs so fields stay pure and testable.
type Context struct {
	Options map[string]any // this field's per-table TOML keys (e.g. disk's "mount")
}

// Field probes one piece of system info. Vars returns its named values for
// substitution into a format string; DefaultFormat supplies the layout used
// when the config sets no format for the field.
type Field interface {
	Key() string
	DefaultFormat() string
	Vars(ctx Context) (map[string]string, error)
}

// Keyed is an optional Field capability: it declares the option keys this field
// reads from its [name] table, beyond the universal icon/style/format. Config
// validation uses it to flag mistyped keys. A field with no extra keys (most of
// them) does not implement it.
type Keyed interface {
	Keys() []string
}

// Validator is an optional Field capability: it reports a config-level problem
// with this field's table - a required key missing, say - without probing the
// system. Config validation calls it so a field owns its own config rules.
// A field with nothing to check beyond probe time does not implement it.
type Validator interface {
	Validate(ctx Context) error
}

// Constructor builds a fresh Field instance.
type Constructor func() Field

var registry = map[string]Constructor{}

// Register wires a name to its constructor. Call from a field file's init().
func Register(name string, c Constructor) { registry[name] = c }

// New returns a Field for name, or false if unknown.
func New(name string) (Field, bool) {
	c, ok := registry[name]
	if !ok {
		return nil, false
	}
	return c(), true
}

// Available lists registered field names, sorted - used in error messages.
func Available() []string {
	names := make([]string, 0, len(registry))
	for n := range registry {
		names = append(names, n)
	}
	sort.Strings(names)
	return names
}

// AvailableList returns the registered field names as a comma-separated string,
// for "(available: ...)" messages.
func AvailableList() string { return strings.Join(Available(), ", ") }
