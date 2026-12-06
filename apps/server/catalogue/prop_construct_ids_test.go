package catalogue

import (
	"strings"
	"testing"

	"pgregory.net/rapid"
)

// Feature: concept-comparison-snippets, Property 9: Construct ID resolution
// **Validates: Requirements 5.1, 5.3, 5.5, 12.3**

func propConstructIDsLangs() []Language {
	return []Language{{Name: "Python", Key: "python"}, {Name: "Golang", Key: "go"}}
}

// propConstructIDsPool holds candidate ids: registrable ones, then ids that are
// never registered, then one with a prefix that is not a language.
var propConstructIDsPool = []string{
	"python.a", "python.b", "go.a", "go.b", // registrable
	"python.ghost", "go.ghost", "prog.x", // never registered
}

// propConstructIDsHasField reports an error issue about field ("source" or
// "target") that concerns the registry or the prefix.
func propConstructIDsHasField(issues []Issue, field string) bool {
	for _, is := range issues {
		if is.Severity != SeverityError {
			continue
		}
		if strings.Contains(is.Message, field+` "`) &&
			(strings.Contains(is.Message, "construct registry") || strings.Contains(is.Message, "does not have the prefix")) {
			return true
		}
	}
	return false
}

func TestPropConstructIDResolution(t *testing.T) {
	rapid.Check(t, func(t *rapid.T) {
		// Random registry: each registrable id is present or absent.
		reg := Registry{}
		for _, id := range propConstructIDsPool[:4] {
			if rapid.Bool().Draw(t, "reg_"+id) {
				lang := id[:strings.Index(id, ".")]
				reg[lang] = append(reg[lang], Construct{ID: id, Name: "N", Description: "d"})
			}
		}

		src := rapid.SampledFrom(propConstructIDsPool).Draw(t, "source")
		nullTarget := rapid.Bool().Draw(t, "nullTarget")

		m := Mapping{Source: src, Relationship: RelNone, LearningAction: ActionNew}
		var tgt string
		if !nullTarget {
			tgt = rapid.SampledFrom(propConstructIDsPool).Draw(t, "target")
			m.Target = &tgt
			m.Relationship = RelPartial
			m.LearningAction = ActionAdaptAndFill
			m.Scores = Scores{Purpose: 0.5, Syntax: 0.5, Semantics: 0.5, Behaviour: 0.5, Memory: 0.5, TypeSystem: 0.5, Runtime: 0.5}
			m.Overall = 0.5
			m.RelationshipNote = "n"
		}

		cmp := Comparison{"python": {"go": {m}}}
		issues := CheckComparison("c.json", "prog.arrays", cmp, propConstructIDsLangs(), reg)

		bad := func(id, lang string) bool {
			return !reg.Has(id) || !strings.HasPrefix(id, lang+".")
		}
		if got, want := propConstructIDsHasField(issues, "source"), bad(src, "python"); got != want {
			t.Fatalf("source %q: issue reported = %v, want %v; issues: %v", src, got, want, issues)
		}
		wantTarget := !nullTarget && bad(tgt, "go")
		if got := propConstructIDsHasField(issues, "target"); got != wantTarget {
			t.Fatalf("target %q (null=%v): issue reported = %v, want %v; issues: %v", tgt, nullTarget, got, wantTarget, issues)
		}
	})
}
