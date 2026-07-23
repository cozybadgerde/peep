package config

import (
	"encoding/json"
	"os"
	"path/filepath"
	"sort"
	"testing"

	"github.com/cozybadgerde/peep/internal/field"
	"github.com/cozybadgerde/peep/internal/palette"
)

// The JSON Schema in schema/config.schema.json is hand-written and part of the
// stable 1.0 surface, so it can drift from peep's own validator as fields,
// palettes, or top-level keys change. These integration tests read the file
// from disk and pin its enums and table set to the same sources Load validates
// against, so a new field or palette that forgets the schema fails the build.

// schemaPath is the repo-root schema relative to this package directory.
const schemaPath = "../../schema/config.schema.json"

type schemaDoc struct {
	Properties map[string]struct {
		Enum  []string `json:"enum"`
		Items struct {
			Enum []string `json:"enum"`
		} `json:"items"`
	} `json:"properties"`
}

func loadSchema(t *testing.T) schemaDoc {
	t.Helper()
	raw, err := os.ReadFile(filepath.Clean(schemaPath))
	if err != nil {
		t.Fatalf("read schema: %v", err)
	}
	var doc schemaDoc
	if err := json.Unmarshal(raw, &doc); err != nil {
		t.Fatalf("parse schema: %v", err)
	}
	return doc
}

func sorted(s []string) []string {
	out := append([]string(nil), s...)
	sort.Strings(out)
	return out
}

func assertSameSet(t *testing.T, what string, got, want []string) {
	t.Helper()
	g, w := sorted(got), sorted(want)
	if len(g) != len(w) {
		t.Fatalf("%s: got %v, want %v", what, g, w)
	}
	for i := range g {
		if g[i] != w[i] {
			t.Fatalf("%s: got %v, want %v", what, g, w)
		}
	}
}

func TestSchemaTopLevelKeysMatch(t *testing.T) {
	doc := loadSchema(t)
	got := make([]string, 0, len(doc.Properties))
	for k := range doc.Properties {
		got = append(got, k)
	}
	// The schema's top-level properties are the non-field scalar keys plus one
	// table per known field name.
	want := append(KnownTopLevelKeys(), field.Available()...)
	assertSameSet(t, "schema top-level properties", got, want)
}

func TestSchemaFieldEnumMatches(t *testing.T) {
	doc := loadSchema(t)
	assertSameSet(t, "fields enum", doc.Properties["fields"].Items.Enum, field.Available())
}

func TestSchemaPaletteEnumMatches(t *testing.T) {
	doc := loadSchema(t)
	// palette accepts every concrete palette plus the "adaptive" mode.
	want := append(palette.Available(), "adaptive")
	assertSameSet(t, "palette enum", doc.Properties["palette"].Enum, want)
}
