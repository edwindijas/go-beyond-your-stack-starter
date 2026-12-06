package catalogue

import (
	"strings"
	"testing"

	"pgregory.net/rapid"
)

// Feature: concept-comparison-snippets, Property 6: Relationship/learning-action/target consistency
// **Validates: Requirements 9.9, 9.10, 9.11, 9.12**

var propConsistencyRelationships = []string{RelEquivalent, RelSimilar, RelPartial, RelDifferent, RelNone}
var propConsistencyActions = []string{ActionIgnore, ActionAdapt, ActionAdaptAndFill, ActionNew, ActionReview}

func propConsistencyLangs() []Language {
	return []Language{{Name: "Golang", Key: "go"}, {Name: "Python", Key: "py"}}
}

func propConsistencyReg() Registry {
	return Registry{
		"go": {{ID: "go.arrays", Name: "Arrays", Description: "d"}},
		"py": {{ID: "py.list", Name: "List", Description: "d"}},
	}
}

// propConsistencyExpectError is the independent oracle: the fixed
// relationship to learning_action table (9.6, 9.7), the none/null-target
// biconditional (9.11), and the none requirements on action and overall (9.12).
func propConsistencyExpectError(rel, act string, hasTarget bool, overall float64) bool {
	want := map[string][]string{
		RelEquivalent: {ActionIgnore},
		RelSimilar:    {ActionAdapt},
		RelPartial:    {ActionAdaptAndFill},
		RelDifferent:  {ActionReview, ActionNew},
		RelNone:       {ActionNew},
	}
	follows := false
	for _, a := range want[rel] {
		if a == act {
			follows = true
		}
	}
	isNone := rel == RelNone
	return !follows ||
		isNone == hasTarget ||
		(isNone && (act != ActionNew || overall != 0))
}

func TestPropConsistencyRelationshipActionTarget(t *testing.T) {
	rapid.Check(t, func(t *rapid.T) {
		rel := rapid.SampledFrom(propConsistencyRelationships).Draw(t, "relationship")
		act := rapid.SampledFrom(propConsistencyActions).Draw(t, "learning_action")
		hasTarget := rapid.Bool().Draw(t, "hasTarget")

		// Scores are multiples of 0.01, often all zero, so none with a
		// zero overall is reachable. overall always equals the mean, so no
		// overall-mismatch error can mask or fake the property.
		var v [7]float64
		if !rapid.Bool().Draw(t, "allZero") {
			for i := range v {
				v[i] = float64(rapid.IntRange(0, 100).Draw(t, "score")) / 100
			}
		}
		s := propScoreRangeScores(v)
		overall := Overall(s)

		m := Mapping{
			Source: "go.arrays", Scores: s, Overall: overall,
			Relationship: rel, LearningAction: act, RelationshipNote: "n",
		}
		if hasTarget {
			m.Target = strPtr("py.list")
		}
		back := Mapping{
			Source: "py.list", Target: strPtr("go.arrays"), Scores: propScoreRangeScores([7]float64{1, 1, 1, 1, 1, 1, 1}),
			Overall: 1, Relationship: RelEquivalent, LearningAction: ActionIgnore,
		}
		cmp := Comparison{"go": {"py": {m}}, "py": {"go": {back}}}

		issues := CheckComparison("c.json", "prog.arrays", cmp, propConsistencyLangs(), propConsistencyReg())
		got := false
		for _, is := range issues {
			if is.Severity == SeverityError && strings.Contains(is.Message, "go -> py[0]") {
				got = true
			}
			if strings.Contains(is.Message, "py -> go") && is.Severity == SeverityError {
				t.Fatalf("unexpected issue on the valid reverse mapping: %v", is)
			}
		}
		want := propConsistencyExpectError(rel, act, hasTarget, overall)
		if got != want {
			t.Fatalf("rel=%s action=%s target=%v overall=%v: got error=%v, want %v; issues: %v",
				rel, act, hasTarget, overall, got, want, issues)
		}
	})
}
