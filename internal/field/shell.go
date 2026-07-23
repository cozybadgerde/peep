package field

import (
	"fmt"
	"os"
	"path/filepath"
)

// shellField reports the basename of the login shell from $SHELL.
type shellField struct{}

func init() { Register("shell", func() Field { return shellField{} }) }

func (shellField) Key() string { return "shell" }

func (shellField) DefaultFormat() string { return "{icon} {value}" }

func (shellField) Vars(_ Context) (map[string]string, error) {
	sh := os.Getenv("SHELL")
	if sh == "" {
		return nil, fmt.Errorf("$SHELL not set")
	}
	return map[string]string{"value": filepath.Base(sh)}, nil
}
