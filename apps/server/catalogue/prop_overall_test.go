package catalogue

import (
	"math"
	"testing"

	"pgregory.net/rapid"
)

// Feature: concept-comparison-snippets, Property 2: Overall similarity is the mean of the seven scores
//
// For any Scores with each dimension in [0, 1], Overall(scores) equals the
// arithmetic mean of the seven fields rounded to two decimal places, and is
// itself within [0, 1].
//
// **Validates: Requirements 8.1, 8.3**
func TestPropOverallIsMeanOfSevenScores(t *testing.T) {
	rapid.Check(t, func(t *rapid.T) {
		// Draw hundredths so the expected value can be computed exactly with
		// integers. sum/7 never has a fractional part of exactly .5, so there
		// are no rounding ties.
		var h [7]int
		for i := range h {
			h[i] = rapid.IntRange(0, 100).Draw(t, "hundredths")
		}
		sum := 0
		for _, v := range h {
			sum += v
		}
		want := float64((2*sum+7)/14) / 100

		s := Scores{
			Purpose:    float64(h[0]) / 100,
			Syntax:     float64(h[1]) / 100,
			Semantics:  float64(h[2]) / 100,
			Behaviour:  float64(h[3]) / 100,
			Memory:     float64(h[4]) / 100,
			TypeSystem: float64(h[5]) / 100,
			Runtime:    float64(h[6]) / 100,
		}
		got := Overall(s)

		if math.Abs(got-want) > 1e-9 {
			t.Fatalf("Overall(%+v) = %v, want %v", s, got, want)
		}
		if got < 0 || got > 1 {
			t.Fatalf("Overall(%+v) = %v, outside [0, 1]", s, got)
		}
	})

	// Also check arbitrary floats in [0, 1] against the unrounded mean.
	rapid.Check(t, func(t *rapid.T) {
		f := func() float64 { return rapid.Float64Range(0, 1).Draw(t, "score") }
		s := Scores{f(), f(), f(), f(), f(), f(), f()}
		mean := (s.Purpose + s.Syntax + s.Semantics + s.Behaviour + s.Memory + s.TypeSystem + s.Runtime) / 7
		got := Overall(s)
		if math.Abs(got-mean) > 0.005+1e-9 {
			t.Fatalf("Overall(%+v) = %v, mean %v differs by more than 0.005", s, got, mean)
		}
		if got < 0 || got > 1 {
			t.Fatalf("Overall(%+v) = %v, outside [0, 1]", s, got)
		}
	})
}
