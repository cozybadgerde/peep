package field

import "github.com/shirou/gopsutil/v4/mem"

// memoryField reports RAM usage. Variables: {used} {free} {total} {percent}.
type memoryField struct{}

func init() { Register("memory", func() Field { return memoryField{} }) }

func (memoryField) Key() string { return "memory" }

func (memoryField) DefaultFormat() string { return "{icon} {used}/{total}" }

func (memoryField) Vars(_ Context) (map[string]string, error) {
	vm, err := mem.VirtualMemory()
	if err != nil {
		return nil, err
	}
	// Available is the practical "free" on modern systems; fall back to Free
	// where the kernel doesn't report it.
	free := vm.Available
	if free == 0 {
		free = vm.Free
	}
	return map[string]string{
		"used":    humanizeBytes(vm.Used),
		"free":    humanizeBytes(free),
		"total":   humanizeBytes(vm.Total),
		"percent": percent(vm.UsedPercent),
	}, nil
}
