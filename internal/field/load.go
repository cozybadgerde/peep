package field

import (
	"fmt"

	"github.com/shirou/gopsutil/v4/load"
)

// loadField reports the 1/5/15-minute load averages as separate variables.
type loadField struct{}

func init() { Register("load", func() Field { return loadField{} }) }

func (loadField) Key() string { return "load" }

func (loadField) DefaultFormat() string { return "{icon} {load1} {load5} {load15}" }

func (loadField) Vars(_ Context) (map[string]string, error) {
	avg, err := load.Avg()
	if err != nil {
		return nil, err
	}
	return map[string]string{
		"load1":  fmt.Sprintf("%.2f", avg.Load1),
		"load5":  fmt.Sprintf("%.2f", avg.Load5),
		"load15": fmt.Sprintf("%.2f", avg.Load15),
	}, nil
}
