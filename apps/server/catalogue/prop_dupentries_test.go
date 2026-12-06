package catalogue

import (
	"fmt"
	"strings"
	"testing"

	"pgregory.net/rapid"
)

// propDupEntriesFields lists the array fields covered by Property 11.
var propDupEntriesFields = []string{"prerequisites", "sub_concepts", "related_concepts", "tags"}

// propDupEntriesField returns a pointer to the named array field of c.
func propDupEntriesField(c *Concept, field string) *[]string {
	switch field {
	case "prerequisites":
		return &c.Prerequisites
	case "sub_concepts":
		return &c.SubConcepts
	case "related_concepts":
		return &c.RelatedConcepts
	default:
		return &c.Tags
	}
}

// Feature: programming-concepts-catalogue, Property 11: Duplicate array entries are reported
//
// **Validates: Requirements 9.16**
func TestPropDupEntriesReported(t *testing.T) {
	rapid.Check(t, func(t *rapid.T) {
		entries := genCloneEntries(genValidCatalogue(10).Draw(t, "catalogue"))

		// Collect every (entry, field) pair with at least one value to duplicate.
		type target struct {
			idx   int
			field string
		}
		var targets []target
		for i := range entries {
			for _, f := range propDupEntriesFields {
				if len(*propDupEntriesField(&entries[i].Concept, f)) > 0 {
					targets = append(targets, target{i, f})
				}
			}
		}
		if len(targets) == 0 {
			t.Skip("no non-empty array field")
		}
		tg := rapid.SampledFrom(targets).Draw(t, "target")

		arr := propDupEntriesField(&entries[tg.idx].Concept, tg.field)
		pos := rapid.IntRange(0, len(*arr)-1).Draw(t, "pos")
		dup := (*arr)[pos]
		*arr = append(*arr, dup)

		wantField := fmt.Sprintf("%q", tg.field)
		wantEntry := fmt.Sprintf("%q", dup)
		wantPath := entries[tg.idx].Path

		issues := ValidateEntries(entries)
		for _, is := range issues {
			if is.Path == wantPath &&
				strings.Contains(is.Message, "duplicate") &&
				strings.Contains(is.Message, wantField) &&
				strings.Contains(is.Message, wantEntry) {
				return
			}
		}
		t.Fatalf("no duplicate-entry issue for file %s field %s entry %s; issues: %v",
			wantPath, tg.field, dup, issues)
	})
}
