package catalogue

import (
	"strings"
	"testing"

	"pgregory.net/rapid"
)

// Feature: concept-comparison-snippets, Property 7: Out-of-range relationship needs a note
// **Validates: Requirements 9.8**
func TestPropOutOfRangeRelationshipNeedsNote(t *testing.T) {
	langs := []Language{{Name: "A", Key: "a"}, {Name: "B", Key: "b"}}
	reg := Registry{
		"a": {{ID: "a.x", Name: "X", Description: "x"}},
		"b": {{ID: "b.y", Name: "Y", Description: "y"}},
	}
	rels := []string{RelEquivalent, RelSimilar, RelPartial, RelDifferent, RelNone}

	rapid.Check(t, func(t *rapid.T) {
		h := rapid.OneOf(
			rapid.IntRange(0, 100),
			rapid.SampledFrom([]int{0, 9, 10, 39, 40, 69, 70, 89, 90, 100}),
		).Draw(t, "hundredths")
		v := float64(h) / 100
		s := Scores{v, v, v, v, v, v, v}
		overall := Overall(s)

		rel := rapid.SampledFrom(rels).Draw(t, "relationship")
		if rel == SuggestedRelationship(overall) {
			t.Skip("relationship matches the suggested range")
		}
		note := rapid.OneOf(
			rapid.Just(""),
			rapid.StringMatching(`[a-z]{1,10}( [a-z]{1,10}){0,5}`),
		).Draw(t, "note")

		target := "b.y"
		m := Mapping{
			Source: "a.x", Target: &target, Scores: s, Overall: overall,
			Relationship: rel, LearningAction: ActionReview, RelationshipNote: note,
		}
		// The reverse direction is in range, so it never warns.
		base := Scores{0.5, 0.5, 0.5, 0.5, 0.5, 0.5, 0.5}
		src := "a.x"
		back := Mapping{
			Source: "b.y", Target: &src, Scores: base, Overall: Overall(base),
			Relationship: RelPartial, LearningAction: ActionAdaptAndFill,
		}
		cmp := Comparison{
			"a": {"b": {m}},
			"b": {"a": {back}},
		}

		warned := false
		for _, is := range CheckComparison("basic/c/comparison.json", "c", cmp, langs, reg) {
			if is.Severity == SeverityWarning {
				warned = true
			}
		}
		wantWarn := strings.TrimSpace(note) == ""
		if warned != wantWarn {
			t.Fatalf("overall %v relationship %q note %q: warned = %v, want %v",
				overall, rel, note, warned, wantWarn)
		}
	})
}
