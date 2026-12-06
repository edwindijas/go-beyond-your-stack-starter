package catalogue

import (
	"strings"
	"testing"

	"pgregory.net/rapid"
)

// Feature: programming-concepts-catalogue, Property 10: Prerequisite level ordering
//
// For any valid catalogue and any concept with a prerequisite, setting the
// concept's level lower than that prerequisite's level (with its directory
// moved to match) produces an issue that names both concepts.
//
// **Validates: Requirements 4.10, 9.14**
func TestPropLevelsPrerequisiteLevelOrdering(t *testing.T) {
	rapid.Check(t, func(t *rapid.T) {
		entries := genValidCatalogue(15).Draw(t, "catalogue")
		idx := genIndexByID(entries)

		// Collect (concept, prerequisite) pairs where the prerequisite is above "basic",
		// so a strictly lower level exists for the concept.
		type pair struct{ c, p int }
		var pairs []pair
		for i, e := range entries {
			for _, pid := range e.Concept.Prerequisites {
				pi := idx[pid]
				if genLevelRank(entries[pi].Concept.Level) > 0 {
					pairs = append(pairs, pair{i, pi})
				}
			}
		}
		if len(pairs) == 0 {
			t.Skip("no prerequisite above basic level in this catalogue")
		}

		pr := rapid.SampledFrom(pairs).Draw(t, "pair")
		prereqRank := genLevelRank(entries[pr.p].Concept.Level)
		newLevel := genLevels[rapid.IntRange(0, prereqRank-1).Draw(t, "lowerLevel")]

		mutated := genCloneEntries(entries)
		genSetLevel(mutated, pr.c, newLevel)

		cid := mutated[pr.c].Concept.ID
		pid := mutated[pr.p].Concept.ID
		for _, is := range ValidateEntries(mutated) {
			if strings.Contains(is.Message, cid) && strings.Contains(is.Message, pid) {
				return
			}
		}
		t.Fatalf("no issue names both %s (now %s) and prerequisite %s (%s)",
			cid, newLevel, pid, mutated[pr.p].Concept.Level)
	})
}
