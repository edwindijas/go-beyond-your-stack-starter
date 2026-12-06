package catalogue

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// Example and edge-case tests for the comparison and snippets checks.
// Validates: Requirements 2.3, 2.4, 6.3, 6.4, 6.6, 9.3, 13.3.

const cmpExSkillsPath = "../data/lang/skills.json"

func cmpExWrite(t *testing.T, path, content string) string {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
	return path
}

func cmpExMapping(t *testing.T, source, target string) Mapping {
	t.Helper()
	s := Scores{0.5, 0.5, 0.5, 0.5, 0.5, 0.5, 0.5}
	return Mapping{
		Source: source, Target: &target, Scores: s, Overall: Overall(s),
		Relationship: RelPartial, LearningAction: ActionAdaptAndFill,
	}
}

func cmpExJSON(t *testing.T, v any) string {
	t.Helper()
	b, err := json.Marshal(v)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

func cmpExCountErrors(issues []Issue) int {
	n := 0
	for _, is := range issues {
		if is.Severity == SeverityError || is.Severity == "" {
			n++
		}
	}
	return n
}

func TestCmpExRealSkillsHaveFifteenLanguageKeys(t *testing.T) {
	langs, issues := LoadLanguages(cmpExSkillsPath)
	if len(issues) != 0 {
		t.Fatalf("unexpected issues: %v", issues)
	}
	// LoadLanguages keeps skills.json file order (design Property 1, task 1.1).
	want := []string{"sql", "javascript", "python", "typescript", "nodejs", "java", "php", "css", "csharp", "html", "cpp", "dart", "go", "bash", "kotlin"}
	if len(langs) != len(want) {
		t.Fatalf("got %d languages, want %d: %v", len(langs), len(want), langs)
	}
	for i, k := range want {
		if langs[i].Key != k {
			t.Errorf("langs[%d].Key = %q, want %q", i, langs[i].Key, k)
		}
	}
}

func TestCmpExSkillWithoutKeyIsIssue(t *testing.T) {
	dir := t.TempDir()
	p := cmpExWrite(t, filepath.Join(dir, "skills.json"),
		`[{"name":"Golang","type":"language","can_tutor":true},{"name":"Zig","type":"language","can_tutor":true}]`)
	langs, issues := LoadLanguages(p)
	if len(langs) != 1 || langs[0].Key != "go" {
		t.Fatalf("langs = %v, want only go", langs)
	}
	if len(issues) != 1 || !strings.Contains(issues[0].Message, "Zig") {
		t.Fatalf("issues = %v, want one issue naming Zig", issues)
	}
}

func TestCmpExMissingRegistryFile(t *testing.T) {
	reg, issues := LoadRegistry(filepath.Join(t.TempDir(), "nope.json"), nil)
	if reg != nil {
		t.Errorf("registry = %v, want nil", reg)
	}
	if len(issues) != 1 || !strings.Contains(issues[0].Message, "cannot read construct registry") {
		t.Fatalf("issues = %v", issues)
	}
}

func TestCmpExEmptyComparisonWarns(t *testing.T) {
	root := t.TempDir()
	langs := []Language{{Name: "Golang", Key: "go"}}
	entries := []Entry{{Path: "basic/a/concept.json", Concept: Concept{ID: "a"}}}
	cmpExWrite(t, filepath.Join(root, "basic/a/comparison.json"), `{}`)
	cmpExWrite(t, filepath.Join(root, "basic/a/snippets.json"), `{}`)

	issues, _ := CheckCoverage(root, entries, langs, Registry{})
	found := false
	for _, is := range issues {
		if is.Severity == SeverityWarning && is.Path == "basic/a/comparison.json" && strings.Contains(is.Message, "empty") {
			found = true
		}
	}
	if !found {
		t.Fatalf("no empty-comparison warning in %v", issues)
	}
}

func TestCmpExOneToMany(t *testing.T) {
	root := t.TempDir()
	langs := []Language{{Name: "Golang", Key: "go"}}
	reg := Registry{"go": {
		{ID: "go.slices", Name: "Slices", Description: "d"},
		{ID: "go.arrays", Name: "Arrays", Description: "d"},
	}}
	entries := []Entry{{Path: "basic/lists/concept.json", Concept: Concept{ID: "lists"}}}
	cmp := Comparison{"prog": {"go": {cmpExMapping(t, "lists", "go.slices"), cmpExMapping(t, "lists", "go.arrays")}}}
	cmpExWrite(t, filepath.Join(root, "basic/lists/comparison.json"), cmpExJSON(t, cmp))
	cmpExWrite(t, filepath.Join(root, "basic/lists/snippets.json"),
		`{"go":{"language":"go","code":"x := []int{}","description":"slice"}}`)

	issues, cov := CheckCoverage(root, entries, langs, reg)
	if n := cmpExCountErrors(issues); n != 0 {
		t.Fatalf("unexpected issues: %v", issues)
	}
	if len(cov) != 1 || cov[0].Mappings != 1 || cov[0].Snippets != 1 {
		t.Fatalf("coverage = %v, want 1 concept with mappings and 1 snippet", cov)
	}
}

func TestCmpExManyToOne(t *testing.T) {
	root := t.TempDir()
	langs := []Language{{Name: "Golang", Key: "go"}}
	reg := Registry{"go": {{ID: "go.slices", Name: "Slices", Description: "d"}}}
	var entries []Entry
	for _, id := range []string{"lists", "arrays"} {
		entries = append(entries, Entry{Path: "basic/" + id + "/concept.json", Concept: Concept{ID: id}})
		cmp := Comparison{"prog": {"go": {cmpExMapping(t, id, "go.slices")}}}
		cmpExWrite(t, filepath.Join(root, "basic", id, "comparison.json"), cmpExJSON(t, cmp))
		cmpExWrite(t, filepath.Join(root, "basic", id, "snippets.json"),
			`{"go":{"language":"go","code":"x := 1","description":"d"}}`)
	}

	issues, cov := CheckCoverage(root, entries, langs, reg)
	if n := cmpExCountErrors(issues); n != 0 {
		t.Fatalf("unexpected issues: %v", issues)
	}
	if cov[0].Mappings != 2 {
		t.Fatalf("Mappings = %d, want 2", cov[0].Mappings)
	}
}

func TestCmpExRelationshipBoundaries(t *testing.T) {
	tests := []struct {
		score float64
		want  string
	}{
		{0.09, RelNone},
		{0.10, RelDifferent},
		{0.39, RelDifferent},
		{0.40, RelPartial},
		{0.69, RelPartial},
		{0.70, RelSimilar},
		{0.89, RelSimilar},
		{0.90, RelEquivalent},
	}
	for _, tc := range tests {
		if got := SuggestedRelationship(tc.score); got != tc.want {
			t.Errorf("SuggestedRelationship(%v) = %q, want %q", tc.score, got, tc.want)
		}
	}
}

func TestCoverageSourcesAndTargets(t *testing.T) {
	root := t.TempDir()
	langs := []Language{{Name: "Python", Key: "python"}, {Name: "Golang", Key: "go"}}
	entries := []Entry{{Path: "basic/a/concept.json", Concept: Concept{ID: "a"}}}
	cmpExWrite(t, filepath.Join(root, "basic/a/comparison.json"),
		`{"python":{"go":[{"source":"python.list","target":"go.slices"}]}}`)
	cmpExWrite(t, filepath.Join(root, "basic/a/snippets.json"), `{}`)

	_, cov := CheckCoverage(root, entries, langs, Registry{})
	if cov[0].Sources != 1 || cov[0].Targets != 0 || cov[1].Sources != 0 || cov[1].Targets != 1 {
		t.Fatalf("coverage = %+v", cov)
	}
}
