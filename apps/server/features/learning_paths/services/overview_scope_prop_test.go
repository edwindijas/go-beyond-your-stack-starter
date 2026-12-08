package services

import (
	"testing"
	"time"

	"pgregory.net/rapid"
)

var scopePropLevels = []string{levelBasic, levelIntermediate, levelAdvanced}

var scopePropBase = time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)

// scopePropTasks draws a task list with unique ids and concepts that repeat.
func scopePropTasks(t *rapid.T, minLen int) []TaskRow {
	n := rapid.IntRange(minLen, 15).Draw(t, "n")
	rows := make([]TaskRow, n)
	for i := range rows {
		row := TaskRow{
			ID:              int64(i + 1),
			ConceptID:       rapid.Int64Range(1, 6).Draw(t, "concept"),
			Sequence:        rapid.IntRange(0, 5).Draw(t, "seq"),
			Completed:       rapid.Bool().Draw(t, "completed"),
			ConceptLevel:    rapid.SampledFrom(scopePropLevels).Draw(t, "level"),
			ConceptCategory: rapid.SampledFrom([]string{"a", "b", "c"}).Draw(t, "cat"),
		}
		if rapid.Bool().Draw(t, "hasTime") {
			ts := scopePropBase.Add(time.Duration(rapid.IntRange(0, 100000).Draw(t, "secs")) * time.Second)
			row.CompletedAt = &ts
		}
		if rapid.Bool().Draw(t, "hasDef") {
			id := int64(i + 100)
			row.TaskID = &id
			if rapid.Bool().Draw(t, "hasMinutes") {
				m := rapid.Int32Range(0, 240).Draw(t, "minutes")
				row.EstimatedMinutes = &m
			}
		}
		rows[i] = row
	}
	return rows
}

// Feature: learning-path-overview, Property 6: Difficulty and scope
// **Validates: Requirements 1.4, 1.5**
func TestProperty6_DifficultyAndScope(t *testing.T) {
	rapid.Check(t, func(t *rapid.T) {
		tasks := scopePropTasks(t, 1)

		maxRank := 0
		concepts := map[int64]bool{}
		minutes := 0
		for _, r := range tasks {
			if rk := levelRank(r.ConceptLevel); rk > maxRank {
				maxRank = rk
			}
			concepts[r.ConceptID] = true
			if r.TaskID != nil && r.EstimatedMinutes != nil {
				minutes += int(*r.EstimatedMinutes)
			}
		}

		if got := levelRank(difficultyOf(tasks)); got != maxRank {
			t.Fatalf("difficulty rank = %d, want %d", got, maxRank)
		}
		s := scopeOf(tasks)
		if s.Tasks != len(tasks) {
			t.Fatalf("tasks = %d, want %d", s.Tasks, len(tasks))
		}
		if s.Concepts != len(concepts) {
			t.Fatalf("concepts = %d, want %d", s.Concepts, len(concepts))
		}
		if s.EstimatedMinutes != minutes {
			t.Fatalf("minutes = %d, want %d", s.EstimatedMinutes, minutes)
		}
	})
}

// Feature: learning-path-overview, Property 7: Last activity
// **Validates: Requirements 3.8**
func TestProperty7_LastActivity(t *testing.T) {
	rapid.Check(t, func(t *rapid.T) {
		tasks := scopePropTasks(t, 0)

		var want *time.Time
		for _, r := range tasks {
			if r.Completed && r.CompletedAt != nil && (want == nil || r.CompletedAt.After(*want)) {
				v := *r.CompletedAt
				want = &v
			}
		}

		got := lastActivity(tasks)
		switch {
		case want == nil && got != nil:
			t.Fatalf("got %v, want nil", got)
		case want != nil && (got == nil || !got.Equal(*want)):
			t.Fatalf("got %v, want %v", got, want)
		}
	})
}

// Feature: learning-path-overview, Property 8: Structure counts
// **Validates: Requirements 6.3**
func TestProperty8_StructureCounts(t *testing.T) {
	rapid.Check(t, func(t *rapid.T) {
		tasks := scopePropTasks(t, 0)

		completed := 0
		for _, r := range tasks {
			if r.Completed {
				completed++
			}
		}

		groups := buildStructure(tasks)
		total, done := 0, 0
		seen := map[[2]string]bool{}
		for _, g := range groups {
			total += g.Total
			done += g.Completed
			k := [2]string{g.Category, g.Level}
			if seen[k] {
				t.Fatalf("duplicate group %v", k)
			}
			seen[k] = true
		}
		if total != len(tasks) {
			t.Fatalf("sum of totals = %d, want %d", total, len(tasks))
		}
		if done != completed {
			t.Fatalf("sum of completed = %d, want %d", done, completed)
		}
		// Each task lands in exactly one group: the (category, level) key is
		// unique per group, so matching counts per key prove it.
		perKey := map[[2]string]int{}
		for _, r := range tasks {
			perKey[[2]string{r.ConceptCategory, r.ConceptLevel}]++
		}
		if len(perKey) != len(groups) {
			t.Fatalf("groups = %d, want %d", len(groups), len(perKey))
		}
		for _, g := range groups {
			if perKey[[2]string{g.Category, g.Level}] != g.Total {
				t.Fatalf("group %s/%s total = %d, want %d", g.Category, g.Level, g.Total, perKey[[2]string{g.Category, g.Level}])
			}
		}
	})
}
