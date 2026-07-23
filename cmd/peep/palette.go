package main

import (
	"context"
	"fmt"
	"io"

	"github.com/charmbracelet/lipgloss"
	"github.com/muesli/termenv"
	"github.com/urfave/cli/v3"

	"github.com/cozybadgerde/peep/internal/palette"
)

// swatch is the colored block shown beside a color in `palette show`.
const swatch = "███"

// paletteCommand groups the subcommands for discovering the built-in palettes
// and their color names, so a user can learn what style colors exist without
// reading the source.
func paletteCommand() *cli.Command {
	return &cli.Command{
		Name:  "palette",
		Usage: "list palettes and their colors",
		Commands: []*cli.Command{
			{
				Name:   "list",
				Usage:  "list palette names",
				Action: runPaletteList,
			},
			{
				Name:          "show",
				Usage:         "show a palette's colors",
				ArgsUsage:     "<name>",
				Action:        runPaletteShow,
				ShellComplete: completePaletteNames,
			},
		},
	}
}

// runPaletteList prints the built-in palette names, one per line, in the sorted
// order Available returns. The plain output also feeds shell completion.
func runPaletteList(_ context.Context, cmd *cli.Command) error {
	for _, name := range palette.Available() {
		fprintln(cmd.Root().Writer, name)
	}
	return nil
}

// runPaletteShow prints one palette's colors in source order: a swatch (on a
// color-capable terminal), the color name, and its hex. The name is the style
// token a user types, so this answers "what can I set".
func runPaletteShow(_ context.Context, cmd *cli.Command) error {
	name := cmd.Args().First()
	if name == "" {
		return fmt.Errorf("palette show requires a palette name (available: %s)",
			palette.AvailableList())
	}
	pal, ok := palette.Get(name)
	if !ok {
		return fmt.Errorf("unknown palette %q (available: %s)",
			name, palette.AvailableList())
	}

	out := cmd.Root().Writer
	if len(pal.Order) == 0 {
		fprintf(out, "%s defines no colors (monochrome)\n", name)
		return nil
	}

	width := longestName(pal.Order)
	color := useColor(out, cmd.Bool("no-color"))
	renderer := lipgloss.NewRenderer(out)
	for _, c := range pal.Order {
		hex := pal.Colors[c]
		if color {
			block := renderer.NewStyle().Foreground(lipgloss.Color(hex)).Render(swatch)
			fprintf(out, "%s  %-*s  %s\n", block, width, c, hex)
			continue
		}
		fprintf(out, "%-*s  %s\n", width, c, hex)
	}
	return nil
}

// completePaletteNames lists the palette names as shell-completion candidates
// for `palette show <name>`, so the value the user types is completable.
func completePaletteNames(_ context.Context, cmd *cli.Command) {
	for _, name := range palette.Available() {
		fprintln(cmd.Root().Writer, name)
	}
}

// useColor reports whether to emit ANSI color to w. --no-color opts out
// explicitly; otherwise the renderer's profile reflects NO_COLOR, CLICOLOR, and
// whether w is a terminal. This is the single color-capability check, reused by
// any command that colors its own output.
func useColor(w io.Writer, noColor bool) bool {
	return !noColor && lipgloss.NewRenderer(w).ColorProfile() != termenv.Ascii
}

// longestName returns the width of the longest name, for column alignment.
func longestName(names []string) int {
	width := 0
	for _, n := range names {
		if len(n) > width {
			width = len(n)
		}
	}
	return width
}
