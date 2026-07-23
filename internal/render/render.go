// Package render turns each field's variables into a styled segment and joins
// them into the final one-line string.
package render

import (
	"strings"

	"github.com/cozybadgerde/peep/internal/palette"
	"github.com/cozybadgerde/peep/internal/style"
)

// Segment is one field ready to render: its format string, the resolved icon
// and variable values to substitute, and the style tokens to apply.
type Segment struct {
	Icon   string
	Format string
	Style  string
	Vars   map[string]string
}

// Line renders each segment's format and joins them with sep. Within a format,
// {icon} and each {var} are substituted, then leading and trailing whitespace
// is trimmed (so an empty icon leaves no gap, while spacing inside the format
// is kept), and the style is applied. An empty palette is monochrome: styling
// is skipped entirely. Segments that render to nothing are dropped so the
// separator never wraps a blank.
func Line(segs []Segment, sep string, pal palette.Palette) string {
	parts := make([]string, 0, len(segs))
	for _, s := range segs {
		text := strings.TrimSpace(substitute(s.Format, s.Icon, s.Vars))
		if text == "" {
			continue
		}
		if !pal.Empty() {
			text = style.Apply(text, s.Style, pal)
		}
		parts = append(parts, text)
	}
	return strings.Join(parts, sep)
}

func substitute(format, icon string, vars map[string]string) string {
	pairs := make([]string, 0, 2+2*len(vars))
	pairs = append(pairs, "{icon}", icon)
	for k, v := range vars {
		pairs = append(pairs, "{"+k+"}", v)
	}
	return strings.NewReplacer(pairs...).Replace(format)
}
