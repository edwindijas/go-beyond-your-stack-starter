package catalogue

import (
	"testing"

	"pgregory.net/rapid"
)

// Feature: programming-concepts-catalogue, Property 13: Summary counts match the model
//
// **Validates: Requirements 10.1**
func TestPropSummaryCountsMatchModel(t *testing.T) {
	rapid.Check(t, func(t *rapid.T) {
		entries := genValidCatalogue(15).Draw(t, "catalogue")

		// Expected counts computed independently from the generator's model.
		var want Summary
		want.Total = len(entries)
		for _, e := range entries {
			switch e.Concept.Level {
			case "basic":
				want.Basic++
			case "intermediate":
				want.Intermediate++
			case "advanced":
				want.Advanced++
			}
			if len(e.Concept.SubConcepts) > 0 {
				want.WithSubConcepts++
			}
			if len(e.Concept.Prerequisites) > 0 {
				want.WithPrerequisites++
			}
		}

		// Run through disk, Load and Validate, as the CLI does.
		root, cleanup, err := genWriteTempCatalogue(entries)
		if err != nil {
			t.Fatalf("write catalogue: %v", err)
		}
		defer cleanup()

		loaded, loadIssues := Load(root)
		issues := append(loadIssues, ValidateEntries(loaded)...)
		want.Errors = len(issues)

		got := Summarize(loaded, issues)
		if got != want {
			t.Fatalf("summary mismatch:\n got  %+v\n want %+v", got, want)
		}
		if got.Errors != 0 {
			t.Fatalf("valid catalogue reported %d errors: %v", got.Errors, issues)
		}
		if got.Basic+got.Intermediate+got.Advanced != got.Total {
			t.Fatalf("level counts do not add up to total: %+v", got)
		}

		// The error count must equal the number of issues supplied.
		extra := rapid.IntRange(0, 5).Draw(t, "extraIssues")
		more := append([]Issue{}, issues...)
		for i := 0; i < extra; i++ {
			more = append(more, Issue{Path: "x", Message: "synthetic"})
		}
		if s := Summarize(loaded, more); s.Errors != extra {
			t.Fatalf("Errors = %d, want %d", s.Errors, extra)
		}
	})
}
