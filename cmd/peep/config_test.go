package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/BurntSushi/toml"

	"github.com/cozybadgerde/peep/internal/config"
)

func TestConfigGenerateDefault(t *testing.T) {
	out, err := run(t, "config", "generate")
	if err != nil {
		t.Fatalf("run = %v, want nil", err)
	}
	want, err := config.Builtin("default.toml")
	if err != nil {
		t.Fatal(err)
	}
	if out != string(want) {
		t.Error("generate did not emit default.toml verbatim")
	}
}

func TestConfigGeneratePreset(t *testing.T) {
	out, err := run(t, "config", "generate", "--preset", "minimal")
	if err != nil {
		t.Fatalf("run = %v, want nil", err)
	}
	want, err := config.Builtin("minimal.toml")
	if err != nil {
		t.Fatal(err)
	}
	if out != string(want) {
		t.Error("generate --preset minimal did not emit minimal.toml verbatim")
	}
}

func TestConfigGenerateUnknownPreset(t *testing.T) {
	_, err := run(t, "config", "generate", "--preset", "nope")
	if err == nil {
		t.Fatal("expected an error for an unknown preset")
	}
	if !strings.Contains(err.Error(), "unknown preset") {
		t.Errorf("error = %q, want it to mention an unknown preset", err)
	}
}

func TestConfigGenerateOutput(t *testing.T) {
	dst := filepath.Join(t.TempDir(), "peep.toml")
	if _, err := run(t, "config", "generate", "--output", dst); err != nil {
		t.Fatalf("run = %v, want nil", err)
	}
	got, err := os.ReadFile(dst)
	if err != nil {
		t.Fatal(err)
	}
	want, err := config.Builtin("default.toml")
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != string(want) {
		t.Error("written file does not match default.toml")
	}
}

func TestConfigGenerateOutputRefusesExisting(t *testing.T) {
	dst := filepath.Join(t.TempDir(), "peep.toml")
	if err := os.WriteFile(dst, []byte("keep"), 0o644); err != nil {
		t.Fatal(err)
	}

	// Without --force the existing file must be left untouched.
	if _, err := run(t, "config", "generate", "--output", dst); err == nil {
		t.Fatal("expected refusal to overwrite an existing file")
	}
	if got, _ := os.ReadFile(dst); string(got) != "keep" {
		t.Error("existing file was overwritten without --force")
	}

	// With --force it overwrites.
	if _, err := run(t, "config", "generate", "--output", dst, "--force"); err != nil {
		t.Fatalf("run --force = %v, want nil", err)
	}
	if got, _ := os.ReadFile(dst); string(got) == "keep" {
		t.Error("--force did not overwrite the file")
	}
}

func TestConfigValidateGood(t *testing.T) {
	cfg := filepath.Join(t.TempDir(), "peep.toml")
	if err := os.WriteFile(cfg, []byte("fields = [\"os\"]\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	out, err := run(t, "config", "validate", "--config", cfg)
	if err != nil {
		t.Fatalf("run = %v, want nil", err)
	}
	if !strings.Contains(out, "is valid") {
		t.Errorf("output = %q, want it to confirm the config is valid", out)
	}
}

func TestConfigValidateReportsProblems(t *testing.T) {
	cfg := filepath.Join(t.TempDir(), "peep.toml")
	if err := os.WriteFile(cfg, []byte("fields = [\"nope\"]\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	// The "check" alias must reach the same action.
	_, err := run(t, "config", "check", "--config", cfg)
	if err == nil {
		t.Fatal("expected an error for an invalid config")
	}
	if !strings.Contains(err.Error(), `unknown field "nope"`) {
		t.Errorf("error = %q, want it to name the unknown field", err)
	}
}

// TestConfigShowReflectsAllKnownKeys guards against effectiveTOML drifting from
// the load schema: a config setting every known top-level key must surface each
// one in `config show`, or a key was added to Load but forgotten in the output.
func TestConfigShowReflectsAllKnownKeys(t *testing.T) {
	body := `
separator     = " . "
palette       = "dracula"
palette_dark  = "catppuccin-mocha"
palette_light = "catppuccin-latte"
fields        = ["os"]
margin_top    = 1
margin_bottom = 2
`
	cfg := filepath.Join(t.TempDir(), "peep.toml")
	if err := os.WriteFile(cfg, []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
	out, err := run(t, "config", "show", "--config", cfg)
	if err != nil {
		t.Fatalf("run = %v, want nil", err)
	}
	for _, key := range config.KnownTopLevelKeys() {
		if !strings.Contains(out, key) {
			t.Errorf("config show missing top-level key %q:\n%s", key, out)
		}
	}
}

func TestConfigShowRoundTrips(t *testing.T) {
	out, err := run(t, "config", "show")
	if err != nil {
		t.Fatalf("run = %v, want nil", err)
	}
	var raw map[string]any
	if err := toml.Unmarshal([]byte(out), &raw); err != nil {
		t.Fatalf("config show output is not valid TOML: %v\n%s", err, out)
	}
	for _, k := range []string{"separator", "palette", "fields"} {
		if _, ok := raw[k]; !ok {
			t.Errorf("show output missing top-level key %q", k)
		}
	}
	if _, ok := raw["os"]; !ok {
		t.Error("show output missing a rendered field table, e.g. [os]")
	}
}
