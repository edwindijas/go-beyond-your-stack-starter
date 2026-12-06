package catalogue

import (
	"strings"
	"testing"

	"pgregory.net/rapid"
)

// propSubHasIssue reports whether an issue for the entry at path names both
// the concept ID and the differing ID, and mentions sub_concepts.
func propSubHasIssue(issues []Issue, path, conceptID, diffID string) bool {
	for _, is := range issues {
		if is.Path == path && strings.Contains(is.Message, "sub_concepts") &&
			strings.Contains(is.Message, conceptID) && strings.Contains(is.Message, diffID) {
			return true
		}
	}
	return false
}

// TestPropSubConceptsMatchChildren checks Property 7: changing a concept's
// sub_concepts so it differs from the set of its children yields an issue
// naming the concept and the differing ID.
//
// **Validates: Requirements 4.3, 9.10**
func TestPropSubConceptsMatchChildren(t *testing.T) {
	rapid.Check(t, func(t *rapid.T) {
		entries := genValidCatalogue(12).Draw(t, "catalogue")
		if issues := ValidateEntries(entries); len(issues) != 0 {
			t.Fatalf("baseline catalogue invalid: %v", issues)
		}

		mut := genCloneEntries(entries)
		i := rapid.IntRange(0, len(mut)-1).Draw(t, "target")
		c := &mut[i].Concept

		// Candidates for adding: existing concepts that are not children and not self.
		var addable []string
		for _, e := range mut {
			if e.Concept.ID != c.ID && !genContains(c.SubConcepts, e.Concept.ID) {
				addable = append(addable, e.Concept.ID)
			}
		}

		canRemove := len(c.SubConcepts) > 0
		canAdd := len(addable) > 0
		if !canRemove && !canAdd {
			t.Skip("no possible mutation (single concept without children)")
		}

		var op string
		switch {
		case canRemove && canAdd:
			op = rapid.SampledFrom([]string{"remove", "add"}).Draw(t, "op")
		case canRemove:
			op = "remove"
		default:
			op = "add"
		}

		var diffID string
		if op == "remove" {
			k := rapid.IntRange(0, len(c.SubConcepts)-1).Draw(t, "removeIdx")
			diffID = c.SubConcepts[k]
			c.SubConcepts = append(c.SubConcepts[:k], c.SubConcepts[k+1:]...)
		} else {
			diffID = rapid.SampledFrom(addable).Draw(t, "addID")
			c.SubConcepts = append(c.SubConcepts, diffID)
		}

		issues := ValidateEntries(mut)
		if !propSubHasIssue(issues, mut[i].Path, c.ID, diffID) {
			t.Fatalf("op=%s concept=%s diff=%s: no matching issue in %v", op, c.ID, diffID, issues)
		}
	})
}
