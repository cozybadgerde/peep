package config

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func writeTemp(t *testing.T, body string) string {
	t.Helper()
	p := filepath.Join(t.TempDir(), "peep.toml")
	if err := os.WriteFile(p, []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
	return p
}

func TestLoadEmptyPathReturnsDefault(t *testing.T) {
	cfg, err := Load("")
	if err != nil {
		t.Fatal(err)
	}
	def := Default()
	if cfg.Separator != def.Separator || cfg.Palette != def.Palette || len(cfg.Fields) != len(def.Fields) {
		t.Errorf("empty path should equal Default, got %+v", cfg)
	}
}

func TestLoadOverridesScalars(t *testing.T) {
	cfg, err := Load(writeTemp(t, `
separator = " / "
palette   = "dracula"
`))
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Palette != "dracula" {
		t.Errorf("palette not overridden: %q", cfg.Palette)
	}
	if cfg.Separator != " / " {
		t.Errorf("separator not overridden: %q", cfg.Separator)
	}
	if len(cfg.Fields) != len(Default().Fields) {
		t.Errorf("fields should keep default when unset, got %v", cfg.Fields)
	}
}

func TestLoadFieldsArray(t *testing.T) {
	cfg, err := Load(writeTemp(t, `fields = ["memory", "disk"]`))
	if err != nil {
		t.Fatal(err)
	}
	if len(cfg.Fields) != 2 || cfg.Fields[0] != "memory" || cfg.Fields[1] != "disk" {
		t.Errorf("fields = %v, want [memory disk]", cfg.Fields)
	}
}

func TestLoadFieldsEmptyShowsNothing(t *testing.T) {
	cfg, err := Load(writeTemp(t, `fields = []`))
	if err != nil {
		t.Fatal(err)
	}
	if len(cfg.Fields) != 0 {
		t.Errorf("explicit empty fields should render nothing, got %v", cfg.Fields)
	}
}

func TestLoadFieldTable(t *testing.T) {
	cfg, err := Load(writeTemp(t, `
[memory]
icon   = "M"
style  = "bold pink"
format = "{icon} {percent}"

[disk]
mount = "/data"
`))
	if err != nil {
		t.Fatal(err)
	}
	m := cfg.FieldConf["memory"]
	if m.Icon != "M" || m.Style != "bold pink" || m.Format != "{icon} {percent}" {
		t.Errorf("memory conf = %+v", m)
	}
	if got := cfg.FieldConf["disk"].Options["mount"]; got != "/data" {
		t.Errorf("disk mount option = %v, want /data", got)
	}
}

func TestLoadFieldTableKeepsDefaults(t *testing.T) {
	// Setting only the icon must not wipe memory's default style.
	cfg, err := Load(writeTemp(t, "[memory]\nicon = \"M\"\n"))
	if err != nil {
		t.Fatal(err)
	}
	m := cfg.FieldConf["memory"]
	if m.Icon != "M" {
		t.Errorf("icon = %q, want M", m.Icon)
	}
	if want := Default().FieldConf["memory"].Style; m.Style != want {
		t.Errorf("style = %q, want default %q", m.Style, want)
	}
}

func TestLoadMargins(t *testing.T) {
	cfg, err := Load(writeTemp(t, `
margin_top    = 2
margin_bottom = 1
`))
	if err != nil {
		t.Fatal(err)
	}
	if cfg.MarginTop != 2 || cfg.MarginBottom != 1 {
		t.Errorf("margins = %d/%d, want 2/1", cfg.MarginTop, cfg.MarginBottom)
	}
}

func TestLoadMarginsDefaultZero(t *testing.T) {
	cfg, err := Load(writeTemp(t, `palette = "dracula"`))
	if err != nil {
		t.Fatal(err)
	}
	if cfg.MarginTop != 0 || cfg.MarginBottom != 0 {
		t.Errorf("margins = %d/%d, want 0/0 when unset", cfg.MarginTop, cfg.MarginBottom)
	}
}

func TestLoadRejectsHugeConfig(t *testing.T) {
	// A comment longer than the cap: rejected on size before any parse.
	huge := "#" + strings.Repeat("x", maxConfigBytes)
	_, err := Load(writeTemp(t, huge))
	if err == nil || !strings.Contains(err.Error(), "too large") {
		t.Fatalf("Load(huge) = %v, want a 'too large' error", err)
	}
}

func TestLoadFieldsNotArray(t *testing.T) {
	if _, err := Load(writeTemp(t, `fields = "os"`)); err == nil {
		t.Error("fields as a string should error")
	}
}

func TestFindXDG(t *testing.T) {
	dir := t.TempDir()
	cfgDir := filepath.Join(dir, "peep")
	if err := os.MkdirAll(cfgDir, 0o755); err != nil {
		t.Fatal(err)
	}
	want := filepath.Join(cfgDir, "peep.toml")
	if err := os.WriteFile(want, []byte(""), 0o644); err != nil {
		t.Fatal(err)
	}
	t.Setenv("XDG_CONFIG_HOME", dir)

	if got := Find(); got != want {
		t.Errorf("Find() = %q, want %q", got, want)
	}
}

// Find falls back to the system-wide config when the user has none of their own.
func TestFindSystemFallback(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir()) // empty: no user config

	sys := filepath.Join(t.TempDir(), "peep.toml")
	if err := os.WriteFile(sys, []byte(""), 0o644); err != nil {
		t.Fatal(err)
	}
	old := systemConfigPath
	systemConfigPath = sys
	t.Cleanup(func() { systemConfigPath = old })

	if got := Find(); got != sys {
		t.Errorf("Find() = %q, want system path %q", got, sys)
	}
}

// A user's own config wins over the system-wide one (single-pick precedence).
func TestFindUserOverridesSystem(t *testing.T) {
	xdg := t.TempDir()
	cfgDir := filepath.Join(xdg, "peep")
	if err := os.MkdirAll(cfgDir, 0o755); err != nil {
		t.Fatal(err)
	}
	user := filepath.Join(cfgDir, "peep.toml")
	if err := os.WriteFile(user, []byte(""), 0o644); err != nil {
		t.Fatal(err)
	}
	t.Setenv("XDG_CONFIG_HOME", xdg)

	sys := filepath.Join(t.TempDir(), "peep.toml")
	if err := os.WriteFile(sys, []byte(""), 0o644); err != nil {
		t.Fatal(err)
	}
	old := systemConfigPath
	systemConfigPath = sys
	t.Cleanup(func() { systemConfigPath = old })

	if got := Find(); got != user {
		t.Errorf("Find() = %q, want user XDG path %q (user wins over system)", got, user)
	}
}

// Find must ignore a peep.toml in the working directory: dropping the CWD lookup
// was a deliberate trust decision, so the XDG config wins even when a (planted)
// ./peep.toml is present.
func TestFindIgnoresCWD(t *testing.T) {
	cwd := t.TempDir()
	if err := os.WriteFile(filepath.Join(cwd, "peep.toml"), []byte(""), 0o644); err != nil {
		t.Fatal(err)
	}
	t.Chdir(cwd)

	xdg := t.TempDir()
	cfgDir := filepath.Join(xdg, "peep")
	if err := os.MkdirAll(cfgDir, 0o755); err != nil {
		t.Fatal(err)
	}
	want := filepath.Join(cfgDir, "peep.toml")
	if err := os.WriteFile(want, []byte(""), 0o644); err != nil {
		t.Fatal(err)
	}
	t.Setenv("XDG_CONFIG_HOME", xdg)

	if got := Find(); got != want {
		t.Errorf("Find() = %q, want XDG path %q (CWD peep.toml must be ignored)", got, want)
	}
}

// Default is now parsed from the embedded default.toml rather than hardcoded.
// This pins the values it must produce, so a change to default.toml that alters
// the built-in default is caught.
func TestDefaultFromEmbedded(t *testing.T) {
	def := Default()

	if def.Separator != " | " {
		t.Errorf("separator = %q, want %q", def.Separator, " | ")
	}
	if def.Palette != "catppuccin-mocha" {
		t.Errorf("palette = %q, want %q", def.Palette, "catppuccin-mocha")
	}
	if def.MarginTop != 0 || def.MarginBottom != 0 {
		t.Errorf("margins = %d/%d, want 0/0", def.MarginTop, def.MarginBottom)
	}
	wantFields := []string{"os", "host", "uptime", "load", "memory", "disk"}
	if len(def.Fields) != len(wantFields) {
		t.Fatalf("fields = %v, want %v", def.Fields, wantFields)
	}
	for i, f := range wantFields {
		if def.Fields[i] != f {
			t.Errorf("fields[%d] = %q, want %q", i, def.Fields[i], f)
		}
	}

	wantStyles := map[string]string{
		"os": "bold mauve", "host": "blue", "uptime": "green", "load": "peach",
		"memory": "pink", "disk": "teal", "ip": "sapphire", "shell": "yellow",
	}
	for name, style := range wantStyles {
		fc := def.FieldConf[name]
		if fc.Style != style {
			t.Errorf("%s style = %q, want %q", name, fc.Style, style)
		}
		// Formats live in field.DefaultFormat, not the config, so the default
		// must not carry one.
		if fc.Format != "" {
			t.Errorf("%s format = %q, want empty (formats come from the field)", name, fc.Format)
		}
	}
}
