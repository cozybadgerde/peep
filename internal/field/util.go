package field

import (
	"fmt"
	"strings"
)

// humanizeBytes renders a byte count as a compact human string (base 1024),
// e.g. 6685426483 -> "6.2G". Whole numbers drop the decimal: "16G".
func humanizeBytes(b uint64) string {
	const unit = 1024
	if b < unit {
		return fmt.Sprintf("%dB", b)
	}
	div, exp := uint64(unit), 0
	for n := b / unit; n >= unit; n /= unit {
		div *= unit
		exp++
	}
	val := float64(b) / float64(div)
	s := fmt.Sprintf("%.1f", val)
	s = strings.TrimSuffix(s, ".0")
	return s + string("KMGTPE"[exp])
}

// optString reads a string option from a field's TOML map, falling back to
// def when absent or not a string.
func optString(opts map[string]any, key, def string) string {
	if v, ok := opts[key].(string); ok && v != "" {
		return v
	}
	return def
}

// percent renders a usage percentage compactly, e.g. "38%".
func percent(p float64) string {
	return fmt.Sprintf("%.0f%%", p)
}

// humanizeDuration renders a second count as a compact uptime, showing the two
// most significant non-zero units, e.g. "3d 4h", "2h 5m", "7m".
func humanizeDuration(secs uint64) string {
	d := secs / 86400
	h := (secs % 86400) / 3600
	m := (secs % 3600) / 60

	var parts []string
	if d > 0 {
		parts = append(parts, fmt.Sprintf("%dd", d))
	}
	if h > 0 {
		parts = append(parts, fmt.Sprintf("%dh", h))
	}
	if m > 0 && d == 0 { // minutes only matter once we're under a day
		parts = append(parts, fmt.Sprintf("%dm", m))
	}
	if len(parts) == 0 {
		return "0m"
	}
	if len(parts) > 2 {
		parts = parts[:2]
	}
	return strings.Join(parts, " ")
}
