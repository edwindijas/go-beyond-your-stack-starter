package services

import (
	"testing"

	"pgregory.net/rapid"
)

var gapPropLevels = []string{levelBasic, levelIntermediate, levelAdvanced}

func gapPropConcepts() *rapid.Generator[[]GapConcept] {
	return rapid.SliceOfN(rapid.Custom(func(t *rapid.T) GapConcept {
		return GapConcept{
			ID:             rapid.Int64Range(1, 15).Draw(t, "id"),
			Name:           rapid.StringMatching(`[a-z]{1,6}`).Draw(t, "name"),
			Level:          rapid.SampledFrom(append([]string{""}, gapPropLevels...)).Draw(t, "level"),
			LearningStatus: rapid.SampledFrom([]string{"new", "review", statusIgnore}).Draw(t, "status"),
			// Addressed must be recomputed by groupGap, whatever the input says.
			Addressed: rapid.Bool().Draw(t, "addressed"),
		}
	}), 0, 12)
}

func gapPropTasks() *rapid.Generator[[]TaskRow] {
	return rapid.SliceOfN(rapid.Custom(func(t *rapid.T) TaskRow {
		return TaskRow{
			ID:           rapid.Int64Range(1, 1000).Draw(t, "taskID"),
			ConceptID:    rapid.Int64Range(1, 20).Draw(t, "conceptID"),
			Sequence:     rapid.IntRange(0, 10).Draw(t, "seq"),
			ConceptName:  rapid.StringMatching(`[a-z]{1,6}`).Draw(t, "cname"),
			ConceptLevel: rapid.SampledFrom(gapPropLevels).Draw(t, "clevel"),
		}
	}), 0, 12)
}

// Feature: learning-path-overview, Property 5: Gap grouping and addressed marker
// **Validates: Requirements 2.4, 2.5, 2.6, 2.7**
func TestProperty5_GapGroupingAndAddressedMarker(t *testing.T) {
	rapid.Check(t, func(t *rapid.T) {
		concepts := gapPropConcepts().Draw(t, "concepts")
		tasks := gapPropTasks().Draw(t, "tasks")

		groups := groupGap(concepts, tasks)

		allowed := map[int64]bool{}
		for _, c := range concepts {
			allowed[c.ID] = true
		}
		referenced := map[int64]bool{}
		for _, tk := range tasks {
			allowed[tk.ConceptID] = true
			referenced[tk.ConceptID] = true
		}

		count := map[int64]int{}
		check := func(list []GapConcept, name, level string, known bool) {
			for _, c := range list {
				count[c.ID]++
				if !allowed[c.ID] {
					t.Fatalf("%s: concept %d is neither in the gap nor in the tasks", name, c.ID)
				}
				if known {
					// Known holds only ignored concepts.
					if c.LearningStatus != statusIgnore {
						t.Fatalf("known: concept %d has status %q", c.ID, c.LearningStatus)
					}
				} else {
					if c.LearningStatus == statusIgnore {
						t.Fatalf("%s: ignored concept %d placed in a level group", name, c.ID)
					}
					if c.Level != level {
						t.Fatalf("%s: concept %d has level %q", name, c.ID, c.Level)
					}
				}
				if c.Addressed != referenced[c.ID] {
					t.Fatalf("%s: concept %d addressed=%v, referenced=%v", name, c.ID, c.Addressed, referenced[c.ID])
				}
			}
		}
		check(groups.Basic, "basic", levelBasic, false)
		check(groups.Intermediate, "intermediate", levelIntermediate, false)
		check(groups.Advanced, "advanced", levelAdvanced, false)
		check(groups.Known, "known", "", true)

		for id, n := range count {
			if n != 1 {
				t.Fatalf("concept %d appears in %d groups", id, n)
			}
		}

		// Every concept with a placeable level or ignore status is placed.
		first := map[int64]GapConcept{}
		for _, c := range concepts {
			if _, ok := first[c.ID]; !ok {
				first[c.ID] = c
			}
		}
		for id, c := range first {
			placeable := c.LearningStatus == statusIgnore || levelRank(c.Level) > 0
			if placeable && count[id] != 1 {
				t.Fatalf("concept %d (%+v) was not placed", id, c)
			}
			if !placeable && count[id] != 0 {
				t.Fatalf("concept %d with unknown level was placed", id)
			}
		}
		// Task concepts missing from the gap are added.
		for _, tk := range tasks {
			if _, ok := first[tk.ConceptID]; !ok && count[tk.ConceptID] != 1 {
				t.Fatalf("task concept %d was not added", tk.ConceptID)
			}
		}
	})
}
