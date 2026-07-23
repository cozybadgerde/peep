package config

import (
	"errors"
	"strings"
	"testing"
)

func TestValidateAcceptsGoodConfig(t *testing.T) {
	cfg := `
palette = "dracula"
fields  = ["os", "disk", "stage"]
margin_top    = 1
margin_bottom = 0

[disk]
mount = "/data"
style = "teal"

[stage]
icon  = "P"
value = "production"
`
	if _, err := Load(writeTemp(t, cfg)); err != nil {
		t.Fatalf("Load = %v, want nil", err)
	}
}

func TestValidateRejects(t *testing.T) {
	cases := []struct {
		name string
		body string
		want string
	}{
		{"unknown field", `fields = ["ip", "ipp"]`, `unknown field "ipp"`},
		{"unknown palette", `palette = "draculaa"`, `unknown palette "draculaa"`},
		{"duplicate field", `fields = ["ip", "ip"]`, `field "ip" is listed more than once`},
		{"unknown top-level key", `seperator = " / "`, `unknown key "seperator"`}, //nolint:misspell // deliberate typo under test
		{"unknown table key", "[disk]\niocn = \"D\"", `field "disk": unknown key "iocn"`},
		{"wrong type", "[memory]\nicon = 5", `field "memory": "icon" must be a string`},
		{"static no value", "fields = [\"stage\"]\n[stage]\nicon = \"P\"", `field "stage": no value set`},
		{"static rendered without table", `fields = ["stage"]`, `field "stage": no value set`},
		{"negative margin", `margin_top = -1`, `"margin_top" must be a non-negative integer`},
		{"non-int margin", `margin_bottom = "x"`, `"margin_bottom" must be a non-negative integer`},
		{"adaptive without targets", `palette = "adaptive"`, `palette "adaptive" requires palette_dark and palette_light`},
		{"adaptive unknown target", "palette = \"adaptive\"\npalette_dark = \"dracula\"\npalette_light = \"nope\"", `unknown palette "nope" for palette_light`},
		{"unknown target unused", `palette_dark = "nope"`, `unknown palette "nope" for palette_dark`},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			_, err := Load(writeTemp(t, tc.body))
			if err == nil {
				t.Fatalf("Load = nil, want an error mentioning %q", tc.want)
			}
			if !strings.Contains(err.Error(), tc.want) {
				t.Errorf("error = %q, want it to mention %q", err, tc.want)
			}
		})
	}
}

func TestValidateAcceptsAdaptive(t *testing.T) {
	cfg := `
palette       = "adaptive"
palette_dark  = "catppuccin-mocha"
palette_light = "catppuccin-latte"
`
	if _, err := Load(writeTemp(t, cfg)); err != nil {
		t.Fatalf("Load = %v, want nil", err)
	}
}

func TestValidateReportsAllProblems(t *testing.T) {
	body := `
palette = "draculaa"
fields  = ["os", "nope"]
`
	_, err := Load(writeTemp(t, body))
	var verr *ValidationError
	if !errors.As(err, &verr) {
		t.Fatalf("error = %v (%T), want *ValidationError", err, err)
	}
	if len(verr.Problems) != 2 {
		t.Errorf("got %d problems, want 2: %v", len(verr.Problems), verr.Problems)
	}
}

// A field's [table] is valid even when the field is not in `fields`: peep
// configs are often staged with options for fields toggled on later.
func TestValidateAllowsUnusedFieldTable(t *testing.T) {
	body := `
fields = ["os"]

[disk]
mount = "/data"
`
	if _, err := Load(writeTemp(t, body)); err != nil {
		t.Fatalf("Load = %v, want nil", err)
	}
}

// Every bundled config a user might generate and then load must pass strict
// validation, or `config generate` would hand out a config peep then rejects.
func TestBuiltinConfigsValidate(t *testing.T) {
	names := append([]string{"default"}, Presets()...)
	for _, name := range names {
		t.Run(name, func(t *testing.T) {
			data, err := Builtin(name + ".toml")
			if err != nil {
				t.Fatal(err)
			}
			if _, err := Load(writeTemp(t, string(data))); err != nil {
				t.Errorf("bundled %s.toml does not validate: %v", name, err)
			}
		})
	}
}
