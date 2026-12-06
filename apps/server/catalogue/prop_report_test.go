package catalogue

import (
	"bytes"
	"fmt"
	"strings"
	"testing"

	"pgregory.net/rapid"
)

// propReportMutate applies a random set of mutations to a deep copy of entries
// so the catalogue may contain many different issues.
func propReportMutate(t *rapid.T, entries []Entry) []Entry {
	out := genCloneEntries(entries)
	for i := range out {
		c := &out[i].Concept
		switch rapid.IntRange(0, 5).Draw(t, fmt.Sprintf("mut%d", i)) {
		case 0:
			c.Name = ""
		case 1:
			c.Prerequisites = append(c.Prerequisites, "prog.missing")
		case 2:
			c.RelatedConcepts = append(c.RelatedConcepts, "prog.nowhere")
		case 3:
			c.ID = "Bad ID"
		case 4:
			c.Tags = []string{}
		}
	}
	return out
}

// propReportShuffle returns a randomly permuted copy of entries.
func propReportShuffle(t *rapid.T, label string, entries []Entry) []Entry {
	out := append([]Entry{}, entries...)
	for i := len(out) - 1; i > 0; i-- {
		j := rapid.IntRange(0, i).Draw(t, fmt.Sprintf("%s%d", label, i))
		out[i], out[j] = out[j], out[i]
	}
	return out
}

// propReportRun loads root, validates, and renders the report. It returns the
// sorted issues and the report bytes.
func propReportRun(root string) ([]Issue, []byte) {
	entries, loadIssues := Load(root)
	issues := append(append([]Issue{}, loadIssues...), ValidateEntries(entries)...)
	SortIssues(issues)
	var buf bytes.Buffer
	WriteReport(&buf, Summarize(entries, issues), issues)
	return issues, buf.Bytes()
}

// Feature: programming-concepts-catalogue, Property 14: Report is ordered and deterministic
//
// **Validates: Requirements 10.2, 10.7**
func TestPropReportOrderedDeterministic(t *testing.T) {
	rapid.Check(t, func(t *rapid.T) {
		valid := genValidCatalogue(10).Draw(t, "catalogue")
		entries := valid
		if rapid.Bool().Draw(t, "mutate") {
			entries = propReportMutate(t, valid)
		}

		// Two directories with the same files written in different orders.
		rootA, cleanA, err := genWriteTempCatalogue(propReportShuffle(t, "a", entries))
		if err != nil {
			t.Fatalf("write catalogue: %v", err)
		}
		defer cleanA()
		rootB, cleanB, err := genWriteTempCatalogue(propReportShuffle(t, "b", entries))
		if err != nil {
			t.Fatalf("write catalogue: %v", err)
		}
		defer cleanB()

		issuesA, reportA := propReportRun(rootA)
		_, reportB := propReportRun(rootB)
		if !bytes.Equal(reportA, reportB) {
			t.Fatalf("reports differ across write orders:\n%s\n---\n%s", reportA, reportB)
		}

		// Validate must also be independent of the order of its input.
		loaded, loadIssues := Load(rootA)
		shuffled := propReportShuffle(t, "v", loaded)
		viaShuffled := append(append([]Issue{}, loadIssues...), ValidateEntries(shuffled)...)
		SortIssues(viaShuffled)
		var buf bytes.Buffer
		WriteReport(&buf, Summarize(shuffled, viaShuffled), viaShuffled)
		if !bytes.Equal(reportA, buf.Bytes()) {
			t.Fatalf("report depends on entry order:\n%s\n---\n%s", reportA, buf.Bytes())
		}

		// Issues are in ascending path order.
		for i := 1; i < len(issuesA); i++ {
			if issuesA[i-1].Path > issuesA[i].Path {
				t.Fatalf("issues not in path order: %q before %q", issuesA[i-1].Path, issuesA[i].Path)
			}
		}

		// One line per issue, after the seven summary lines, in issue order.
		lines := strings.Split(strings.TrimSuffix(string(reportA), "\n"), "\n")
		const summaryLines = 7
		if len(lines) != summaryLines+len(issuesA) {
			t.Fatalf("got %d lines, want %d summary + %d issues:\n%s", len(lines), summaryLines, len(issuesA), reportA)
		}
		for i, is := range issuesA {
			want := is.Message
			if is.Path != "" {
				want = is.Path + ": " + is.Message
			}
			if lines[summaryLines+i] != want {
				t.Fatalf("issue line %d = %q, want %q", i, lines[summaryLines+i], want)
			}
		}
		if want := fmt.Sprintf("Errors: %d", len(issuesA)); lines[summaryLines-1] != want {
			t.Fatalf("errors line = %q, want %q", lines[summaryLines-1], want)
		}
	})
}
