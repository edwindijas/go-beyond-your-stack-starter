package catalogue

import (
	"fmt"
	"strings"
	"testing"

	"pgregory.net/rapid"
)

// propRefsTarget is one replaceable reference slot in a catalogue.
type propRefsTarget struct {
	entry int
	field string
	index int // position in the list; unused for parent_id
}

// propRefsTargets lists every parent_id and every list entry of
// prerequisites, sub_concepts and related_concepts.
func propRefsTargets(entries []Entry) []propRefsTarget {
	var out []propRefsTarget
	for i, e := range entries {
		out = append(out, propRefsTarget{entry: i, field: "parent_id"})
		lists := map[string][]string{
			"prerequisites":    e.Concept.Prerequisites,
			"sub_concepts":     e.Concept.SubConcepts,
			"related_concepts": e.Concept.RelatedConcepts,
		}
		for _, f := range []string{"prerequisites", "sub_concepts", "related_concepts"} {
			for k := range lists[f] {
				out = append(out, propRefsTarget{entry: i, field: f, index: k})
			}
		}
	}
	return out
}

// propRefsApply replaces the slot with id.
func propRefsApply(entries []Entry, tg propRefsTarget, id string) {
	c := &entries[tg.entry].Concept
	switch tg.field {
	case "parent_id":
		c.ParentID = &id
	case "prerequisites":
		c.Prerequisites[tg.index] = id
	case "sub_concepts":
		c.SubConcepts[tg.index] = id
	case "related_concepts":
		c.RelatedConcepts[tg.index] = id
	}
}

// Feature: programming-concepts-catalogue, Property 6: Reference integrity
//
// **Validates: Requirements 4.2, 4.4, 4.5, 9.9, 9.11**
func TestPropRefsReferenceIntegrity(t *testing.T) {
	rapid.Check(t, func(t *rapid.T) {
		entries := genCloneEntries(genValidCatalogue(10).Draw(t, "catalogue"))
		targets := propRefsTargets(entries)
		tg := rapid.SampledFrom(targets).Draw(t, "target")
		self := rapid.Bool().Draw(t, "self")

		e := &entries[tg.entry]
		var id string
		if self {
			id = e.Concept.ID
		} else {
			id = "prog.missing-" + rapid.StringMatching(`[a-z]{1,6}`).Draw(t, "missing")
		}
		propRefsApply(entries, tg, id)

		wantField := fmt.Sprintf("%q", tg.field)
		wantID := fmt.Sprintf("%q", id)
		for _, is := range ValidateEntries(entries) {
			if is.Path == e.Path && strings.Contains(is.Message, wantField) && strings.Contains(is.Message, wantID) {
				return
			}
		}
		t.Fatalf("no issue naming file %s, field %s and ID %s after mutation (self=%v)", e.Path, tg.field, id, self)
	})
}
