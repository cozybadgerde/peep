package main

import (
	"context"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/charmbracelet/lipgloss"
	"github.com/urfave/cli/v3"

	"github.com/cozybadgerde/peep/internal/config"
	"github.com/cozybadgerde/peep/internal/field"
	"github.com/cozybadgerde/peep/internal/palette"
	"github.com/cozybadgerde/peep/internal/render"
)

// runRender is the default action: it renders the field line. A failure to load
// config is fatal; a single broken field, an unknown palette, or a stray probe
// error warns on stderr and the line renders without that piece.
func runRender(_ context.Context, cmd *cli.Command) error {
	// A leftover positional argument means a mistyped subcommand; surface it
	// rather than silently rendering.
	if cmd.Args().Present() {
		return fmt.Errorf("unexpected argument %q", cmd.Args().First())
	}

	out := cmd.Root().Writer
	errOut := cmd.Root().ErrWriter

	cfg, err := config.Load(resolvedConfigPath(cmd))
	if err != nil {
		return err
	}

	// Load validated the palette name, so this lookup succeeds.
	pal, _ := palette.Get(resolvePalette(out, cfg, cmd.Bool("no-color")))
	// --no-color and NO_COLOR force monochrome regardless of the chosen palette.
	if cmd.Bool("no-color") || os.Getenv("NO_COLOR") != "" {
		pal = palette.None()
	}

	segs := buildSegments(cfg, errOut)

	// Compose the output as a slice of lines so features can prepend or append
	// their own. margin_top/margin_bottom pad the field line with blank lines;
	// both default to 0, leaving today's single-line output unchanged.
	lines := make([]string, 0, cfg.MarginTop+1+cfg.MarginBottom)
	for i := 0; i < cfg.MarginTop; i++ {
		lines = append(lines, "")
	}
	lines = append(lines, render.Line(segs, cfg.Separator, pal))
	for i := 0; i < cfg.MarginBottom; i++ {
		lines = append(lines, "")
	}
	fprintln(out, strings.Join(lines, "\n"))
	return nil
}

// buildSegments probes each configured field into a render Segment. A field
// whose probe fails warns on stderr and is dropped, so one broken probe never
// kills the whole line; an unknown name is skipped (Load already validated the
// list, this only guards a broken invariant).
func buildSegments(cfg config.Config, errOut io.Writer) []render.Segment {
	var segs []render.Segment
	for _, name := range cfg.Fields {
		f, ok := field.New(name)
		if !ok {
			continue
		}
		fc := cfg.FieldConf[name] // zero value when the field has no [name] table
		vars, err := f.Vars(field.Context{Options: fc.Options})
		if err != nil {
			fprintf(errOut, "peep: field %q: %v\n", name, err)
			continue
		}
		format := fc.Format
		if format == "" {
			format = f.DefaultFormat()
		}
		segs = append(segs, render.Segment{
			Icon:   fc.Icon,
			Format: format,
			Style:  fc.Style,
			Vars:   vars,
		})
	}
	return segs
}

// resolvePalette turns the configured palette name into a concrete one. Only
// the "adaptive" sentinel triggers terminal-background detection, and only when
// color is actually on - so a concrete palette never queries or touches the
// tty. When detection is skipped or the terminal does not answer, the dark
// palette is the fallback.
func resolvePalette(out io.Writer, cfg config.Config, noColor bool) string {
	if cfg.Palette != config.AdaptivePalette {
		return cfg.Palette
	}
	name := cfg.PaletteDark
	if useColor(out, noColor) && !lipgloss.NewRenderer(out).HasDarkBackground() {
		name = cfg.PaletteLight
	}
	return name
}
