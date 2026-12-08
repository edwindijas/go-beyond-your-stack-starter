package services

import (
	"testing"

	"pgregory.net/rapid"
)

// Feature: task-workspace-redesign, Property 1: Task access classification
// Validates: Requirements 1.1, 1.3, 1.4, 1.5, 1.6
func TestComputeAccessClassificationProperty(t *testing.T) {
	rapid.Check(t, func(t *rapid.T) {
		flags := rapid.SliceOfN(rapid.Bool(), 0, 30).Draw(t, "completed")
		ordered := make([]TaskRow, len(flags))
		for i, done := range flags {
			ordered[i] = TaskRow{ID: int64(i + 1), Sequence: i + 1, Completed: done}
		}

		got := computeAccess(ordered)
		if len(got) != len(ordered) {
			t.Fatalf("got %d entries, want %d", len(got), len(ordered))
		}

		first := -1
		for i, done := range flags {
			if !done {
				first = i
				break
			}
		}

		currents := 0
		for i, row := range ordered {
			a := got[row.ID]
			if a == AccessCurrent {
				currents++
			}
			var want Access
			switch {
			case row.Completed:
				want = AccessCompleted
			case i == first:
				want = AccessCurrent
			default:
				want = AccessLocked
			}
			if a != want {
				t.Fatalf("task %d (index %d, flags %v): got %q, want %q", row.ID, i, flags, a, want)
			}
		}

		wantCurrents := 0
		if first >= 0 {
			wantCurrents = 1
		}
		if currents != wantCurrents {
			t.Fatalf("flags %v: %d current tasks, want %d", flags, currents, wantCurrents)
		}
	})
}
