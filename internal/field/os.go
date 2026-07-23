package field

import (
	"strings"

	"github.com/shirou/gopsutil/v4/host"
)

// osField reports the OS name and version as separate variables.
type osField struct{}

func init() { Register("os", func() Field { return osField{} }) }

func (osField) Key() string { return "os" }

func (osField) DefaultFormat() string { return "{icon} {name} {version}" }

func (osField) Vars(_ Context) (map[string]string, error) {
	info, err := host.Info()
	if err != nil {
		return nil, err
	}
	name, version := osNameVersion(info)
	return map[string]string{"name": name, "version": version}, nil
}

func osNameVersion(info *host.InfoStat) (name, version string) {
	if info.OS == "darwin" {
		return "macOS", info.PlatformVersion
	}
	if info.Platform != "" {
		return titleASCII(info.Platform), info.PlatformVersion
	}
	return info.OS, ""
}

// titleASCII upper-cases the first byte of an ASCII platform id (e.g. "ubuntu"
// -> "Ubuntu"). Platform ids from gopsutil are single lower-case ASCII tokens,
// so this avoids the deprecated strings.Title, which title-cases every word
// boundary and mishandles apostrophes and multibyte runes.
func titleASCII(s string) string {
	if s == "" {
		return s
	}
	return strings.ToUpper(s[:1]) + s[1:]
}
