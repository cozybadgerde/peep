package field

import "github.com/shirou/gopsutil/v4/disk"

// diskField reports usage for a mount point ("mount" option, default "/").
// Variables: {used} {free} {total} {percent} {mount}.
type diskField struct{}

func init() { Register("disk", func() Field { return diskField{} }) }

func (diskField) Key() string { return "disk" }

func (diskField) DefaultFormat() string { return "{icon} {used}/{total}" }

func (diskField) Keys() []string { return []string{"mount"} }

func (diskField) Vars(ctx Context) (map[string]string, error) {
	mount := optString(ctx.Options, "mount", "/")
	u, err := disk.Usage(mount)
	if err != nil {
		return nil, err
	}
	return map[string]string{
		"used":    humanizeBytes(u.Used),
		"free":    humanizeBytes(u.Free),
		"total":   humanizeBytes(u.Total),
		"percent": percent(u.UsedPercent),
		"mount":   mount,
	}, nil
}
