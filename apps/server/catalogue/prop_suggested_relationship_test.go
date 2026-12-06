package catalogue

import (
	"testing"

	"pgregory.net/rapid"
)

// propSugExpected classifies an overall score given in hundredths, using
// integer arithmetic so no floating-point boundary error is involved.
func propSugExpected(h int) string {
	switch {
	case h >= 90:
		return RelEquivalent
	case h >= 70:
		return RelSimilar
	case h >= 40:
		return RelPartial
	case h >= 10:
		return RelDifferent
	default:
		return RelNone
	}
}

// Feature: concept-comparison-snippets, Property 3: Suggested relationship matches the documented ranges
// **Validates: Requirements 9.3**
func TestPropSuggestedRelationshipMatchesRanges(t *testing.T) {
	rapid.Check(t, func(t *rapid.T) {
		// Two-decimal granularity over [0.00, 1.00]; biased towards boundaries.
		h := rapid.OneOf(
			rapid.IntRange(0, 100),
			rapid.SampledFrom([]int{0, 9, 10, 39, 40, 69, 70, 89, 90, 100}),
		).Draw(t, "hundredths")
		overall := float64(h) / 100

		got := SuggestedRelationship(overall)
		want := propSugExpected(h)
		if got != want {
			t.Fatalf("SuggestedRelationship(%v) = %q, want %q", overall, got, want)
		}
	})
}

func TestSuggestedRelationshipBoundaries(t *testing.T) {
	cases := []struct {
		overall float64
		want    string
	}{
		{0.00, RelNone}, {0.09, RelNone},
		{0.10, RelDifferent}, {0.39, RelDifferent},
		{0.40, RelPartial}, {0.69, RelPartial},
		{0.70, RelSimilar}, {0.89, RelSimilar},
		{0.90, RelEquivalent}, {1.00, RelEquivalent},
	}
	for _, c := range cases {
		if got := SuggestedRelationship(c.overall); got != c.want {
			t.Errorf("SuggestedRelationship(%v) = %q, want %q", c.overall, got, c.want)
		}
	}
}
