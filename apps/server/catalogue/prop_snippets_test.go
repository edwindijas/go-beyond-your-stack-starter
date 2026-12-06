package catalogue

import (
	"encoding/json"
	"testing"

	"pgregory.net/rapid"
)

// Feature: concept-comparison-snippets, Property 11: Snippet structure
// **Validates: Requirements 10.2, 10.3, 10.4, 10.5, 10.6**
func TestPropSnippetStructure(t *testing.T) {
	tutor := []Language{
		{Name: "Python", Key: "python"},
		{Name: "Golang", Key: "go"},
		{Name: "Java", Key: "java"},
	}
	keyPool := []string{"python", "go", "java", "ruby", "rust", "", "Python"}
	known := map[string]bool{"python": true, "go": true, "java": true}

	rapid.Check(t, func(t *rapid.T) {
		text := rapid.OneOf(
			rapid.Just(""),
			rapid.StringMatching(`[a-z][a-z0-9 ]{0,10}`),
		)
		keys := rapid.SliceOfNDistinct(rapid.SampledFrom(keyPool), 0, len(keyPool), rapid.ID[string]).Draw(t, "keys")

		raw := Snippets{}
		wantIssue := false
		for _, k := range keys {
			lang := k
			if rapid.Bool().Draw(t, "mismatch:"+k) {
				lang = rapid.SampledFrom(append([]string{"other", ""}, keyPool...)).Draw(t, "lang:"+k)
			}
			s := Snippet{
				Language:    lang,
				Code:        text.Draw(t, "code:"+k),
				Description: text.Draw(t, "desc:"+k),
			}
			raw[k] = s
			if !known[k] || s.Language != k || s.Code == "" || s.Description == "" {
				wantIssue = true
			}
		}

		issues := CheckSnippets("p/snippets.json", raw, tutor)
		if wantIssue != (len(issues) > 0) {
			t.Fatalf("wantIssue=%v but got %v for %+v", wantIssue, issues, raw)
		}
		for _, is := range issues {
			if is.Path != "p/snippets.json" || !is.IsError() {
				t.Fatalf("bad issue: %+v", is)
			}
		}

		data, err := json.Marshal(raw)
		if err != nil {
			t.Fatal(err)
		}
		bIssues := CheckSnippetsBytes("p/snippets.json", data, tutor)
		if len(bIssues) != len(issues) {
			t.Fatalf("bytes variant issues %v differ from %v", bIssues, issues)
		}
		for i := range issues {
			if bIssues[i] != issues[i] {
				t.Fatalf("bytes variant issue %d: %v != %v", i, bIssues[i], issues[i])
			}
		}
	})
}
