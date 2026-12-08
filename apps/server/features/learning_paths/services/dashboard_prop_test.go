package services

import (
	"testing"
	"time"

	"pgregory.net/rapid"
)

func TestBuildStreakProperties(t *testing.T) {
	today := day("2024-05-15")
	rapid.Check(t, func(t *rapid.T) {
		offsets := rapid.SliceOfN(rapid.IntRange(-3, 60), 0, 40).Draw(t, "offsets")
		in := make([]time.Time, len(offsets))
		set := map[time.Time]bool{}
		for i, o := range offsets {
			in[i] = today.AddDate(0, 0, -o)
			if o >= 0 {
				set[in[i]] = true
			}
		}
		got := buildStreak(in, today)

		if got.Current > got.Longest || got.Longest > len(set) {
			t.Fatalf("invariant broken: current=%d longest=%d distinct=%d", got.Current, got.Longest, len(set))
		}
		if (len(set) == 0) != (got.Longest == 0) || (len(set) == 0) != (got.LastActive == nil) {
			t.Fatalf("empty history mismatch: %+v", got)
		}
		if got.ActiveToday != set[today] {
			t.Fatalf("ActiveToday = %v", got.ActiveToday)
		}
		// The current streak is non-zero only when today or yesterday is active.
		if (set[today] || set[today.AddDate(0, 0, -1)]) != (got.Current > 0) {
			t.Fatalf("current=%d with today=%v yesterday=%v", got.Current, set[today], set[today.AddDate(0, 0, -1)])
		}
		// The order of the input never matters.
		rev := make([]time.Time, len(in))
		for i, d := range in {
			rev[len(in)-1-i] = d
		}
		again := buildStreak(rev, today)
		if again.Current != got.Current || again.Longest != got.Longest {
			t.Fatalf("order changed the result: %+v vs %+v", got, again)
		}
		if len(got.Week) != 7 || got.Week[0].Date > got.Today || got.Week[6].Date < got.Today {
			t.Fatalf("week %v does not contain today %s", got.Week, got.Today)
		}
	})
}
