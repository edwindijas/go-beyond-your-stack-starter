package catalogue

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"pgregory.net/rapid"
)

var propRepKeys = []string{"python", "javascript", "go", "java", "sql"}

// propRepWrite writes a file below root, creating directories.
func propRepWrite(t *rapid.T, root, rel string, data []byte) {
	p := filepath.Join(root, filepath.FromSlash(rel))
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(p, data, 0o644); err != nil {
		t.Fatal(err)
	}
}

// Feature: concept-comparison-snippets, Property 18: Coverage report and unused language
//
// **Validates: Requirements 13.1, 13.2**
//
// For any catalogue, the per-language mapping and snippet counts returned by
// CheckCoverage equal counts computed independently from the files, and a
// language with zero mappings and zero snippets produces an error naming it.
func TestPropCoverageReportAndUnusedLanguage(t *testing.T) {
	rapid.Check(t, func(t *rapid.T) {
		root, err := os.MkdirTemp("", "coverage-report-*")
		if err != nil {
			t.Fatal(err)
		}
		defer os.RemoveAll(root)
		nLangs := rapid.IntRange(1, len(propRepKeys)).Draw(t, "nLangs")
		langs := make([]Language, nLangs)
		for i := range langs {
			langs[i] = Language{Name: "Lang " + propRepKeys[i], Key: propRepKeys[i]}
		}

		nConcepts := rapid.IntRange(0, 5).Draw(t, "nConcepts")
		var entries []Entry
		for c := 0; c < nConcepts; c++ {
			id := "concept-" + string(rune('a'+c))
			dir := "basic/" + id
			entries = append(entries, Entry{Path: dir + "/concept.json", Concept: Concept{ID: id}})

			cmp := map[string][]string{}
			sn := map[string]Snippet{}
			for _, l := range langs {
				switch rapid.IntRange(0, 2).Draw(t, "cmp_"+id+l.Key) {
				case 1:
					cmp[l.Key] = []string{}
				case 2:
					cmp[l.Key] = []string{"construct"}
				}
				if rapid.Bool().Draw(t, "sn_"+id+l.Key) {
					sn[l.Key] = Snippet{Language: l.Key, Code: "x", Description: "d"}
				}
			}
			cb, _ := json.Marshal(cmp)
			sb, _ := json.Marshal(sn)
			propRepWrite(t, root, dir+"/"+ComparisonFileName, cb)
			propRepWrite(t, root, dir+"/"+SnippetsFileName, sb)
		}

		issues, cov := CheckCoverage(root, entries, langs, Registry{})

		// Independent count by re-reading the files generically.
		want := map[string]*LangCoverage{}
		for _, l := range langs {
			want[l.Key] = &LangCoverage{Key: l.Key}
		}
		for _, e := range entries {
			dir := filepath.Join(root, filepath.FromSlash(filepath.ToSlash(filepath.Dir(e.Path))))
			var cm map[string][]any
			b, err := os.ReadFile(filepath.Join(dir, ComparisonFileName))
			if err != nil {
				t.Fatal(err)
			}
			if err := json.Unmarshal(b, &cm); err != nil {
				t.Fatal(err)
			}
			for k, v := range cm {
				if w, ok := want[k]; ok && len(v) > 0 {
					w.Mappings++
				}
			}
			var sm map[string]any
			b, err = os.ReadFile(filepath.Join(dir, SnippetsFileName))
			if err != nil {
				t.Fatal(err)
			}
			if err := json.Unmarshal(b, &sm); err != nil {
				t.Fatal(err)
			}
			for k := range sm {
				if w, ok := want[k]; ok {
					w.Snippets++
				}
			}
		}

		if len(cov) != len(langs) {
			t.Fatalf("got %d coverage rows, want %d", len(cov), len(langs))
		}
		for i, l := range langs {
			w := want[l.Key]
			got := cov[i]
			got.Sources, got.Targets = 0, 0 // checked in TestCoverageSourcesAndTargets
			if got != *w {
				t.Fatalf("coverage for %s = %+v, want %+v", l.Key, cov[i], *w)
			}
			named := false
			for _, is := range issues {
				if is.Severity == SeverityError && strings.Contains(is.Message, "no mapping and no snippet") &&
					strings.Contains(is.Message, `"`+l.Key+`"`) {
					named = true
				}
			}
			unused := w.Mappings == 0 && w.Snippets == 0
			if unused != named {
				t.Fatalf("language %s unused=%v but named-error=%v; issues=%v", l.Key, unused, named, issues)
			}
		}
	})
}
