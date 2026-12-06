package catalogue

import (
	"strings"
	"testing"

	"pgregory.net/rapid"
)

// TestPropRelatedSymmetry checks Property 8: removing one direction of any
// related_concepts link produces an issue that names both concepts.
//
// **Validates: Requirements 4.6, 9.15**
func TestPropRelatedSymmetry(t *testing.T) {
	rapid.Check(t, func(t *rapid.T) {
		entries := genValidCatalogue(12).Draw(t, "catalogue")

		// Collect every directed related link a -> b.
		type link struct{ from, to int }
		var links []link
		for i, e := range entries {
			for _, r := range e.Concept.RelatedConcepts {
				links = append(links, link{i, genIndexByID(entries)[r]})
			}
		}
		if len(links) == 0 {
			t.Skip("catalogue has no related links")
		}

		l := rapid.SampledFrom(links).Draw(t, "link")
		mutated := genCloneEntries(entries)
		a, b := mutated[l.from].Concept.ID, mutated[l.to].Concept.ID

		// Remove the direction b -> a, leaving a -> b in place.
		kept := []string{}
		for _, r := range mutated[l.to].Concept.RelatedConcepts {
			if r != a {
				kept = append(kept, r)
			}
		}
		mutated[l.to].Concept.RelatedConcepts = kept

		for _, is := range ValidateEntries(mutated) {
			if strings.Contains(is.Message, a) && strings.Contains(is.Message, b) {
				return
			}
		}
		t.Fatalf("no issue names both %q and %q after removing %q from %q related_concepts",
			a, b, a, b)
	})
}
