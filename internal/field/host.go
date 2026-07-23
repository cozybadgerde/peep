package field

import (
	"errors"
	"strings"

	"github.com/shirou/gopsutil/v4/host"
)

// hostField reports the machine hostname. The "form" option chooses how much
// of the system-reported name to show: "short" (default) trims at the first
// dot, "full" emits it verbatim. Peep never resolves the name - it only
// presents what the host reports - so this stays a local, lookup-free probe.
// Variables: {value}.
type hostField struct{}

func init() { Register("host", func() Field { return hostField{} }) }

func (hostField) Key() string { return "host" }

func (hostField) DefaultFormat() string { return "{icon} {value}" }

func (hostField) Keys() []string { return []string{"form"} }

// Validate rejects an unknown "form" so a typo like form = "fqdn" surfaces at
// config-validate time rather than silently falling back to the short name.
func (hostField) Validate(ctx Context) error {
	switch optString(ctx.Options, "form", "short") {
	case "short", "full":
		return nil
	default:
		return errors.New(`form must be "short" or "full"`)
	}
}

func (hostField) Vars(ctx Context) (map[string]string, error) {
	info, err := host.Info()
	if err != nil {
		return nil, err
	}
	name := info.Hostname
	if optString(ctx.Options, "form", "short") == "short" {
		name = shortName(name)
	}
	return map[string]string{"value": name}, nil
}

// shortName trims a hostname at the first dot, leaving a name with no dot
// unchanged.
func shortName(name string) string {
	if i := strings.IndexByte(name, '.'); i >= 0 {
		return name[:i]
	}
	return name
}
