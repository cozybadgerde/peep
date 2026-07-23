package field

import "testing"

func TestDiskKeys(t *testing.T) {
	f, _ := New("disk")
	k, ok := f.(Keyed)
	if !ok {
		t.Fatal("disk field does not implement Keyed")
	}
	if got := k.Keys(); len(got) != 1 || got[0] != "mount" {
		t.Errorf("Keys() = %v, want [mount]", got)
	}
}
