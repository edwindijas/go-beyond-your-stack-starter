package catalogue

import (
	"encoding/json"
	"testing"

	"pgregory.net/rapid"
)

var (
	mappingFields = map[string]bool{
		"source": true, "target": true, "scores": true, "overall_similarity": true,
		"relationship": true, "learning_action": true, "relationship_note": true,
	}
	snippetFields = map[string]bool{"language": true, "code": true, "description": true}
)

// genExtraKey draws a JSON key that is not in the allowed set.
func genExtraKey(allowed map[string]bool) *rapid.Generator[string] {
	return rapid.StringMatching(`[a-z][a-z_]{0,12}`).Filter(func(s string) bool { return !allowed[s] })
}

func unknownFieldsFixture() ([]Language, Registry) {
	langs := []Language{{Name: "Python", Key: "python"}, {Name: "Golang", Key: "go"}}
	reg := Registry{
		"python": {{ID: "python.alpha", Name: "Alpha", Description: "d"}},
		"go":     {{ID: "go.alpha", Name: "Alpha", Description: "d"}},
	}
	return langs, reg
}

// Feature: concept-comparison-snippets, Property 14: Unknown-field rejection
// **Validates: Requirements 4.9, 10.2, 12.5**
func TestPropUnknownFieldRejectionMapping(t *testing.T) {
	langs, reg := unknownFieldsFixture()
	ids := map[string]string{"python": "python.alpha", "go": "go.alpha"}
	pairs := [][2]string{{"python", "go"}, {"go", "python"}}

	rapid.Check(t, func(t *rapid.T) {
		build := func() map[string]map[string][]map[string]any {
			out := map[string]map[string][]map[string]any{}
			for _, p := range pairs {
				if out[p[0]] == nil {
					out[p[0]] = map[string][]map[string]any{}
				}
				out[p[0]][p[1]] = []map[string]any{{
					"source": ids[p[0]],
					"target": ids[p[1]],
					"scores": map[string]any{
						"purpose": 0.5, "syntax": 0.5, "semantics": 0.5, "behaviour": 0.5,
						"memory": 0.5, "type_system": 0.5, "runtime": 0.5,
					},
					"overall_similarity": 0.5,
					"relationship":       RelPartial,
					"learning_action":    ActionAdaptAndFill,
				}}
			}
			return out
		}
		check := func(v any) []Issue {
			data, err := json.Marshal(v)
			if err != nil {
				t.Fatal(err)
			}
			return CheckComparisonBytes("p/comparison.json", "c", data, langs, reg)
		}

		base := build()
		if issues := check(base); len(issues) != 0 {
			t.Fatalf("baseline has issues: %v", issues)
		}

		withNote := build()
		p := rapid.SampledFrom(pairs).Draw(t, "pair")
		m := withNote[p[0]][p[1]][0]
		m["relationship_note"] = rapid.StringMatching(`[a-z]{1,10}`).Draw(t, "note")
		if issues := check(withNote); len(issues) != 0 {
			t.Fatalf("relationship_note must be allowed: %v", issues)
		}

		extra := build()
		p = rapid.SampledFrom(pairs).Draw(t, "pair2")
		extra[p[0]][p[1]][0][genExtraKey(mappingFields).Draw(t, "key")] = rapid.SampledFrom([]any{"x", 1.0, true, nil}).Draw(t, "val")
		if issues := check(extra); len(issues) == 0 {
			t.Fatalf("extra mapping field was not reported: %+v", extra)
		}
	})
}

// Feature: concept-comparison-snippets, Property 14: Unknown-field rejection
// **Validates: Requirements 4.9, 10.2, 12.5**
func TestPropUnknownFieldRejectionSnippet(t *testing.T) {
	langs, _ := unknownFieldsFixture()

	rapid.Check(t, func(t *rapid.T) {
		build := func() map[string]map[string]any {
			out := map[string]map[string]any{}
			for _, l := range langs {
				out[l.Key] = map[string]any{"language": l.Key, "code": "print(1)", "description": "prints one"}
			}
			return out
		}
		check := func(v any) []Issue {
			data, err := json.Marshal(v)
			if err != nil {
				t.Fatal(err)
			}
			return CheckSnippetsBytes("p/snippets.json", data, langs)
		}

		if issues := check(build()); len(issues) != 0 {
			t.Fatalf("baseline has issues: %v", issues)
		}

		extra := build()
		k := rapid.SampledFrom([]string{"python", "go"}).Draw(t, "lang")
		extra[k][genExtraKey(snippetFields).Draw(t, "key")] = rapid.SampledFrom([]any{"x", 1.0, true, nil}).Draw(t, "val")
		if issues := check(extra); len(issues) == 0 {
			t.Fatalf("extra snippet field was not reported: %+v", extra)
		}
	})
}
