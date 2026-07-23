package field

import "testing"

func TestShortName(t *testing.T) {
	cases := map[string]string{
		"box.example.com": "box",
		"box.local":       "box",
		"box":             "box",
		"":                "",
	}
	for in, want := range cases {
		if got := shortName(in); got != want {
			t.Errorf("shortName(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestHostKeys(t *testing.T) {
	f, _ := New("host")
	k, ok := f.(Keyed)
	if !ok {
		t.Fatal("host field does not implement Keyed")
	}
	if got := k.Keys(); len(got) != 1 || got[0] != "form" {
		t.Errorf("Keys() = %v, want [form]", got)
	}
}

func TestHostValidate(t *testing.T) {
	f, _ := New("host")
	v, ok := f.(Validator)
	if !ok {
		t.Fatal("host field does not implement Validator")
	}

	valid := []map[string]any{
		nil, // unset -> default short
		{"form": "short"},
		{"form": "full"},
	}
	for _, opts := range valid {
		if err := v.Validate(Context{Options: opts}); err != nil {
			t.Errorf("Validate(%v) = %v, want nil", opts, err)
		}
	}

	invalid := []map[string]any{
		{"form": "fqdn"},
		{"form": "long"},
	}
	for _, opts := range invalid {
		if err := v.Validate(Context{Options: opts}); err == nil {
			t.Errorf("Validate(%v) = nil, want error", opts)
		}
	}
}
