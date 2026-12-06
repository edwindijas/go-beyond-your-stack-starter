package catalogue

import (
	"encoding/json"
	"fmt"
	"strings"
	"testing"

	"pgregory.net/rapid"
)

// propSchemaStringKeys, propSchemaArrayKeys and propSchemaEmptyableKeys group
// the concept fields by the kind of mutation that applies to them.
var (
	propSchemaStringKeys   = []string{"id", "name", "slug", "description", "level", "category"}
	propSchemaArrayKeys    = []string{"prerequisites", "learning_objectives", "sub_concepts", "related_concepts", "tags"}
	propSchemaNonEmptyList = []string{"learning_objectives", "tags"}
)

// propSchemaMutation describes one defect applied to a concept's raw JSON.
type propSchemaMutation struct {
	desc  string
	field string // field the issue must name
	apply func(raw map[string]any)
}

// propSchemaMutations lists every schema mutation that applies to a concept.
func propSchemaMutations() []propSchemaMutation {
	var ms []propSchemaMutation

	// Remove any required field.
	for _, k := range requiredKeys {
		k := k
		ms = append(ms, propSchemaMutation{"remove " + k, k, func(raw map[string]any) { delete(raw, k) }})
	}

	// Replace any field with a value of the wrong type.
	for _, k := range propSchemaStringKeys {
		k := k
		ms = append(ms, propSchemaMutation{"number for " + k, k, func(raw map[string]any) { raw[k] = 42 }})
	}
	for _, k := range propSchemaArrayKeys {
		k := k
		ms = append(ms, propSchemaMutation{"string for " + k, k, func(raw map[string]any) { raw[k] = "text" }})
	}
	ms = append(ms, propSchemaMutation{"number for parent_id", "parent_id", func(raw map[string]any) { raw["parent_id"] = 42 }})

	// Empty a required string.
	for _, k := range propSchemaStringKeys {
		k := k
		ms = append(ms, propSchemaMutation{"empty " + k, k, func(raw map[string]any) { raw[k] = "" }})
	}

	// Empty learning_objectives or tags.
	for _, k := range propSchemaNonEmptyList {
		k := k
		ms = append(ms, propSchemaMutation{"empty list " + k, k, func(raw map[string]any) { raw[k] = []string{} }})
	}

	// Level outside the three Levels (non-empty, so the enum check applies).
	ms = append(ms, propSchemaMutation{"invalid level", "level", func(raw map[string]any) { raw["level"] = "expert" }})

	// Unknown field.
	ms = append(ms, propSchemaMutation{"unknown field", "extra_field", func(raw map[string]any) { raw["extra_field"] = "x" }})

	return ms
}

// propSchemaIssuesFor loads and validates root and returns all issues.
func propSchemaIssues(root string) []Issue {
	entries, issues := Load(root)
	return append(issues, ValidateEntries(entries)...)
}

// TestPropSchemaMutationsAreReported checks Property 4: any single schema
// mutation of a valid concept yields an issue naming the file and the field.
//
// **Validates: Requirements 3.1, 3.2, 3.3, 3.4, 3.5, 3.6, 3.7, 9.3, 9.4, 9.6**
func TestPropSchemaMutationsAreReported(t *testing.T) {
	mutations := propSchemaMutations()
	rapid.Check(t, func(t *rapid.T) {
		entries := genValidCatalogue(8).Draw(t, "catalogue")
		i := rapid.IntRange(0, len(entries)-1).Draw(t, "entry")
		m := rapid.SampledFrom(mutations).Draw(t, "mutation")

		root, cleanup, err := genWriteTempCatalogue(entries)
		if err != nil {
			t.Fatalf("write catalogue: %v", err)
		}
		defer cleanup()

		// Sanity: the unmutated catalogue is clean.
		if issues := propSchemaIssues(root); len(issues) != 0 {
			t.Fatalf("valid catalogue has issues: %v", issues)
		}

		data, err := genMarshalConcept(entries[i].Concept)
		if err != nil {
			t.Fatalf("marshal: %v", err)
		}
		var raw map[string]any
		if err := json.Unmarshal(data, &raw); err != nil {
			t.Fatalf("unmarshal: %v", err)
		}
		m.apply(raw)
		mutated, err := json.MarshalIndent(raw, "", "  ")
		if err != nil {
			t.Fatalf("marshal mutated: %v", err)
		}
		if err := genWriteFile(root, entries[i].Path, mutated); err != nil {
			t.Fatalf("write mutated: %v", err)
		}

		path := entries[i].Path
		quoted := fmt.Sprintf("%q", m.field)
		issues := propSchemaIssues(root)
		for _, is := range issues {
			if is.Path == path && strings.Contains(is.Message, quoted) {
				return
			}
		}
		t.Fatalf("mutation %q on %s: no issue names the file and field %s; issues: %v", m.desc, path, quoted, issues)
	})
}
