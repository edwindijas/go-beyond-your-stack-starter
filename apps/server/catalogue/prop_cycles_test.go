package catalogue

import (
	"sort"
	"strings"
	"testing"

	"pgregory.net/rapid"
)

// Feature: programming-concepts-catalogue, Property 9: Cycle detection
//
// **Validates: Requirements 9.12, 9.13**

// propCyclesMembers returns the IDs listed by every issue whose message starts
// with prefix (for example "prerequisite cycle: ").
func propCyclesMembers(issues []Issue, prefix string) [][]string {
	var out [][]string
	for _, is := range issues {
		if !strings.HasPrefix(is.Message, prefix) {
			continue
		}
		out = append(out, strings.Split(strings.TrimPrefix(is.Message, prefix), " -> "))
	}
	return out
}

func propCyclesHasAll(lists [][]string, want ...string) bool {
	for _, l := range lists {
		ok := true
		for _, w := range want {
			if !genContains(l, w) {
				ok = false
				break
			}
		}
		if ok {
			return true
		}
	}
	return false
}

// propCyclesTransitivePrereqs returns the IDs reachable from id through prerequisites.
func propCyclesTransitivePrereqs(entries []Entry, id string) []string {
	idx := genIndexByID(entries)
	seen := map[string]bool{}
	stack := []string{id}
	for len(stack) > 0 {
		cur := stack[len(stack)-1]
		stack = stack[:len(stack)-1]
		for _, p := range entries[idx[cur]].Concept.Prerequisites {
			if !seen[p] {
				seen[p] = true
				stack = append(stack, p)
			}
		}
	}
	out := make([]string, 0, len(seen))
	for p := range seen {
		out = append(out, p)
	}
	sort.Strings(out)
	return out
}

func TestPropCyclesPrerequisiteCycleDetected(t *testing.T) {
	rapid.Check(t, func(t *rapid.T) {
		entries := genCloneEntries(genValidCatalogue(12).Draw(t, "catalogue"))
		if issues := ValidateEntries(entries); len(propCyclesMembers(issues, "prerequisite cycle: ")) != 0 {
			t.Fatalf("valid catalogue reported a cycle: %v", issues)
		}

		// Concepts that have at least one transitive prerequisite.
		var cands []int
		for i, e := range entries {
			if len(propCyclesTransitivePrereqs(entries, e.Concept.ID)) > 0 {
				cands = append(cands, i)
			}
		}
		if len(cands) == 0 {
			return
		}
		xi := rapid.SampledFrom(cands).Draw(t, "concept")
		x := entries[xi].Concept.ID
		y := rapid.SampledFrom(propCyclesTransitivePrereqs(entries, x)).Draw(t, "transitivePrereq")

		// Y gains X as a prerequisite, closing the loop X -> ... -> Y -> X.
		yi := genIndexByID(entries)[y]
		entries[yi].Concept.Prerequisites = append(entries[yi].Concept.Prerequisites, x)

		issues := ValidateEntries(entries)
		if !propCyclesHasAll(propCyclesMembers(issues, "prerequisite cycle: "), x, y) {
			t.Fatalf("no prerequisite cycle issue listing %s and %s; issues: %v", x, y, issues)
		}
	})
}

func TestPropCyclesHierarchyCycleDetected(t *testing.T) {
	rapid.Check(t, func(t *rapid.T) {
		entries := genCloneEntries(genValidCatalogue(12).Draw(t, "catalogue"))
		if issues := ValidateEntries(entries); len(propCyclesMembers(issues, "hierarchy cycle: ")) != 0 {
			t.Fatalf("valid catalogue reported a cycle: %v", issues)
		}

		idx := genIndexByID(entries)
		var kids []int
		for i, e := range entries {
			if e.Concept.ParentID != nil {
				kids = append(kids, i)
			}
		}
		if len(kids) == 0 {
			return
		}
		di := rapid.SampledFrom(kids).Draw(t, "descendant")
		d := entries[di].Concept.ID

		// Ancestors of d, nearest first.
		var ancestors []string
		for cur := entries[di].Concept.ParentID; cur != nil; cur = entries[idx[*cur]].Concept.ParentID {
			ancestors = append(ancestors, *cur)
		}
		x := rapid.SampledFrom(ancestors).Draw(t, "ancestor")
		xi := idx[x]

		// Make ancestor x a child of its descendant d, keeping sub_concepts consistent.
		if old := entries[xi].Concept.ParentID; old != nil {
			oc := &entries[idx[*old]].Concept
			kept := []string{}
			for _, s := range oc.SubConcepts {
				if s != x {
					kept = append(kept, s)
				}
			}
			oc.SubConcepts = kept
		}
		dID := d
		entries[xi].Concept.ParentID = &dID
		dc := &entries[di].Concept
		dc.SubConcepts = append(dc.SubConcepts, x)

		issues := ValidateEntries(entries)
		if !propCyclesHasAll(propCyclesMembers(issues, "hierarchy cycle: "), x, d) {
			t.Fatalf("no hierarchy cycle issue listing %s and %s; issues: %v", x, d, issues)
		}
	})
}
