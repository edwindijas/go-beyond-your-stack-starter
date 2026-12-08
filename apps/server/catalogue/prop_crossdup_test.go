package catalogue

import (
	"fmt"
	"path"
	"strings"
	"testing"

	"pgregory.net/rapid"
)

// Duplicate detection: an ID that occurs in more than one catalogue is always
// reported, once for every file that holds it, naming the ID.
//
// **Validates: Requirements 9.1, 9.2**
func TestPropCrossCatalogueDuplicateIDsAlwaysReported(t *testing.T) {
	rapid.Check(t, func(t *rapid.T) {
		w := genWorld().Draw(t, "world")

		var entries []Entry
		add := func(cat string, es []Entry) []int {
			var idx []int
			for _, e := range es {
				e.Catalogue = cat
				e.Path = path.Join(cat, e.Path)
				idx = append(idx, len(entries))
				entries = append(entries, e)
			}
			return idx
		}
		add(programmingCatalogue, w.prog)
		reactIdx := add("react", w.react)
		sqlIdx := add("sql", w.sql)
		skillIdx := append(append([]int{}, reactIdx...), sqlIdx...)

		// Give some skill concepts the ID of a concept in another catalogue.
		n := rapid.IntRange(1, len(skillIdx)).Draw(t, "dups")
		dupIDs := map[string]bool{}
		for k := 0; k < n; k++ {
			i := skillIdx[rapid.IntRange(0, len(skillIdx)-1).Draw(t, fmt.Sprintf("skill%d", k))]
			j := rapid.IntRange(0, len(entries)-1).Draw(t, fmt.Sprintf("other%d", k))
			if entries[j].Catalogue == entries[i].Catalogue {
				continue
			}
			entries[i].Concept.ID = entries[j].Concept.ID
		}
		// Collect IDs held by more than one catalogue after the edits.
		cats := map[string]map[string]bool{}
		for _, e := range entries {
			if cats[e.Concept.ID] == nil {
				cats[e.Concept.ID] = map[string]bool{}
			}
			cats[e.Concept.ID][e.Catalogue] = true
		}
		for id, c := range cats {
			if len(c) > 1 {
				dupIDs[id] = true
			}
		}

		issues := ValidateAll(entries, crossSkills())
		for _, e := range entries {
			if !dupIDs[e.Concept.ID] {
				continue
			}
			found := false
			for _, is := range issues {
				if is.Path == e.Path && strings.Contains(is.Message, fmt.Sprintf("duplicate id %q across catalogues", e.Concept.ID)) {
					found = true
				}
			}
			if !found {
				t.Fatalf("duplicate id %q in %s not reported; issues: %v", e.Concept.ID, e.Path, issues)
			}
		}
	})
}
