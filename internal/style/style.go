// Package style parses space-separated style tokens (e.g. "bold pink") into a
// Lip Gloss style. Attribute tokens (bold, italic, ...) toggle text effects;
// any other token is a color, resolved against the active palette first, then
// standard ANSI names, then taken literally as a hex or 256-color value. A
// color may carry an "fg:" (default) or "bg:" prefix.
package style

import (
	"strings"

	"github.com/charmbracelet/lipgloss"

	"github.com/cozybadgerde/peep/internal/palette"
)

// ansiNames maps the 16 standard ANSI color names to the numeric strings
// lipgloss.Color understands, so "blue" works without a palette.
var ansiNames = map[string]string{
	"black": "0", "red": "1", "green": "2", "yellow": "3",
	"blue": "4", "magenta": "5", "cyan": "6", "white": "7",
	"brightblack": "8", "gray": "8", "grey": "8",
	"brightred": "9", "brightgreen": "10", "brightyellow": "11",
	"brightblue": "12", "brightmagenta": "13", "brightcyan": "14",
	"brightwhite": "15",
}

// Parse builds a Lip Gloss style from tokens. The bool reports whether any
// token took effect; when false the caller should leave the text untouched
// rather than wrap it in an empty style.
func Parse(tokens string, pal palette.Palette) (lipgloss.Style, bool) {
	st := lipgloss.NewStyle()
	styled := false
	for _, tok := range strings.Fields(tokens) {
		switch tok {
		case "bold":
			st, styled = st.Bold(true), true
		case "italic":
			st, styled = st.Italic(true), true
		case "underline":
			st, styled = st.Underline(true), true
		case "dimmed", "faint":
			st, styled = st.Faint(true), true
		case "strikethrough":
			st, styled = st.Strikethrough(true), true
		default:
			name, background := tok, false
			switch {
			case strings.HasPrefix(tok, "bg:"):
				name, background = tok[len("bg:"):], true
			case strings.HasPrefix(tok, "fg:"):
				name = tok[len("fg:"):]
			}
			hex := resolveColor(name, pal)
			if hex == "" {
				continue // unknown token degrades to no-op
			}
			if background {
				st = st.Background(lipgloss.Color(hex))
			} else {
				st = st.Foreground(lipgloss.Color(hex))
			}
			styled = true
		}
	}
	return st, styled
}

// Apply styles text per tokens, returning it unchanged when nothing applies.
func Apply(text, tokens string, pal palette.Palette) string {
	st, ok := Parse(tokens, pal)
	if !ok {
		return text
	}
	return st.Render(text)
}

// resolveColor turns a color name into a value lipgloss.Color accepts: a
// palette hex, an ANSI name's number, or a literal hex / 256-color number.
// Returns "" when the token names no color.
func resolveColor(name string, pal palette.Palette) string {
	if hex := pal.Color(name); hex != "" {
		return hex
	}
	if n, ok := ansiNames[name]; ok {
		return n
	}
	if strings.HasPrefix(name, "#") || isNumeric(name) {
		return name
	}
	return ""
}

func isNumeric(s string) bool {
	if s == "" {
		return false
	}
	for _, r := range s {
		if r < '0' || r > '9' {
			return false
		}
	}
	return true
}
