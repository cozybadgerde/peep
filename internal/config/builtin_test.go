package config

import (
	"testing"

	"github.com/BurntSushi/toml"
)

// The embedded default ships in the binary, so a malformed or missing file is a
// build-time error, not a runtime one. This guards that it stays present and
// parseable with the top-level keys the loader expects.
func TestBuiltinDefaultParses(t *testing.T) {
	data, err := Builtin("default.toml")
	if err != nil {
		t.Fatalf("Builtin(default.toml) = %v, want nil", err)
	}
	if len(data) == 0 {
		t.Fatal("default.toml is empty")
	}

	var raw map[string]any
	if err := toml.Unmarshal(data, &raw); err != nil {
		t.Fatalf("default.toml is not valid TOML: %v", err)
	}
	for _, key := range []string{"separator", "palette", "fields"} {
		if _, ok := raw[key]; !ok {
			t.Errorf("default.toml missing top-level key %q", key)
		}
	}
}

func TestBuiltinMissingFileErrors(t *testing.T) {
	if _, err := Builtin("does-not-exist.toml"); err == nil {
		t.Error("Builtin for a missing file should error")
	}
}
