package catalogue

import (
	"fmt"
	"strings"
	"testing"

	"pgregory.net/rapid"
)

// propMatrixValid builds a complete, well-formed comparison for langs, with
// one equivalent mapping per ordered language pair, and a registry holding
// the construct each mapping uses.
func propMatrixValid(langs []Language) (Comparison, Registry) {
	reg := Registry{}
	for _, l := range langs {
		reg[l.Key] = []Construct{{ID: l.Key + ".thing", Name: "Thing", Description: "A thing."}}
	}
	cmp := Comparison{}
	for _, s := range langs {
		cmp[s.Key] = map[string][]Mapping{}
		for _, t := range langs {
			if s.Key == t.Key {
				continue
			}
			tgt := t.Key + ".thing"
			cmp[s.Key][t.Key] = []Mapping{{
				Source:         s.Key + ".thing",
				Target:         &tgt,
				Scores:         Scores{1, 1, 1, 1, 1, 1, 1},
				Overall:        1,
				Relationship:   RelEquivalent,
				LearningAction: ActionIgnore,
			}}
		}
	}
	return cmp, reg
}

// Feature: concept-comparison-snippets, Property 8: Matrix completeness
//
// A comparison otherwise well-formed yields an issue exactly when some source
// key is missing, some target key is missing under a present source, a
// language maps to itself, a key is outside the tutor set, or a target array
// is empty.
//
// **Validates: Requirements 4.2, 4.3, 4.4, 4.7, 12.4**
func TestPropMatrixCompleteness(t *testing.T) {
	const (
		mutNone = iota
		mutMissingSource
		mutMissingTarget
		mutSelfMap
		mutUnknownSource
		mutUnknownTarget
		mutEmptyArray
	)
	wantMsg := map[int]string{
		mutMissingSource: "missing source language",
		mutMissingTarget: "missing target language",
		mutSelfMap:       "maps to itself",
		mutUnknownSource: "is not a tutor language",
		mutUnknownTarget: "is not a tutor language",
		mutEmptyArray:    "target array is empty",
	}

	rapid.Check(t, func(t *rapid.T) {
		n := rapid.IntRange(2, 5).Draw(t, "n")
		keys := rapid.SliceOfNDistinct(rapid.StringMatching(`[a-z]{2,6}`), n, n,
			func(s string) string { return s }).Draw(t, "keys")
		langs := make([]Language, n)
		for i, k := range keys {
			langs[i] = Language{Name: strings.ToUpper(k), Key: k}
		}
		cmp, reg := propMatrixValid(langs)

		mut := rapid.IntRange(mutNone, mutEmptyArray).Draw(t, "mutation")
		src := rapid.SampledFrom(keys).Draw(t, "src")
		var tgt string
		for _, k := range keys {
			if k != src {
				tgt = rapid.SampledFrom(keys).Filter(func(k string) bool { return k != src }).Draw(t, "tgt")
				break
			}
		}
		switch mut {
		case mutMissingSource:
			delete(cmp, src)
		case mutMissingTarget:
			delete(cmp[src], tgt)
		case mutSelfMap:
			cmp[src][src] = cmp[src][tgt]
		case mutUnknownSource:
			cmp["ZZ-unknown"] = map[string][]Mapping{}
		case mutUnknownTarget:
			cmp[src]["ZZ-unknown"] = cmp[src][tgt]
		case mutEmptyArray:
			cmp[src][tgt] = []Mapping{}
		}

		issues := CheckComparison("c/comparison.json", "prog.c", cmp, langs, reg)
		if mut == mutNone {
			if len(issues) != 0 {
				t.Fatalf("complete matrix reported issues: %v", issues)
			}
			return
		}
		if len(issues) == 0 {
			t.Fatalf("mutation %d (src %q, tgt %q) reported no issue", mut, src, tgt)
		}
		found := false
		for _, is := range issues {
			if strings.Contains(is.Message, wantMsg[mut]) {
				found = true
			}
		}
		if !found {
			t.Fatalf("mutation %d: no issue contains %q; got %s", mut, wantMsg[mut], fmt.Sprint(issues))
		}
	})
}
