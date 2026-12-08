package catalogue

import (
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

func TestDiscoverFixture(t *testing.T) {
	prog := filepath.Join("testdata", "discover", "programming")
	lang := filepath.Join("testdata", "discover", "lang")

	roots, issues := Discover(prog, lang)

	var names []string
	for _, r := range roots {
		names = append(names, r.Name)
	}
	// "go" has no directory: skipped silently. "empty" has no concept.json.
	if want := []string{"programming", "react", "sql"}; !reflect.DeepEqual(names, want) {
		t.Fatalf("roots = %v, want %v", names, want)
	}
	if roots[0].Dir != prog || roots[1].Dir != filepath.Join(lang, "react") {
		t.Errorf("unexpected root dirs: %+v", roots)
	}

	if len(issues) != 2 {
		t.Fatalf("want 2 issues (empty, orphan), got %+v", issues)
	}
	if !strings.HasSuffix(issues[0].Path, "empty") || !strings.Contains(issues[0].Message, "no concept.json") {
		t.Errorf("issue 0 = %+v", issues[0])
	}
	if !strings.HasSuffix(issues[1].Path, "orphan") || !strings.Contains(issues[1].Message, "not a language_slug") {
		t.Errorf("issue 1 = %+v", issues[1])
	}
	for _, i := range issues {
		if !i.IsError() {
			t.Errorf("issue should be an error: %+v", i)
		}
		if strings.Contains(i.Path, "snipets") || strings.HasSuffix(i.Path, "go") {
			t.Errorf("reserved or skipped directory reported: %+v", i)
		}
	}
}

func TestDiscoverDuplicateSlug(t *testing.T) {
	lang := filepath.Join("testdata", "discover", "dupslug", "lang")
	roots, issues := Discover("prog", lang)

	if len(roots) != 2 || roots[1].Name != "react" {
		t.Errorf("roots = %+v, want programming and one react root", roots)
	}
	if len(issues) != 1 || !strings.Contains(issues[0].Message, `"react" is used by both`) {
		t.Fatalf("issues = %+v", issues)
	}
	if filepath.Base(issues[0].Path) != "skills.json" {
		t.Errorf("issue path = %q", issues[0].Path)
	}
}

func TestDiscoverMissingSkillsFile(t *testing.T) {
	roots, issues := Discover("prog", t.TempDir())
	if len(roots) != 1 || roots[0].Name != "programming" {
		t.Errorf("roots = %+v", roots)
	}
	if len(issues) != 1 || !strings.Contains(issues[0].Message, "cannot read skills file") {
		t.Errorf("issues = %+v", issues)
	}
}

func TestDiscoverIgnoresProgrammingCatalogue(t *testing.T) {
	// Requirement 2.9: discovery never reads the programming directory.
	roots, _ := Discover(filepath.Join("does", "not", "exist"), filepath.Join("testdata", "discover", "lang"))
	if roots[0].Name != "programming" || roots[0].Dir != filepath.Join("does", "not", "exist") {
		t.Errorf("programming root = %+v", roots[0])
	}
}
