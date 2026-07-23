package field

import "testing"

func TestStaticVars(t *testing.T) {
	t.Run("value present", func(t *testing.T) {
		opts := map[string]any{"value": "production"}
		vars, err := staticField{key: "stage"}.Vars(Context{Options: opts})
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if vars["value"] != "production" {
			t.Errorf("value = %q, want %q", vars["value"], "production")
		}
	})

	t.Run("missing value errors", func(t *testing.T) {
		if _, err := (staticField{key: "stage"}).Vars(Context{}); err == nil {
			t.Error("expected error when value is unset, got nil")
		}
	})

	t.Run("empty value errors", func(t *testing.T) {
		opts := map[string]any{"value": ""}
		if _, err := (staticField{key: "stage"}).Vars(Context{Options: opts}); err == nil {
			t.Error("expected error when value is empty, got nil")
		}
	})
}

func TestStaticValidate(t *testing.T) {
	t.Run("value present is valid", func(t *testing.T) {
		opts := map[string]any{"value": "production"}
		if err := (staticField{key: "stage"}).Validate(Context{Options: opts}); err != nil {
			t.Errorf("Validate = %v, want nil", err)
		}
	})
	t.Run("missing value is invalid", func(t *testing.T) {
		if err := (staticField{key: "stage"}).Validate(Context{}); err == nil {
			t.Error("Validate = nil, want an error for a missing value")
		}
	})
}

func TestStaticKeys(t *testing.T) {
	f, _ := New("stage")
	k, ok := f.(Keyed)
	if !ok {
		t.Fatal("static field does not implement Keyed")
	}
	if got := k.Keys(); len(got) != 1 || got[0] != "value" {
		t.Errorf("Keys() = %v, want [value]", got)
	}
}

func TestStaticFieldsRegistered(t *testing.T) {
	for _, name := range staticNames {
		f, ok := New(name)
		if !ok {
			t.Errorf("static field %q is not registered", name)
			continue
		}
		if f.Key() != name {
			t.Errorf("Key() = %q, want %q", f.Key(), name)
		}
		if f.DefaultFormat() != "{icon} {value}" {
			t.Errorf("%s DefaultFormat() = %q, want %q", name, f.DefaultFormat(), "{icon} {value}")
		}
	}
}
