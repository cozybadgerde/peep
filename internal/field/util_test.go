package field

import "testing"

func TestHumanizeBytes(t *testing.T) {
	cases := map[uint64]string{
		0:           "0B",
		512:         "512B",
		1024:        "1K",
		1536:        "1.5K",
		16777216:    "16M",
		17179869184: "16G", // 16 GiB
	}
	for in, want := range cases {
		if got := humanizeBytes(in); got != want {
			t.Errorf("humanizeBytes(%d) = %q, want %q", in, got, want)
		}
	}
}

func TestHumanizeDuration(t *testing.T) {
	cases := map[uint64]string{
		0:      "0m",
		420:    "7m",
		3600:   "1h",
		3660:   "1h 1m",
		90000:  "1d 1h", // minutes hidden once we're past a day
		273600: "3d 4h",
	}
	for in, want := range cases {
		if got := humanizeDuration(in); got != want {
			t.Errorf("humanizeDuration(%d) = %q, want %q", in, got, want)
		}
	}
}

func TestOptString(t *testing.T) {
	opts := map[string]any{"format": "{used}", "n": 5}
	if got := optString(opts, "format", "def"); got != "{used}" {
		t.Errorf("present: got %q", got)
	}
	if got := optString(opts, "missing", "def"); got != "def" {
		t.Errorf("missing: got %q", got)
	}
	if got := optString(opts, "n", "def"); got != "def" {
		t.Errorf("non-string falls back: got %q", got)
	}
	if got := optString(nil, "x", "def"); got != "def" {
		t.Errorf("nil map: got %q", got)
	}
}

func TestPercent(t *testing.T) {
	if got := percent(74.6); got != "75%" {
		t.Errorf("percent(74.6) = %q, want 75%%", got)
	}
	if got := percent(12.0); got != "12%" {
		t.Errorf("percent(12.0) = %q, want 12%%", got)
	}
}
