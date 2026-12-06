package catalogue

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"pgregory.net/rapid"
)

var propCntKeys = []string{"python", "javascript", "go", "java", "sql", "rust"}

// Feature: concept-comparison-snippets, Property 12: Coverage counts and unused-language detection
//
// **Validates: Requirements 13.1, 13.2**
func TestPropCoverageCountsAndUnusedLanguages(t *testing.T) {
	rapid.Check(t, func(t *rapid.T) {
		root, err := os.MkdirTemp("", "coverage-counts-*")
		if err != nil {
			t.Fatal(err)
		}
		defer os.RemoveAll(root)
		nLangs := rapid.IntRange(1, len(propCntKeys)).Draw(t, "nLangs")
		langs := make([]Language, nLangs)
		for i := range langs {
			langs[i] = Language{Name: "Lang " + propCntKeys[i], Key: propCntKeys[i]}
		}

		nConcepts := rapid.IntRange(0, 6).Draw(t, "nConcepts")
		var entries []Entry
		for c := 0; c < nConcepts; c++ {
			id := "concept-" + string(rune('a'+c))
			dir := "basic/" + id
			entries = append(entries, Entry{Path: dir + "/concept.json", Concept: Concept{ID: id}})

			// comparison: source -> target -> [{source, target}] with nullable ends
			cmp := map[string]map[string][]map[string]any{}
			sn := map[string]Snippet{}
			for _, s := range langs {
				for _, tg := range langs {
					if s.Key == tg.Key {
						continue
					}
					n := rapid.IntRange(0, 2).Draw(t, "n_"+id+s.Key+tg.Key)
					for i := 0; i < n; i++ {
						m := map[string]any{"source": nil, "target": nil}
						if rapid.Bool().Draw(t, "hs") {
							m["source"] = "src-construct"
						}
						if rapid.Bool().Draw(t, "ht") {
							m["target"] = "tgt-construct"
						}
						if cmp[s.Key] == nil {
							cmp[s.Key] = map[string][]map[string]any{}
						}
						cmp[s.Key][tg.Key] = append(cmp[s.Key][tg.Key], m)
					}
				}
				if rapid.IntRange(0, 3).Draw(t, "sn_"+id+s.Key) == 0 {
					sn[s.Key] = Snippet{Language: s.Key, Code: "x", Description: "d"}
				}
			}
			cb, _ := json.Marshal(cmp)
			sb, _ := json.Marshal(sn)
			propRepWrite(t, root, dir+"/"+ComparisonFileName, cb)
			propRepWrite(t, root, dir+"/"+SnippetsFileName, sb)
		}

		issues, cov := CheckCoverage(root, entries, langs, Registry{})

		// Independent recount by generically re-reading the files.
		want := map[string]*LangCoverage{}
		for _, l := range langs {
			want[l.Key] = &LangCoverage{Key: l.Key}
		}
		for _, e := range entries {
			dir := filepath.Join(root, filepath.FromSlash(filepath.Dir(e.Path)))
			b, err := os.ReadFile(filepath.Join(dir, ComparisonFileName))
			if err != nil {
				t.Fatal(err)
			}
			var raw map[string]map[string][]map[string]any
			if err := json.Unmarshal(b, &raw); err != nil {
				t.Fatal(err)
			}
			used := map[string]bool{}
			for src, tgts := range raw {
				for tgt, ms := range tgts {
					for _, m := range ms {
						if m["source"] != nil {
							used[src] = true
						}
						if m["target"] != nil {
							used[tgt] = true
						}
					}
				}
			}
			for k := range used {
				want[k].Mappings++
			}
			b, err = os.ReadFile(filepath.Join(dir, SnippetsFileName))
			if err != nil {
				t.Fatal(err)
			}
			var sm map[string]any
			if err := json.Unmarshal(b, &sm); err != nil {
				t.Fatal(err)
			}
			for k := range sm {
				want[k].Snippets++
			}
		}

		if len(cov) != len(langs) {
			t.Fatalf("got %d coverage rows, want %d", len(cov), len(langs))
		}
		for i, l := range langs {
			// Sources/Targets are checked in TestCoverageSourcesAndTargets.
			got := cov[i]
			got.Sources, got.Targets = 0, 0
			if got != *want[l.Key] {
				t.Fatalf("coverage for %s = %+v, want %+v", l.Key, cov[i], *want[l.Key])
			}
			named := false
			for _, is := range issues {
				if is.Severity == SeverityError && strings.Contains(is.Message, `"`+l.Key+`"`) {
					named = true
				}
			}
			unused := want[l.Key].Mappings == 0 && want[l.Key].Snippets == 0
			if unused != named {
				t.Fatalf("language %s unused=%v but named-error=%v; issues=%v", l.Key, unused, named, issues)
			}
		}
	})
}
