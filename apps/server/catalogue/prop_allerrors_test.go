package catalogue

import (
	"encoding/json"
	"fmt"
	"os"
	"strings"
	"testing"

	"pgregory.net/rapid"
)

// propAllErrorsDefect describes one single-file defect. breaksLoad is true when
// the defect makes Load drop the file (so Load must report it); otherwise the
// file still loads and Validate must report it.
type propAllErrorsDefect struct {
	name       string
	breaksLoad bool
	apply      func(m map[string]any) []byte // returns raw bytes to write; nil means marshal m
}

var propAllErrorsDefects = []propAllErrorsDefect{
	{"invalid-json", true, func(m map[string]any) []byte { return []byte("{ not json") }},
	{"missing-key", true, func(m map[string]any) []byte { delete(m, "tags"); return nil }},
	{"unknown-field", true, func(m map[string]any) []byte { m["extra_field"] = "x"; return nil }},
	{"wrong-type", true, func(m map[string]any) []byte { m["name"] = 42; return nil }},
	{"empty-tags", false, func(m map[string]any) []byte { m["tags"] = []string{}; return nil }},
	{"empty-objectives", false, func(m map[string]any) []byte { m["learning_objectives"] = []string{}; return nil }},
	{"long-description", false, func(m map[string]any) []byte {
		m["description"] = strings.Repeat("a", MaxDescriptionLength+1) + "."
		return nil
	}},
	{"empty-category", false, func(m map[string]any) []byte { m["category"] = ""; return nil }},
}

// Feature: programming-concepts-catalogue, Property 12: All errors are reported
//
// **Validates: Requirements 9.1, 9.17**
func TestPropAllErrorsAreReported(t *testing.T) {
	rapid.Check(t, func(t *rapid.T) {
		entries := genValidCatalogue(10).Draw(t, "catalogue")
		n := len(entries)

		// Choose k distinct files and one defect for each.
		k := rapid.IntRange(1, n).Draw(t, "k")
		chosen := rapid.SliceOfNDistinct(rapid.IntRange(0, n-1), k, k, func(i int) int { return i }).Draw(t, "files")
		defectOf := map[int]propAllErrorsDefect{}
		for _, i := range chosen {
			defectOf[i] = rapid.SampledFrom(propAllErrorsDefects).Draw(t, fmt.Sprintf("defect%d", i))
		}

		root, cleanup, err := genWriteTempCatalogue(entries)
		if err != nil {
			t.Fatalf("write catalogue: %v", err)
		}
		defer cleanup()

		// Apply the defects on disk.
		for i, d := range defectOf {
			data, err := genMarshalConcept(entries[i].Concept)
			if err != nil {
				t.Fatalf("marshal: %v", err)
			}
			var m map[string]any
			if err := json.Unmarshal(data, &m); err != nil {
				t.Fatalf("unmarshal: %v", err)
			}
			out := d.apply(m)
			if out == nil {
				if out, err = json.MarshalIndent(m, "", "  "); err != nil {
					t.Fatalf("marshal defect: %v", err)
				}
			}
			if err := os.WriteFile(root+"/"+entries[i].Path, out, 0o644); err != nil {
				t.Fatalf("write defect: %v", err)
			}
		}

		loaded, loadIssues := Load(root)
		all := append(append([]Issue{}, loadIssues...), ValidateEntries(loaded)...)
		reported := map[string]bool{}
		for _, is := range all {
			reported[is.Path] = true
		}
		loadedPaths := map[string]bool{}
		for _, e := range loaded {
			loadedPaths[e.Path] = true
		}

		for i, e := range entries {
			d, defective := defectOf[i]
			switch {
			case defective && !reported[e.Path]:
				t.Fatalf("defect %q in %s produced no issue", d.name, e.Path)
			case defective && d.breaksLoad && loadedPaths[e.Path]:
				t.Fatalf("defect %q in %s should not load", d.name, e.Path)
			case (!defective || !d.breaksLoad) && !loadedPaths[e.Path]:
				t.Fatalf("well-formed file %s was not returned by Load", e.Path)
			}
		}
	})
}
