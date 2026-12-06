package catalogue

import (
	"math"
	"strings"
	"testing"

	"pgregory.net/rapid"
)

// Feature: concept-comparison-snippets, Property 5: Overall-similarity consistency check
//
// For any mapping, CheckComparison reports an issue if and only if its stated
// overall_similarity differs from Overall(scores) by more than 0.005.
//
// **Validates: Requirements 8.2**

func propOverallConsistencyMapping(s Scores, stated float64) Mapping {
	tgt := "go.slices"
	return Mapping{
		Source: "prog.arrays", Target: &tgt, Scores: s,
		Overall: stated, Relationship: RelPartial, LearningAction: ActionAdaptAndFill,
		RelationshipNote: "n",
	}
}

// propOverallConsistencyIssues runs CheckComparison on a single-mapping
// comparison. The fixture has unrelated structural issues (it is not a full
// matrix), so callers look only for the overall-similarity mismatch issue.
func propOverallConsistencyIssues(m Mapping) []Issue {
	langs := []Language{{Name: "Golang", Key: "go"}}
	reg := Registry{"go": {{ID: "go.slices", Name: "Slices", Description: "d"}}}
	cmp := Comparison{"prog": {"go": {m}}}
	return CheckComparison("c/comparison.json", "c", cmp, langs, reg)
}

// propOverallConsistencyMismatch reports an overall-similarity mismatch issue.
func propOverallConsistencyMismatch(issues []Issue) bool {
	for _, is := range issues {
		if is.Severity != SeverityWarning && strings.Contains(is.Message, "differs from the mean") {
			return true
		}
	}
	return false
}

func TestPropOverallConsistencyIffBeyondTolerance(t *testing.T) {
	rapid.Check(t, func(t *rapid.T) {
		// Scores in hundredths and the stated value in thousandths keep the
		// expected difference exact: Overall is a whole number of hundredths,
		// so the difference in thousandths is an integer and the 0.005
		// boundary (5 thousandths) is hit exactly.
		var h [7]int
		for i := range h {
			h[i] = rapid.IntRange(0, 100).Draw(t, "hundredths")
		}
		s := Scores{
			Purpose: float64(h[0]) / 100, Syntax: float64(h[1]) / 100, Semantics: float64(h[2]) / 100,
			Behaviour: float64(h[3]) / 100, Memory: float64(h[4]) / 100,
			TypeSystem: float64(h[5]) / 100, Runtime: float64(h[6]) / 100,
		}
		want := int(math.Round(Overall(s) * 1000))
		// Bias the draw towards the tolerance boundary.
		k := rapid.OneOf(
			rapid.IntRange(0, 1000),
			rapid.IntRange(want-8, want+8),
		).Draw(t, "stated_thousandths")
		if k < 0 || k > 1000 {
			t.Skip()
		}
		stated := float64(k) / 1000

		issues := propOverallConsistencyIssues(propOverallConsistencyMapping(s, stated))
		diff := k - want
		if diff < 0 {
			diff = -diff
		}
		expect := diff > 5
		if got := propOverallConsistencyMismatch(issues); got != expect {
			t.Fatalf("scores %+v (Overall %v), stated %v: mismatch issue = %v, want %v; issues: %v",
				s, Overall(s), stated, got, expect, issues)
		}
	})
}

// A score or stated overall that is already invalid skips the consistency
// check, so no mismatch issue is added on top of the range issue.
func TestPropOverallConsistencySkippedWhenInputInvalid(t *testing.T) {
	rapid.Check(t, func(t *rapid.T) {
		bad := rapid.OneOf(
			rapid.Float64Range(-1e6, -1e-9),
			rapid.Float64Range(1.000000001, 1e6),
			rapid.Just(math.NaN()),
			rapid.Just(math.Inf(1)),
			rapid.Just(math.Inf(-1)),
		)
		good := rapid.Float64Range(0, 1)
		s := Scores{
			Purpose: good.Draw(t, "p"), Syntax: good.Draw(t, "sy"), Semantics: good.Draw(t, "se"),
			Behaviour: good.Draw(t, "b"), Memory: good.Draw(t, "m"),
			TypeSystem: good.Draw(t, "ty"), Runtime: good.Draw(t, "r"),
		}
		stated := good.Draw(t, "stated")
		if rapid.Bool().Draw(t, "bad_score") {
			p := &s.Purpose
			switch rapid.IntRange(0, 6).Draw(t, "dim") {
			case 1:
				p = &s.Syntax
			case 2:
				p = &s.Semantics
			case 3:
				p = &s.Behaviour
			case 4:
				p = &s.Memory
			case 5:
				p = &s.TypeSystem
			case 6:
				p = &s.Runtime
			}
			*p = bad.Draw(t, "bad")
		} else {
			stated = bad.Draw(t, "bad_overall")
		}
		issues := propOverallConsistencyIssues(propOverallConsistencyMapping(s, stated))
		if propOverallConsistencyMismatch(issues) {
			t.Fatalf("scores %+v, stated %v: mismatch reported although an input is invalid: %v", s, stated, issues)
		}
	})
}
