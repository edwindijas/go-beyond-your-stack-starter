package services

import (
	"reflect"
	"testing"

	"pgregory.net/rapid"

	"github.com/edwindijas/go-beyond-your-stack/apps/server/features/skill_gap/repositories"
)

var ordLevels = []repositories.Level{
	repositories.LevelBasic, repositories.LevelIntermediate, repositories.LevelAdvanced,
}

func ordRows(t *rapid.T) []repositories.ConceptRow {
	n := rapid.IntRange(0, 25).Draw(t, "n")
	rows := make([]repositories.ConceptRow, n)
	for i := range rows {
		rows[i] = repositories.ConceptRow{
			ID:            int64(i + 1),
			Level:         rapid.SampledFrom(ordLevels).Draw(t, "level"),
			Catalogue:     rapid.SampledFrom([]string{"programming", "react", "sql"}).Draw(t, "cat"),
			LearningOrder: rapid.IntRange(1, 5).Draw(t, "lo"),
		}
	}
	return rows
}

func positions(rows []repositories.ConceptRow) map[int64]int {
	m := make(map[int64]int, len(rows))
	for i, r := range rows {
		m[r.ID] = i
	}
	return m
}

// Feature: skill-specific-catalogue, Property 4: Dependency order.
//
// **Validates: Requirements 6.1, 6.2**
func TestOrderConcepts_DependencyOrderProperty(t *testing.T) {
	rapid.Check(t, func(rt *rapid.T) {
		rows := ordRows(rt)
		// A random hidden rank makes edges acyclic: only from lower to higher.
		rank := rapid.Permutation(ids(rows)).Draw(rt, "rank")
		var edges []repositories.Pair
		for i := range rank {
			for j := i + 1; j < len(rank); j++ {
				if rapid.IntRange(0, 5).Draw(rt, "edge") == 0 {
					edges = append(edges, repositories.Pair{PrerequisiteID: rank[i], ConceptID: rank[j]})
				}
			}
		}
		got := orderConcepts(rows, edges)
		if len(got) != len(rows) {
			rt.Fatalf("got %d rows, want %d", len(got), len(rows))
		}
		pos := positions(got)
		for _, e := range edges {
			if pos[e.PrerequisiteID] > pos[e.ConceptID] {
				rt.Fatalf("prerequisite %d after %d in %v", e.PrerequisiteID, e.ConceptID, ids(got))
			}
		}
	})
}

// Feature: skill-specific-catalogue, Property 5: Level order without edges.
//
// **Validates: Requirements 6.1, 6.3**
func TestOrderConcepts_LevelOrderWithoutEdgesProperty(t *testing.T) {
	rapid.Check(t, func(rt *rapid.T) {
		got := orderConcepts(ordRows(rt), nil)
		for i := 1; i < len(got); i++ {
			if keyOf(got[i]).less(keyOf(got[i-1])) {
				rt.Fatalf("position %d out of order: %v", i, ids(got))
			}
		}
	})
}

// Feature: skill-specific-catalogue, Property 6: Order independence.
//
// **Validates: Requirements 6.4**
func TestOrderConcepts_OrderIndependenceProperty(t *testing.T) {
	rapid.Check(t, func(rt *rapid.T) {
		rows := ordRows(rt)
		var edges []repositories.Pair
		if len(rows) > 0 {
			// Arbitrary edges, cycles allowed: the fallback must be stable too.
			m := rapid.IntRange(0, 30).Draw(rt, "edges")
			for i := 0; i < m; i++ {
				edges = append(edges, repositories.Pair{
					ConceptID:      int64(rapid.IntRange(1, len(rows)).Draw(rt, "c")),
					PrerequisiteID: int64(rapid.IntRange(1, len(rows)).Draw(rt, "p")),
				})
			}
		}
		want := ids(orderConcepts(rows, edges))

		shuffledRows := rapid.Permutation(rows).Draw(rt, "rows")
		shuffledEdges := edges
		if len(edges) > 0 {
			shuffledEdges = rapid.Permutation(edges).Draw(rt, "edgeOrder")
		}
		got := ids(orderConcepts(shuffledRows, shuffledEdges))
		if !reflect.DeepEqual(got, want) {
			rt.Fatalf("got %v want %v", got, want)
		}
	})
}
