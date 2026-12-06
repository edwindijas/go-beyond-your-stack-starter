package catalogue

import (
	"strings"
	"testing"

	"pgregory.net/rapid"
)

// Feature: programming-concepts-catalogue, Property 3: Duplicate IDs are reported
//
// **Validates: Requirements 2.1, 9.5**
//
// For any valid catalogue in which one concept's ID is changed to another
// concept's ID, the Validator reports an issue that names that ID and both files.
func TestPropDupIDsAreReported(t *testing.T) {
	rapid.Check(t, func(t *rapid.T) {
		entries := genCloneEntries(propDupIDsDraw(t))

		// Pick two different concepts; the second takes the first one's ID.
		i := rapid.IntRange(0, len(entries)-1).Draw(t, "source")
		j := rapid.IntRange(0, len(entries)-2).Draw(t, "target")
		if j >= i {
			j++
		}
		dupID := entries[i].Concept.ID
		entries[j].Concept.ID = dupID
		fileA, fileB := entries[i].Path, entries[j].Path

		issues := ValidateEntries(entries)

		if !propDupIDsNames(issues, fileA, dupID, fileB) {
			t.Fatalf("no issue on %s names id %q and %s; issues: %v", fileA, dupID, fileB, issues)
		}
		if !propDupIDsNames(issues, fileB, dupID, fileA) {
			t.Fatalf("no issue on %s names id %q and %s; issues: %v", fileB, dupID, fileA, issues)
		}
	})
}

// propDupIDsDraw draws a valid catalogue with at least two concepts.
func propDupIDsDraw(t *rapid.T) []Entry {
	return genValidCatalogue(10).
		Filter(func(es []Entry) bool { return len(es) >= 2 }).
		Draw(t, "catalogue")
}

// propDupIDsNames reports whether some issue on file mentions both the ID and
// the other file.
func propDupIDsNames(issues []Issue, file, id, other string) bool {
	for _, is := range issues {
		if is.Path == file && strings.Contains(is.Message, id) && strings.Contains(is.Message, other) {
			return true
		}
	}
	return false
}
