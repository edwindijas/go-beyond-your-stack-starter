package catalogue

import (
	"strings"
	"testing"

	"pgregory.net/rapid"
)

// Feature: concept-comparison-snippets, Property 10: Duplicate mapping and Empty_Mapping exclusivity
// **Validates: Requirements 5.6, 5.7**

func propDupMappingLangs() []Language {
	return []Language{{Name: "Golang", Key: "go"}, {Name: "Python", Key: "python"}}
}

func propDupMappingReg() Registry {
	return Registry{
		"go":     {{ID: "go.a", Name: "A", Description: "d"}, {ID: "go.b", Name: "B", Description: "d"}},
		"python": {{ID: "python.x", Name: "X", Description: "d"}, {ID: "python.y", Name: "Y", Description: "d"}},
	}
}

// propDupMappingDraw draws one mapping that is valid on its own. A nil
// target makes it an Empty_Mapping; its source may be null ("") or a construct.
func propDupMappingDraw(t *rapid.T) Mapping {
	if rapid.Bool().Draw(t, "empty") {
		return Mapping{
			Source:         rapid.SampledFrom([]string{"", "go.a", "go.b"}).Draw(t, "emptySource"),
			Relationship:   RelNone,
			LearningAction: ActionNew,
		}
	}
	h := 0.5
	return Mapping{
		Source:           rapid.SampledFrom([]string{"go.a", "go.b"}).Draw(t, "source"),
		Target:           strPtr(rapid.SampledFrom([]string{"python.x", "python.y"}).Draw(t, "target")),
		Scores:           Scores{h, h, h, h, h, h, h},
		Overall:          h,
		Relationship:     RelPartial,
		LearningAction:   ActionAdaptAndFill,
		RelationshipNote: "n",
	}
}

func propDupMappingKey(m Mapping) string {
	return m.Source + "|" + targetText(m.Target)
}

func TestPropDupMappingAndEmptyExclusivity(t *testing.T) {
	rapid.Check(t, func(t *rapid.T) {
		ms := rapid.SliceOfN(rapid.Custom(propDupMappingDraw), 1, 6).Draw(t, "mappings")

		wantDup := false
		seen := map[string]bool{}
		empties, others := 0, 0
		for _, m := range ms {
			k := propDupMappingKey(m)
			if seen[k] {
				wantDup = true
			}
			seen[k] = true
			if m.Target == nil {
				empties++
			} else {
				others++
			}
		}
		wantMixed := empties > 0 && others > 0

		issues := CheckComparison("c.json", "prog.arrays",
			Comparison{"go": {"python": ms}}, propDupMappingLangs(), propDupMappingReg())

		gotDup, gotMixed := false, false
		for _, is := range issues {
			switch {
			case strings.Contains(is.Message, "duplicate mapping"):
				gotDup = true
			case strings.Contains(is.Message, "Empty_Mapping"):
				gotMixed = true
			}
		}
		if gotDup != wantDup {
			t.Fatalf("duplicate issue = %v, want %v for %+v: %v", gotDup, wantDup, ms, issues)
		}
		if gotMixed != wantMixed {
			t.Fatalf("exclusivity issue = %v, want %v for %+v: %v", gotMixed, wantMixed, ms, issues)
		}
	})
}
