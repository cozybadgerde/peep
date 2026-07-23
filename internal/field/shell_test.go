package field

import "testing"

func TestShellVars(t *testing.T) {
	t.Run("basename of $SHELL", func(t *testing.T) {
		t.Setenv("SHELL", "/usr/local/bin/zsh")
		vars, err := shellField{}.Vars(Context{})
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if vars["value"] != "zsh" {
			t.Errorf("value = %q, want %q", vars["value"], "zsh")
		}
	})

	t.Run("unset $SHELL errors", func(t *testing.T) {
		t.Setenv("SHELL", "")
		if _, err := (shellField{}).Vars(Context{}); err == nil {
			t.Error("expected error when $SHELL is unset, got nil")
		}
	})
}
