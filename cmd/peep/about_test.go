package main

import (
	"strings"
	"testing"
)

func TestAbout(t *testing.T) {
	out, err := run(t, "about")
	if err != nil {
		t.Fatalf("run = %v, want nil", err)
	}
	for _, want := range []string{
		"peep",
		"Minimalist system info for cozy shells.",
		homepageURL,
		issuesURL,
		contactMail,
		"BSD 3-Clause",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("about output missing %q:\n%s", want, out)
		}
	}
}
