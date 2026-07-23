package field

import "errors"

// staticField is an admin-set annotation whose value comes from the config's
// "value" key rather than a system probe. One implementation is registered
// under each name in staticNames, so static fields are ordinary registry
// entries: discoverable, completable, and typo-checked like any built-in.
// Variables: {value}.
type staticField struct{ key string }

// staticNames are the blessed annotation fields. They share one behaviour and
// differ only by the name the config refers to them by; growing the set is one
// entry here.
var staticNames = []string{"stage", "owner", "role", "location", "note"}

func init() {
	for _, name := range staticNames {
		n := name // capture per iteration for the closure
		Register(n, func() Field { return staticField{key: n} })
	}
}

func (s staticField) Key() string { return s.key }

func (staticField) DefaultFormat() string { return "{icon} {value}" }

func (staticField) Keys() []string { return []string{"value"} }

// Validate is the config-time check: a static field needs a value. Config
// validation reports this before render, so a forgotten value is caught up
// front rather than at the login banner.
func (staticField) Validate(ctx Context) error {
	if optString(ctx.Options, "value", "") == "" {
		return errors.New("no value set")
	}
	return nil
}

func (staticField) Vars(ctx Context) (map[string]string, error) {
	v := optString(ctx.Options, "value", "")
	if v == "" {
		// Defensive: config validation rejects this before render, but a field
		// must never hand the renderer a half-formed value.
		return nil, errors.New("no value set")
	}
	return map[string]string{"value": v}, nil
}
