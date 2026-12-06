package catalogue

import (
	"fmt"
	"sort"
	"strings"
)

// graphLevelRank orders levels; unknown levels are skipped by the ordering check.
var graphLevelRank = map[string]int{"basic": 0, "intermediate": 1, "advanced": 2}

// checkGraph runs the graph-level checks: prerequisite and hierarchy cycles,
// prerequisite level ordering and related_concepts symmetry. Edges to missing
// nodes and self references are skipped (the reference checks report them).
// With duplicate IDs the first entry in path order is used.
func checkGraph(entries []Entry) []Issue {
	sorted := make([]Entry, len(entries))
	copy(sorted, entries)
	sort.SliceStable(sorted, func(i, j int) bool { return sorted[i].Path < sorted[j].Path })

	byID := make(map[string]Entry, len(sorted))
	for _, e := range sorted {
		if _, ok := byID[e.Concept.ID]; !ok {
			byID[e.Concept.ID] = e
		}
	}
	ids := make([]string, 0, len(byID))
	for id := range byID {
		ids = append(ids, id)
	}
	sort.Strings(ids)

	var issues []Issue

	// Prerequisite graph: node -> its prerequisites.
	prereqEdges := make(map[string][]string, len(ids))
	// Hierarchy graph: node -> its parent.
	parentEdges := make(map[string][]string, len(ids))
	for _, id := range ids {
		c := byID[id].Concept
		for _, p := range c.Prerequisites {
			if _, ok := byID[p]; ok && p != id {
				prereqEdges[id] = append(prereqEdges[id], p)
			}
		}
		if c.ParentID != nil {
			p := *c.ParentID
			if _, ok := byID[p]; ok && p != id {
				parentEdges[id] = append(parentEdges[id], p)
			}
		}
	}

	for _, cyc := range graphFindCycles(ids, prereqEdges) {
		issues = append(issues, Issue{
			Path:    byID[cyc[0]].Path,
			Message: "prerequisite cycle: " + graphFormatCycle(cyc),
		})
	}
	for _, cyc := range graphFindCycles(ids, parentEdges) {
		issues = append(issues, Issue{
			Path:    byID[cyc[0]].Path,
			Message: "hierarchy cycle: " + graphFormatCycle(cyc),
		})
	}

	for _, id := range ids {
		e := byID[id]
		c := e.Concept

		// Prerequisite level ordering (4.10, 9.14).
		rank, ok := graphLevelRank[c.Level]
		if ok {
			for _, p := range prereqEdges[id] {
				pc := byID[p].Concept
				if pr, pok := graphLevelRank[pc.Level]; pok && pr > rank {
					issues = append(issues, Issue{
						Path: e.Path,
						Message: fmt.Sprintf("prerequisite %q (level %s) is above the level of %q (level %s)",
							p, pc.Level, id, c.Level),
					})
				}
			}
		}

		// Related symmetry (4.6, 9.15).
		for _, r := range c.RelatedConcepts {
			other, exists := byID[r]
			if !exists || r == id {
				continue
			}
			if !graphContains(other.Concept.RelatedConcepts, id) {
				issues = append(issues, Issue{
					Path: e.Path,
					Message: fmt.Sprintf("related_concepts of %q lists %q, but %q does not list %q",
						id, r, r, id),
				})
			}
		}
	}

	return issues
}

func graphContains(list []string, s string) bool {
	for _, v := range list {
		if v == s {
			return true
		}
	}
	return false
}

func graphFormatCycle(cyc []string) string {
	return strings.Join(append(append([]string{}, cyc...), cyc[0]), " -> ")
}

// graphFindCycles finds cycles with an iterative colouring DFS. Each cycle is
// returned once, rotated to start at its smallest ID. Nodes and neighbours are
// visited in sorted order so the output is deterministic.
func graphFindCycles(nodes []string, edges map[string][]string) [][]string {
	const (
		white = 0
		grey  = 1
		black = 2
	)
	colour := make(map[string]int, len(nodes))
	seen := map[string]bool{}
	var cycles [][]string

	type frame struct {
		node string
		next int
	}

	for _, start := range nodes {
		if colour[start] != white {
			continue
		}
		colour[start] = grey
		stack := []frame{{node: start}}
		for len(stack) > 0 {
			top := &stack[len(stack)-1]
			nbrs := edges[top.node]
			if top.next >= len(nbrs) {
				colour[top.node] = black
				stack = stack[:len(stack)-1]
				continue
			}
			n := nbrs[top.next]
			top.next++
			switch colour[n] {
			case white:
				colour[n] = grey
				stack = append(stack, frame{node: n})
			case grey:
				// Back edge: the cycle is the stack from n to the top.
				idx := 0
				for i, f := range stack {
					if f.node == n {
						idx = i
						break
					}
				}
				cyc := make([]string, 0, len(stack)-idx)
				for _, f := range stack[idx:] {
					cyc = append(cyc, f.node)
				}
				cyc = graphRotateToSmallest(cyc)
				key := strings.Join(cyc, "\x00")
				if !seen[key] {
					seen[key] = true
					cycles = append(cycles, cyc)
				}
			}
		}
	}

	sort.Slice(cycles, func(i, j int) bool {
		return strings.Join(cycles[i], "\x00") < strings.Join(cycles[j], "\x00")
	})
	return cycles
}

func graphRotateToSmallest(cyc []string) []string {
	min := 0
	for i, v := range cyc {
		if v < cyc[min] {
			min = i
		}
	}
	return append(append([]string{}, cyc[min:]...), cyc[:min]...)
}
