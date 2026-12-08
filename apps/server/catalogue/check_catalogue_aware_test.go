package catalogue

import (
	"path/filepath"
	"testing"

	"pgregory.net/rapid"
)

func loadFixture(t *testing.T, dir, cat string) []Entry {
	t.Helper()
	entries, issues := Load(filepath.Join("testdata", dir, "react"))
	if len(issues) != 0 {
		t.Fatalf("load issues: %v", issues)
	}
	for i := range entries {
		entries[i].Catalogue = cat
	}
	return entries
}

func TestSkillCatalogueReferencesResolveAgainstExtraIDs(t *testing.T) {
	entries := loadFixture(t, "skill_valid", "react")

	if !hasMsg(ValidateEntries(entries), "missing concept \"prog.what-is-programming\"") {
		t.Fatal("ValidateEntries must report the prog. reference as missing")
	}
	extra := map[string]bool{"prog.what-is-programming": true}
	if got := ValidateEntriesWith(entries, extra); len(got) != 0 {
		t.Fatalf("unexpected issues with extra IDs: %v", got)
	}
}

func TestSkillCatalogueBadFixture(t *testing.T) {
	entries := loadFixture(t, "skill_bad_refs", "react")
	got := ValidateEntriesWith(entries, map[string]bool{"prog.what-is-programming": true})
	if !hasMsg(got, "must be \"react.\"") {
		t.Errorf("want ID prefix issue, got %v", got)
	}
	if !hasMsg(got, "missing concept \"prog.missing\"") {
		t.Errorf("want missing reference issue, got %v", got)
	}
}

func TestValidateEntriesNilMatchesWith(t *testing.T) {
	entries := loadFixture(t, "skill_bad_refs", "react")
	a, b := ValidateEntries(entries), ValidateEntriesWith(entries, nil)
	if len(a) != len(b) {
		t.Fatalf("ValidateEntries and ValidateEntriesWith(nil) differ: %v vs %v", a, b)
	}
}

func TestValidIDIn(t *testing.T) {
	tests := []struct {
		cat, id string
		want    bool
	}{
		{"", "prog.a", true},
		{"programming", "prog.a-b.c", true},
		{"programming", "react.a", false},
		{"react", "react.components", true},
		{"react", "react.a.b-c", true},
		{"react", "prog.components", false},
		{"react", "react", false},
		{"react", "reactx.a", false},
		{"react", "react.A", false},
		{"c++", "c++.pointers", true},
		{"c++", "cxx.pointers", false},
	}
	for _, tc := range tests {
		if got := validIDIn(tc.cat, tc.id); got != tc.want {
			t.Errorf("validIDIn(%q, %q) = %v, want %v", tc.cat, tc.id, got, tc.want)
		}
	}
}

func TestEmptyCatalogueBehavesAsProgramming(t *testing.T) {
	rapid.Check(t, func(t *rapid.T) {
		id := rapid.StringMatching(`[a-z]{1,5}(\.[a-z0-9-]{1,5}){0,3}`).Draw(t, "id")
		if validIDIn("", id) != validIDIn("programming", id) || validIDIn("", id) != ValidID(id) {
			t.Fatalf("empty catalogue differs from programming for %q", id)
		}
	})
}

func TestSkillIDMustUseSlugPrefix(t *testing.T) {
	rapid.Check(t, func(t *rapid.T) {
		slug := rapid.StringMatching(`[a-z][a-z0-9]{0,6}`).Draw(t, "slug")
		seg := rapid.StringMatching(`[a-z0-9]{1,6}`).Draw(t, "seg")
		if !validIDIn(slug, slug+"."+seg) {
			t.Fatalf("%s.%s should be valid in %s", slug, seg, slug)
		}
		if slug != "prog" && validIDIn(slug, "prog."+seg) {
			t.Fatalf("prog.%s should be invalid in %s", seg, slug)
		}
	})
}
