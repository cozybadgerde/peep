package main

import (
	"bytes"
	"context"
	"strings"
	"testing"
)

// run drives a fresh app with captured writers, returning stdout and the error.
func run(t *testing.T, args ...string) (string, error) {
	t.Helper()
	var out, errOut bytes.Buffer
	app := newApp()
	app.Writer = &out
	app.ErrWriter = &errOut
	err := app.Run(context.Background(), append([]string{"peep"}, args...))
	return out.String(), err
}

func TestVersionPrints(t *testing.T) {
	// Both the flag and the subcommand must print the same "peep <version>".
	for _, tc := range []struct {
		name string
		args []string
	}{
		{"flag", []string{"--version"}},
		{"subcommand", []string{"version"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			out, err := run(t, tc.args...)
			if err != nil {
				t.Fatalf("Run = %v, want nil", err)
			}
			want := "peep " + version
			if strings.TrimSpace(out) != want {
				t.Errorf("output = %q, want %q", strings.TrimSpace(out), want)
			}
		})
	}
}

func TestHelpListsCommands(t *testing.T) {
	out, err := run(t, "--help")
	if err != nil {
		t.Fatalf("Run = %v, want nil", err)
	}
	if !strings.Contains(out, "version") {
		t.Errorf("help output does not list the version command:\n%s", out)
	}
}

func TestUnknownArgErrors(t *testing.T) {
	_, err := run(t, "bogus")
	if err == nil {
		t.Fatal("Run = nil, want error for unexpected argument")
	}
	if !strings.Contains(err.Error(), "unexpected argument") {
		t.Errorf("error = %q, want it to mention an unexpected argument", err)
	}
}
