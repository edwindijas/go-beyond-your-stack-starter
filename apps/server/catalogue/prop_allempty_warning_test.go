package catalogue

import (
	"os"
	"path/filepath"
	"testing"

	"pgregory.net/rapid"
)

var propAllEmptyKeys = []string{"python", "javascript", "go", "java", "sql"}

// propAllEmptyComparison draws a comparison.json body whose mappings are all
// empty (or that is structurally empty).
func propAllEmptyComparison(t *rapid.T) string {
	nSrc := rapid.IntRange(0, 3).Draw(t, "nSrc")
	if nSrc == 0 {
		return rapid.SampledFrom([]string{`{}`, `{"python":{}}`}).Draw(t, "emptyForm")
	}
	body := "{"
	for i := 0; i < nSrc; i++ {
		if i > 0 {
			body += ","
		}
		body += `"` + propAllEmptyKeys[i] + `":{`
		nTgt := rapid.IntRange(0, 2).Draw(t, "nTgt")
		for j := 0; j < nTgt; j++ {
			if j > 0 {
				body += ","
			}
			list := rapid.SampledFrom([]string{
				`[]`,
				`[{"source":null,"target":null}]`,
				`[{"source":null,"target":null},{"source":null,"target":null}]`,
			}).Draw(t, "list")
			body += `"` + propAllEmptyKeys[3+j] + `":` + list
		}
		body += "}"
	}
	return body + "}"
}

// Feature: concept-comparison-snippets, Property 13: All-empty-mapping warning
//
// **Validates: Requirements 13.3**
//
// For any concept whose comparison.json contains only Empty_Mappings (or is
// structurally empty), CheckCoverage reports a SeverityWarning for that
// concept's comparison file. A concept with a real mapping gets no warning.
func TestPropAllEmptyMappingWarning(t *testing.T) {
	rapid.Check(t, func(t *rapid.T) {
		root, err := os.MkdirTemp("", "allempty-warning-*")
		if err != nil {
			t.Fatal(err)
		}
		defer os.RemoveAll(root)

		write := func(rel, data string) {
			p := filepath.Join(root, filepath.FromSlash(rel))
			if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(p, []byte(data), 0o644); err != nil {
				t.Fatal(err)
			}
		}

		langs := []Language{{Name: "Python", Key: "python"}}
		entries := []Entry{
			{Path: "basic/empty-one/concept.json", Concept: Concept{ID: "empty-one"}},
			{Path: "basic/real-one/concept.json", Concept: Concept{ID: "real-one"}},
		}
		write("basic/empty-one/"+ComparisonFileName, propAllEmptyComparison(t))
		write("basic/empty-one/"+SnippetsFileName, `{}`)
		write("basic/real-one/"+ComparisonFileName, `{"python":{"go":[{"source":"a","target":"b"}]}}`)
		write("basic/real-one/"+SnippetsFileName, `{}`)

		issues, _ := CheckCoverage(root, entries, langs, Registry{})

		emptyPath := "basic/empty-one/" + ComparisonFileName
		realPath := "basic/real-one/" + ComparisonFileName
		var emptyWarn bool
		for _, is := range issues {
			if is.Path == emptyPath && is.Severity == SeverityWarning {
				emptyWarn = true
			}
			if is.Path == realPath && is.Severity == SeverityWarning {
				t.Fatalf("unexpected warning for concept with a real mapping: %v", is)
			}
		}
		if !emptyWarn {
			t.Fatalf("no warning for all-empty comparison; issues=%v", issues)
		}
	})
}
