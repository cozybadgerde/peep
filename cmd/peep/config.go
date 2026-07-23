package main

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"strings"

	"github.com/BurntSushi/toml"
	"github.com/urfave/cli/v3"

	"github.com/cozybadgerde/peep/internal/config"
)

// configCommand groups the subcommands for inspecting and scaffolding config.
func configCommand() *cli.Command {
	return &cli.Command{
		Name:  "config",
		Usage: "inspect and scaffold configuration",
		Commands: []*cli.Command{
			{
				Name:   "show",
				Usage:  "print the effective, merged config",
				Action: runConfigShow,
			},
			{
				Name:  "generate",
				Usage: "emit a config to start from",
				Flags: []cli.Flag{
					&cli.StringFlag{
						Name:  "preset",
						Usage: "bundled preset to seed from (default: the built-in default)",
					},
					&cli.StringFlag{
						Name:    "output",
						Aliases: []string{"o"},
						Usage:   "write to FILE instead of stdout",
					},
					&cli.BoolFlag{
						Name:  "force",
						Usage: "overwrite FILE if it already exists",
					},
				},
				Action: runConfigGenerate,
			},
			{
				Name:    "validate",
				Aliases: []string{"check"},
				Usage:   "check the config for problems without rendering",
				Action:  runConfigValidate,
			},
		},
	}
}

// resolvedConfigPath is the single rule for which config a command acts on: the
// --config flag if set, otherwise the discovered path (empty means none, so
// Load falls back to the built-in default).
func resolvedConfigPath(cmd *cli.Command) string {
	if p := cmd.String("config"); p != "" {
		return p
	}
	return config.Find()
}

// runConfigValidate loads the config and reports whether it is usable, without
// rendering. Load is strict, so any structural problem (unknown field, bad
// palette, mistyped key, missing value) comes back as an error listing every
// problem at once. It does not probe the system, so a config meant for another
// machine still validates here.
func runConfigValidate(_ context.Context, cmd *cli.Command) error {
	path := resolvedConfigPath(cmd)
	if _, err := config.Load(path); err != nil {
		return err
	}
	where := path
	if where == "" {
		where = "built-in default"
	}
	fprintf(cmd.Root().Writer, "peep: %s is valid\n", where)
	return nil
}

// runConfigShow prints the config peep resolves for the current environment,
// using the same precedence and merge as rendering, so the output matches what
// peep would render with.
func runConfigShow(_ context.Context, cmd *cli.Command) error {
	cfg, err := config.Load(resolvedConfigPath(cmd))
	if err != nil {
		return err
	}
	out, err := effectiveTOML(cfg)
	if err != nil {
		return err
	}
	_, err = cmd.Root().Writer.Write(out)
	return err
}

// runConfigGenerate emits a bundled config verbatim - the built-in default, or
// a named preset with --preset - to stdout or to --output. Comments survive
// because the embedded file is copied as-is rather than re-serialized.
func runConfigGenerate(_ context.Context, cmd *cli.Command) error {
	name := "default.toml"
	preset := cmd.String("preset")
	if preset != "" {
		name = preset + ".toml"
	}
	data, err := config.Builtin(name)
	if err != nil {
		// Only a missing file means "unknown preset"; surface anything else as-is
		// rather than mislabeling a real read error.
		if errors.Is(err, fs.ErrNotExist) {
			return fmt.Errorf("unknown preset %q (available: %s)",
				preset, strings.Join(config.Presets(), ", "))
		}
		return err
	}

	output := cmd.String("output")
	if output == "" {
		_, err = cmd.Root().Writer.Write(data)
		return err
	}

	if err := writeConfigFile(output, data, cmd.Bool("force")); err != nil {
		return err
	}
	fprintf(cmd.Root().ErrWriter, "peep: wrote %s\n", output)
	return nil
}

// writeConfigFile writes data to path. Without force it uses O_EXCL so the
// "create only if absent" check is atomic - no Stat/Write race, and a symlinked
// target cannot be silently overwritten. With force it overwrites the path.
func writeConfigFile(path string, data []byte, force bool) error {
	if force {
		// #nosec G306 -- a peep config is meant to be world-readable: it is read
		// at login, possibly as another user, and holds no secrets.
		return os.WriteFile(path, data, 0o644)
	}
	// #nosec G302,G304 -- 0644 is intentional (non-secret config); path is the
	// user's own --output argument.
	f, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o644)
	if err != nil {
		if errors.Is(err, fs.ErrExist) {
			return fmt.Errorf("%s already exists (use --force to overwrite)", path)
		}
		return err
	}
	if _, err := f.Write(data); err != nil {
		_ = f.Close()
		return err
	}
	return f.Close()
}

// effectiveTOML serializes the rendered fields of a resolved config back to
// TOML, so `config show` prints exactly what peep merged. A field's format
// appears only when set in config; the built-in default carries none (formats
// come from each field's DefaultFormat at render time).
func effectiveTOML(cfg config.Config) ([]byte, error) {
	doc := map[string]any{
		"separator":     cfg.Separator,
		"palette":       cfg.Palette,
		"fields":        cfg.Fields,
		"margin_top":    cfg.MarginTop,
		"margin_bottom": cfg.MarginBottom,
	}
	// The adaptive targets appear only when set, so a plain config stays clean.
	if cfg.PaletteDark != "" {
		doc["palette_dark"] = cfg.PaletteDark
	}
	if cfg.PaletteLight != "" {
		doc["palette_light"] = cfg.PaletteLight
	}
	for _, name := range cfg.Fields {
		tbl := map[string]any{}
		for k, v := range cfg.FieldConf[name].Options {
			tbl[k] = v
		}
		doc[name] = tbl
	}
	var buf bytes.Buffer
	if err := toml.NewEncoder(&buf).Encode(doc); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}
