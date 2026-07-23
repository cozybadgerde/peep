package field

import "testing"

func TestTitleASCII(t *testing.T) {
	cases := map[string]string{
		"ubuntu": "Ubuntu",
		"debian": "Debian",
		"arch":   "Arch",
		"a":      "A",
		"":       "",
	}
	for in, want := range cases {
		if got := titleASCII(in); got != want {
			t.Errorf("titleASCII(%q) = %q, want %q", in, got, want)
		}
	}
}
