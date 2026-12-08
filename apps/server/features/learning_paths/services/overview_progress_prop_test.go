package services

import (
	"math"
	"testing"

	"pgregory.net/rapid"
)

// progressPropTaskRows draws a task list with unique ids, arbitrary
// sequences (ties allowed), levels and completion flags, in random order.
func progressPropTaskRows(t *rapid.T, minLen int) []TaskRow {
	n := rapid.IntRange(minLen, 30).Draw(t, "n")
	rows := make([]TaskRow, n)
	for i := range rows {
		rows[i] = TaskRow{
			ID:           int64(i + 1),
			ConceptID:    int64(rapid.IntRange(1, 10).Draw(t, "concept")),
			Sequence:     rapid.IntRange(0, 15).Draw(t, "sequence"),
			Completed:    rapid.Bool().Draw(t, "completed"),
			ConceptLevel: rapid.SampledFrom([]string{levelBasic, levelIntermediate, levelAdvanced}).Draw(t, "level"),
		}
	}
	// Shuffle so the input order is not Task_Order.
	for i := len(rows) - 1; i > 0; i-- {
		j := rapid.IntRange(0, i).Draw(t, "swap")
		rows[i], rows[j] = rows[j], rows[i]
	}
	return rows
}

// Feature: learning-path-overview, Property 1: Progress arithmetic
//
// **Validates: Requirements 1.6, 3.1, 3.2, 3.3, 3.4, 3.5, 3.9**
func TestProperty1_ProgressArithmetic(t *testing.T) {
	rapid.Check(t, func(t *rapid.T) {
		rows := progressPropTaskRows(t, 0)
		done := 0
		for _, r := range rows {
			if r.Completed {
				done++
			}
		}
		p := computeProgress(rows)

		if p.TotalTasks != len(rows) {
			t.Fatalf("total_tasks = %d, want %d", p.TotalTasks, len(rows))
		}
		if p.CompletedTasks != done {
			t.Fatalf("completed_tasks = %d, want %d", p.CompletedTasks, done)
		}
		if p.RemainingTasks != p.TotalTasks-p.CompletedTasks {
			t.Fatalf("remaining_tasks = %d, want %d", p.RemainingTasks, p.TotalTasks-p.CompletedTasks)
		}
		want := 0.0
		if len(rows) > 0 {
			want = float64(done) / float64(len(rows)) * 100
		}
		if math.Abs(p.ProgressPercentage-want) > 1e-9 {
			t.Fatalf("progress_percentage = %v, want %v", p.ProgressPercentage, want)
		}
		if p.ProgressPercentage < 0 || p.ProgressPercentage > 100 {
			t.Fatalf("progress_percentage %v outside [0,100]", p.ProgressPercentage)
		}
	})
}

// Feature: learning-path-overview, Property 2: Stage and primary action
//
// **Validates: Requirements 1.7, 3.6**
func TestProperty2_StageAndPrimaryAction(t *testing.T) {
	rapid.Check(t, func(t *rapid.T) {
		rows := progressPropTaskRows(t, 0)
		action := primaryAction(computeProgress(rows))
		stage := learningStage(rows)

		allDone := true
		for _, r := range rows {
			if !r.Completed {
				allDone = false
			}
		}

		switch {
		case len(rows) == 0:
			if action != ActionStart {
				t.Fatalf("empty list: action = %q, want %q", action, ActionStart)
			}
			if stage != StageNotStarted {
				t.Fatalf("empty list: stage = %q, want %q", stage, StageNotStarted)
			}
		case allDone:
			if action != ActionCompleted {
				t.Fatalf("all completed: action = %q, want %q", action, ActionCompleted)
			}
			if stage != StageCompleted {
				t.Fatalf("all completed: stage = %q, want %q", stage, StageCompleted)
			}
		default:
			if action != ActionContinue {
				t.Fatalf("action = %q, want %q", action, ActionContinue)
			}
			// Independent oracle: first incomplete row by (sequence, id).
			var first *TaskRow
			for i := range rows {
				r := &rows[i]
				if r.Completed {
					continue
				}
				if first == nil || r.Sequence < first.Sequence ||
					(r.Sequence == first.Sequence && r.ID < first.ID) {
					first = r
				}
			}
			if stage != first.ConceptLevel {
				t.Fatalf("stage = %q, want level %q of task %d", stage, first.ConceptLevel, first.ID)
			}
		}
	})
}
