package catalogue

import (
	"path/filepath"
	"strings"
	"testing"
)

func crossEntry(cat, id, level string, supported []string, prereqs ...string) Entry {
	return Entry{
		Path:      cat + "/" + id + "/concept.json",
		Catalogue: cat,
		Concept: Concept{
			ID: id, Level: level, Supported: supported, Prerequisites: prereqs,
		},
	}
}

func crossSkills() []SkillSlug {
	return []SkillSlug{
		{Slug: "javascript"},
		{Slug: "react", Ancestors: []string{"javascript"}},
		{Slug: "sql"},
	}
}

func TestValidateAllCrossDuplicateID(t *testing.T) {
	entries := []Entry{
		crossEntry("programming", "prog.x", "basic", []string{"*"}),
		crossEntry("react", "prog.x", "basic", []string{"react"}),
	}
	got := ValidateAll(entries, crossSkills())
	if len(got) != 2 || !hasMsg(got, "duplicate id \"prog.x\" across catalogues") {
		t.Fatalf("issues = %v", got)
	}
	if got[0].Path == got[1].Path {
		t.Errorf("both files must be reported: %v", got)
	}
}

func TestValidateAllDuplicateInsideOneCatalogueIsLeftToNaming(t *testing.T) {
	entries := []Entry{
		crossEntry("programming", "prog.x", "basic", []string{"*"}),
		{Path: "programming/other/concept.json", Catalogue: "programming", Concept: Concept{ID: "prog.x", Level: "basic", Supported: []string{"*"}}},
	}
	if got := ValidateAll(entries, crossSkills()); len(got) != 0 {
		t.Fatalf("issues = %v", got)
	}
}

func TestValidateAllReferenceDirection(t *testing.T) {
	prog := crossEntry("programming", "prog.a", "basic", []string{"*"})
	prog.Concept.RelatedConcepts = []string{"react.c"}
	react := crossEntry("react", "react.c", "basic", []string{"react"}, "prog.a", "sql.s")
	react.Concept.RelatedConcepts = []string{"prog.a"}
	sql := crossEntry("sql", "sql.s", "basic", []string{"sql"})

	got := ValidateAll([]Entry{prog, react, sql}, crossSkills())
	if !hasMsg(got, "programming concepts must not reference skill concepts") {
		t.Errorf("programming -> skill not reported: %v", got)
	}
	if !hasMsg(got, "must not reference another skill's concepts") {
		t.Errorf("skill -> skill not reported: %v", got)
	}
	for _, is := range got {
		if strings.Contains(is.Message, `"prog.a"`) && strings.HasPrefix(is.Path, "react") {
			t.Errorf("skill -> programming prerequisite/related must be allowed: %v", is)
		}
	}
}

func TestValidateAllSkillParentOrSubConceptsInProgrammingRejected(t *testing.T) {
	prog := crossEntry("programming", "prog.a", "basic", []string{"*"})
	react := crossEntry("react", "react.c", "basic", []string{"react"})
	parent := "prog.a"
	react.Concept.ParentID = &parent
	react.Concept.SubConcepts = []string{"prog.a"}
	got := ValidateAll([]Entry{prog, react}, crossSkills())
	if !hasMsg(got, `field "parent_id" references programming concept`) ||
		!hasMsg(got, `field "sub_concepts" references programming concept`) {
		t.Fatalf("issues = %v", got)
	}
}

func TestValidateAllCoverage(t *testing.T) {
	cases := []struct {
		name      string
		prereq    []string
		dependent []string
		wantErr   bool
	}{
		{"universal prerequisite", []string{"*"}, []string{"react"}, false},
		{"same slug", []string{"react"}, []string{"react"}, false},
		{"ancestor slug covers", []string{"javascript"}, []string{"react"}, false},
		{"descendant does not cover ancestor", []string{"react"}, []string{"javascript"}, true},
		{"unrelated slug", []string{"sql"}, []string{"react"}, true},
		{"one of two slugs not covered", []string{"react"}, []string{"react", "sql"}, true},
		{"all slugs covered", []string{"javascript", "sql"}, []string{"react", "sql"}, false},
		{"universal dependent needs universal", []string{"javascript"}, []string{"*"}, true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			p := crossEntry("programming", "prog.p", "basic", tc.prereq)
			c := crossEntry("programming", "prog.c", "basic", tc.dependent, "prog.p")
			got := ValidateAll([]Entry{p, c}, crossSkills())
			if tc.wantErr != (len(got) > 0) {
				t.Fatalf("wantErr=%v, issues=%v", tc.wantErr, got)
			}
			if tc.wantErr && (got[0].Path != c.Path || !strings.Contains(got[0].Message, "does not cover")) {
				t.Errorf("issue = %+v", got[0])
			}
		})
	}
}

func TestValidateAllCoverageAppliesToParent(t *testing.T) {
	p := crossEntry("programming", "prog.p", "basic", []string{"sql"})
	c := crossEntry("programming", "prog.c", "basic", []string{"react"})
	parent := "prog.p"
	c.Concept.ParentID = &parent
	got := ValidateAll([]Entry{p, c}, crossSkills())
	if !hasMsg(got, `field "parent_id" "prog.p"`) {
		t.Fatalf("issues = %v", got)
	}
}

func TestValidateAllLevelRuleAcrossCatalogues(t *testing.T) {
	p := crossEntry("programming", "prog.p", "advanced", []string{"*"})
	c := crossEntry("react", "react.c", "basic", []string{"react"}, "prog.p")
	got := ValidateAll([]Entry{p, c}, crossSkills())
	if len(got) != 1 || !strings.Contains(got[0].Message, "is above the level") {
		t.Fatalf("issues = %v", got)
	}
	// Same level and a lower prerequisite level are fine.
	p.Concept.Level = "basic"
	c.Concept.Level = "intermediate"
	if got := ValidateAll([]Entry{p, c}, crossSkills()); len(got) != 0 {
		t.Fatalf("issues = %v", got)
	}
}

func TestLoadSkillSlugChains(t *testing.T) {
	chains := loadSkillSlugChains(filepath.Join("testdata", "all_valid", "lang", "skills.json"))
	if len(chains) != 3 || chains[1].Slug != "react" || len(chains[1].Ancestors) != 1 || chains[1].Ancestors[0] != "javascript" {
		t.Fatalf("chains = %+v", chains)
	}
	if loadSkillSlugChains(filepath.Join("testdata", "missing.json")) != nil {
		t.Error("unreadable file must give nil")
	}
}

func TestValidateAllRootsValid(t *testing.T) {
	res := ValidateAllRoots(filepath.Join("testdata", "all_valid"))
	for _, is := range res.Programming.Issues {
		if is.IsError() && strings.HasSuffix(is.Path, ConceptFileName) {
			t.Errorf("programming issue: %+v", is)
		}
	}
	if len(res.Skills) != 2 || res.Skills[0].Name != "react" || res.Skills[1].Name != "sql" {
		t.Fatalf("skills = %+v", res.Skills)
	}
	for _, s := range res.Skills {
		if len(s.Issues) != 0 {
			t.Errorf("skill %s issues: %v", s.Name, s.Issues)
		}
	}
	if res.Skills[0].Summary.Total != 2 || res.Skills[0].Summary.Basic != 1 || res.Skills[0].Summary.Intermediate != 1 {
		t.Errorf("react summary = %+v", res.Skills[0].Summary)
	}
	if len(res.Shared) != 0 {
		t.Errorf("shared issues: %v", res.Shared)
	}
	if res.Programming.Summary.Total != 2 {
		t.Errorf("programming total = %d", res.Programming.Summary.Total)
	}
}

func TestValidateAllRootsBad(t *testing.T) {
	res := ValidateAllRoots(filepath.Join("testdata", "all_bad"))
	if res.ExitCode != 1 {
		t.Fatalf("exit code = %d", res.ExitCode)
	}
	for _, want := range []string{
		"programming concepts must not reference skill concepts",
		"must not reference another skill's concepts",
		`field "parent_id" references programming concept`,
		`field "prerequisites" "prog.sql-only"`,
		`prerequisite "prog.deep-topic" (level advanced) is above`,
	} {
		if !hasMsg(res.Shared, want) {
			t.Errorf("missing shared issue %q in %v", want, res.Shared)
		}
	}
	for _, is := range res.Shared {
		if !strings.HasPrefix(is.Path, "testdata/all_bad/") {
			t.Errorf("shared issue path not qualified: %+v", is)
		}
	}
	// Per-root reference checks must accept prog. IDs, so no "missing concept".
	for _, s := range res.Skills {
		if hasMsg(s.Issues, `missing concept "prog.`) {
			t.Errorf("skill %s: prog reference reported as missing: %v", s.Name, s.Issues)
		}
	}
}

func TestValidateAllRootsMissingData(t *testing.T) {
	res := ValidateAllRoots(filepath.Join("testdata", "does-not-exist"))
	if res.ExitCode != 1 || len(res.Skills) != 0 {
		t.Fatalf("result = %+v", res)
	}
}
