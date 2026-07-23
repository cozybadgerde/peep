package field

import "github.com/shirou/gopsutil/v4/host"

// uptimeField reports how long the machine has been up.
type uptimeField struct{}

func init() { Register("uptime", func() Field { return uptimeField{} }) }

func (uptimeField) Key() string { return "uptime" }

func (uptimeField) DefaultFormat() string { return "{icon} {value}" }

func (uptimeField) Vars(_ Context) (map[string]string, error) {
	up, err := host.Uptime()
	if err != nil {
		return nil, err
	}
	return map[string]string{"value": humanizeDuration(up)}, nil
}
