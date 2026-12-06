package catalogue

import (
	"fmt"
	"math"
	"strconv"
	"strings"
	"testing"

	"pgregory.net/rapid"
)

// Feature: concept-comparison-snippets, Property 4: Score range check
// **Validates: Requirements 7.1, 7.2, 7.3**

var propScoreRangeDims = []string{"purpose", "syntax", "semantics", "behaviour", "memory", "type_system", "runtime"}

func strPtr(s string) *string { return &s }

func propScoreRangeLangs() []Language { return []Language{{Name: "Golang", Key: "go"}} }

func propScoreRangeReg() Registry {
	return Registry{"go": {{ID: "go.slices", Name: "Slices", Description: "d"}}}
}

func propScoreRangeScores(v [7]float64) Scores {
	return Scores{Purpose: v[0], Syntax: v[1], Semantics: v[2], Behaviour: v[3], Memory: v[4], TypeSystem: v[5], Runtime: v[6]}
}

// propScoreRangeMapping builds a mapping that is valid except for its scores.
func propScoreRangeMapping(v [7]float64) Mapping {
	s := propScoreRangeScores(v)
	return Mapping{
		Source: "prog.arrays", Target: strPtr("go.slices"), Scores: s,
		Overall: 0.5, Relationship: "partial", LearningAction: "adapt_and_fill_gaps",
		RelationshipNote: "n",
	}
}

// propScoreRangeHasScoreIssue reports an error issue that is about a score.
func propScoreRangeHasScoreIssue(issues []Issue) bool {
	for _, is := range issues {
		if is.Severity == SeverityError && strings.Contains(is.Message, `score "`) {
			return true
		}
	}
	return false
}

func propScoreRangeInRange() *rapid.Generator[float64] {
	return rapid.Float64Range(0, 1)
}

func propScoreRangeOut() *rapid.Generator[float64] {
	return rapid.OneOf(
		rapid.Float64Range(-1e6, -1e-9),
		rapid.Float64Range(1.000000001, 1e6),
		rapid.Just(math.NaN()),
		rapid.Just(math.Inf(1)),
		rapid.Just(math.Inf(-1)),
	)
}

func propScoreRangeJSON(raw [7]string) []byte {
	var parts []string
	for i, d := range propScoreRangeDims {
		parts = append(parts, fmt.Sprintf("%q: %s", d, raw[i]))
	}
	return []byte(`{"prog": {"go": [{"source": "prog.arrays", "target": "go.slices", "scores": {` +
		strings.Join(parts, ", ") +
		`}, "overall_similarity": 0.5, "relationship": "partial", "learning_action": "adapt_and_fill_gaps", "relationship_note": "n"}]}}`)
}

func TestPropScoreRangeAllInRangeNoScoreError(t *testing.T) {
	rapid.Check(t, func(t *rapid.T) {
		var v [7]float64
		var raw [7]string
		for i := range v {
			v[i] = propScoreRangeInRange().Draw(t, "score")
			raw[i] = strconv.FormatFloat(v[i], 'g', -1, 64)
		}
		issues := CheckComparison("c.json", "prog.arrays", Comparison{"prog": {"go": {propScoreRangeMapping(v)}}}, propScoreRangeLangs(), propScoreRangeReg())
		if propScoreRangeHasScoreIssue(issues) {
			t.Fatalf("unexpected score error for %v: %v", v, issues)
		}
		bissues := CheckComparisonBytes("c.json", "prog.arrays", propScoreRangeJSON(raw), propScoreRangeLangs(), propScoreRangeReg())
		if propScoreRangeHasScoreIssue(bissues) {
			t.Fatalf("unexpected score error from bytes for %v: %v", raw, bissues)
		}
	})
}

// propScoreRangeNamesDim reports an error score issue that names dim.
func propScoreRangeNamesDim(issues []Issue, dim string) bool {
	for _, is := range issues {
		if is.Severity == SeverityError && strings.Contains(is.Message, `score "`+dim+`"`) {
			return true
		}
	}
	return false
}

func TestPropScoreRangeOutOfRangeReportsScoreError(t *testing.T) {
	rapid.Check(t, func(t *rapid.T) {
		var v [7]float64
		for i := range v {
			v[i] = propScoreRangeInRange().Draw(t, "score")
		}
		bad := rapid.IntRange(0, 6).Draw(t, "badIndex")
		v[bad] = propScoreRangeOut().Draw(t, "badScore")
		issues := CheckComparison("c.json", "prog.arrays", Comparison{"prog": {"go": {propScoreRangeMapping(v)}}}, propScoreRangeLangs(), propScoreRangeReg())
		if !propScoreRangeNamesDim(issues, propScoreRangeDims[bad]) {
			t.Fatalf("no score error for %s=%v: %v", propScoreRangeDims[bad], v[bad], issues)
		}
	})
}

func TestPropScoreRangeBytesOutOfRangeOrNonNumeric(t *testing.T) {
	rapid.Check(t, func(t *rapid.T) {
		var raw [7]string
		for i := range raw {
			raw[i] = strconv.FormatFloat(propScoreRangeInRange().Draw(t, "score"), 'g', -1, 64)
		}
		bad := rapid.IntRange(0, 6).Draw(t, "badIndex")
		raw[bad] = rapid.OneOf(
			rapid.Map(rapid.Float64Range(-1e6, -1e-9), propScoreRangeFmt),
			rapid.Map(rapid.Float64Range(1.000000001, 1e6), propScoreRangeFmt),
			rapid.SampledFrom([]string{`"0.5"`, `"high"`, `""`, `true`, `false`, `[]`, `{}`}),
		).Draw(t, "badRaw")
		issues := CheckComparisonBytes("c.json", "prog.arrays", propScoreRangeJSON(raw), propScoreRangeLangs(), propScoreRangeReg())
		if !propScoreRangeNamesDim(issues, propScoreRangeDims[bad]) {
			t.Fatalf("no score error for %s=%s: %v", propScoreRangeDims[bad], raw[bad], issues)
		}
	})
}

func propScoreRangeFmt(f float64) string { return strconv.FormatFloat(f, 'g', -1, 64) }
