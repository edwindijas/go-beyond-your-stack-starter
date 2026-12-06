package catalogue

import (
	"encoding/json"
	"fmt"
	"os"
	"path"
	"path/filepath"
)

// LangCoverage holds the counts for one language across the whole catalogue.
type LangCoverage struct {
	Key      string
	Mappings int // concepts where the language has at least one non-null source or target
	Sources  int // concepts where the language is a source with a non-null source
	Targets  int // concepts where the language is a target with a non-null target
	Snippets int // concepts with a snippet for the language
}

// CheckCoverage reads comparison.json and snippets.json for every entry and
// returns file-presence and JSON errors, an error for each language unused in
// the whole catalogue, a warning for each concept whose comparison holds no
// real mapping, and one LangCoverage per language in langs (same order).
//
// It is the single source of "missing file" and "invalid JSON" errors for
// these two files. It does not check the schema; CheckComparison and
// CheckSnippets do that. The registry is accepted for interface symmetry with
// those checks and is not consulted.
func CheckCoverage(root string, entries []Entry, langs []Language, reg Registry) (issues []Issue, cov []LangCoverage) {
	_ = reg
	cov = make([]LangCoverage, len(langs))
	idx := make(map[string]int, len(langs))
	for i, l := range langs {
		cov[i] = LangCoverage{Key: l.Key}
		idx[l.Key] = i
	}

	for _, e := range entries {
		dir := path.Dir(e.Path)
		cmpRel := path.Join(dir, ComparisonFileName)
		snRel := path.Join(dir, SnippetsFileName)

		if data, ok := coverageRead(root, cmpRel, &issues); ok {
			used, srcs, tgts, hasMapping, ok := coverageScanComparison(data)
			if !ok {
				issues = append(issues, Issue{Path: cmpRel, Severity: SeverityError, Message: "invalid JSON in comparison file"})
			} else {
				if !hasMapping {
					issues = append(issues, Issue{Path: cmpRel, Severity: SeverityWarning, Message: "comparison is empty or contains only empty mappings"})
				}
				for k := range used {
					if i, known := idx[k]; known {
						cov[i].Mappings++
					}
				}
				for k := range srcs {
					if i, known := idx[k]; known {
						cov[i].Sources++
					}
				}
				for k := range tgts {
					if i, known := idx[k]; known {
						cov[i].Targets++
					}
				}
			}
		}

		if data, ok := coverageRead(root, snRel, &issues); ok {
			var sm map[string]json.RawMessage
			if err := json.Unmarshal(data, &sm); err != nil {
				issues = append(issues, Issue{Path: snRel, Severity: SeverityError, Message: "invalid JSON in snippets file: " + err.Error()})
			} else {
				for k := range sm {
					if i, known := idx[k]; known {
						cov[i].Snippets++
					}
				}
			}
		}
	}

	for _, c := range cov {
		if c.Mappings == 0 && c.Snippets == 0 {
			issues = append(issues, Issue{
				Severity: SeverityError,
				Message:  fmt.Sprintf("language %q has no mapping and no snippet in any concept", c.Key),
			})
		}
	}
	return issues, cov
}

// coverageRead reads a file below root; a read failure is appended to issues
// as a missing-file error.
func coverageRead(root, rel string, issues *[]Issue) ([]byte, bool) {
	data, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(rel)))
	if err != nil {
		*issues = append(*issues, Issue{Path: rel, Severity: SeverityError, Message: "missing or unreadable file: " + err.Error()})
		return nil, false
	}
	return data, true
}

// coverageScanComparison leniently scans comparison JSON. It returns the set
// of language keys that appear with a non-null source (as source language) or
// a non-null target (as target language), and whether any non-empty mapping
// exists. ok is false when the data is not a JSON object.
func coverageScanComparison(data []byte) (used, srcs, tgts map[string]bool, hasMapping bool, ok bool) {
	var top map[string]json.RawMessage
	if err := json.Unmarshal(data, &top); err != nil {
		return nil, nil, nil, false, false
	}
	used = map[string]bool{}
	srcs = map[string]bool{}
	tgts = map[string]bool{}
	type ends struct {
		Source *string `json:"source"`
		Target *string `json:"target"`
	}
	for src, raw := range top {
		var targets map[string]json.RawMessage
		if err := json.Unmarshal(raw, &targets); err != nil {
			// Not the target-keyed form: treat a non-empty array as content.
			var arr []json.RawMessage
			if json.Unmarshal(raw, &arr) == nil && len(arr) > 0 {
				used[src] = true
				srcs[src] = true
				hasMapping = true
			}
			continue
		}
		for tgt, rawMaps := range targets {
			var maps []ends
			if err := json.Unmarshal(rawMaps, &maps); err != nil {
				continue
			}
			for _, m := range maps {
				if m.Source != nil {
					used[src] = true
					srcs[src] = true
				}
				if m.Target != nil {
					used[tgt] = true
					tgts[tgt] = true
					hasMapping = true
				}
			}
		}
	}
	return used, srcs, tgts, hasMapping, true
}
