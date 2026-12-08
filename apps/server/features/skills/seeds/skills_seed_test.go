package seeds

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/edwindijas/go-beyond-your-stack/apps/server/features/skills/internal/fakerepo"
)

func writeFile(t *testing.T, content string) string {
	t.Helper()
	p := filepath.Join(t.TempDir(), "skills.json")
	if err := os.WriteFile(p, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
	return p
}

func seedFile(t *testing.T, repo *fakerepo.Repo, content string) (Result, error) {
	t.Helper()
	entries, err := loadEntries(writeFile(t, content))
	if err != nil {
		return Result{}, err
	}
	order, err := orderParentsFirst(entries)
	if err != nil {
		return Result{}, err
	}
	return apply(context.Background(), repo, entries, order)
}

func TestLoadEntriesMissingFile(t *testing.T) {
	_, err := loadEntries(filepath.Join(t.TempDir(), "nope.json"))
	if err == nil || !strings.Contains(err.Error(), "not found") || !strings.Contains(err.Error(), "nope.json") {
		t.Fatalf("err = %v, want not-found error naming the path", err)
	}
}

func TestLoadEntriesInvalidJSON(t *testing.T) {
	if _, err := loadEntries(writeFile(t, "{not json")); err == nil {
		t.Fatal("want parse error")
	}
}

func TestSkillsFilePathPointsAtLangSkillsJSON(t *testing.T) {
	// Tests run in features/skills/seeds; the constant is relative to apps/server.
	p := filepath.Join("..", "..", "..", skillsFilePath)
	entries, err := loadEntries(p)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := orderParentsFirst(entries); err != nil {
		t.Fatalf("skills file is invalid: %v", err)
	}
}

func TestSeedChildBeforeParentWritesTypeAndCanTutor(t *testing.T) {
	repo := fakerepo.New()
	res, err := seedFile(t, repo, `[
		{"name": "PostgreSQL", "parent": "SQL", "type": "database", "can_tutor": true},
		{"name": "SQL", "parent": null, "type": "language", "can_tutor": false}
	]`)
	if err != nil {
		t.Fatal(err)
	}
	if res.Inserted != 2 || res.Skipped != 0 {
		t.Fatalf("res = %+v", res)
	}
	sql, _ := repo.GetByName(context.Background(), "SQL")
	pg, _ := repo.GetByName(context.Background(), "PostgreSQL")
	if pg.ParentID == nil || *pg.ParentID != sql.ID {
		t.Fatalf("PostgreSQL parent = %v, want %d", pg.ParentID, sql.ID)
	}
	if pg.Type != "database" || !pg.CanTutor || sql.CanTutor {
		t.Fatalf("attributes = %+v, %+v", pg, sql)
	}
}

func TestSeedTwiceInsertsNothingAndRefreshesCanTutor(t *testing.T) {
	repo := fakerepo.New()
	const first = `[{"name":"A","parent":null,"type":"tool","can_tutor":false},{"name":"B","parent":"A","type":"tool","can_tutor":false}]`
	const second = `[{"name":"A","parent":null,"type":"tool","can_tutor":true},{"name":"B","parent":"A","type":"tool","can_tutor":false}]`
	if _, err := seedFile(t, repo, first); err != nil {
		t.Fatal(err)
	}
	res, err := seedFile(t, repo, second)
	if err != nil {
		t.Fatal(err)
	}
	if res.Inserted != 0 || res.Skipped != 2 {
		t.Fatalf("second run = %+v, want 0 inserted, 2 skipped", res)
	}
	a, _ := repo.GetByName(context.Background(), "A")
	if !a.CanTutor {
		t.Fatal("can_tutor was not refreshed on an existing skill")
	}
}

func TestOrderRejectsBadData(t *testing.T) {
	tests := map[string]string{
		"dangling parent": `[{"name":"A","parent":"Z","type":"tool"}]`,
		"cycle":           `[{"name":"A","parent":"B","type":"tool"},{"name":"B","parent":"A","type":"tool"}]`,
		"self parent":     `[{"name":"A","parent":"A","type":"tool"}]`,
		"duplicate name":  `[{"name":"A","parent":null,"type":"tool"},{"name":"A","parent":null,"type":"tool"}]`,
		"blank name":      `[{"name":"  ","parent":null,"type":"tool"}]`,
		"blank type":      `[{"name":"A","parent":null,"type":""}]`,
	}
	for name, data := range tests {
		t.Run(name, func(t *testing.T) {
			if _, err := seedFile(t, fakerepo.New(), data); err == nil {
				t.Fatal("want error")
			}
		})
	}
}

func TestSeedWritesLanguageSlugAndRefreshesChangedSlug(t *testing.T) {
	repo := fakerepo.New()
	const first = `[{"name":"Golang","parent":null,"type":"language","can_tutor":true,"language_slug":"go"},{"name":"SQL","parent":null,"type":"language","can_tutor":true}]`
	const second = `[{"name":"Golang","parent":null,"type":"language","can_tutor":true,"language_slug":"golang"},{"name":"SQL","parent":null,"type":"language","can_tutor":true}]`
	if _, err := seedFile(t, repo, first); err != nil {
		t.Fatal(err)
	}
	g, _ := repo.GetByName(context.Background(), "Golang")
	sql, _ := repo.GetByName(context.Background(), "SQL")
	if g.LanguageSlug == nil || *g.LanguageSlug != "go" {
		t.Fatalf("slug after insert = %v, want go", g.LanguageSlug)
	}
	if sql.LanguageSlug != nil {
		t.Fatalf("SQL slug = %v, want nil", *sql.LanguageSlug)
	}
	if _, err := seedFile(t, repo, second); err != nil {
		t.Fatal(err)
	}
	g, _ = repo.GetByName(context.Background(), "Golang")
	if g.LanguageSlug == nil || *g.LanguageSlug != "golang" {
		t.Fatalf("slug after re-seed = %v, want golang", g.LanguageSlug)
	}
}

func TestSkillsFileLanguageSlugsAreUniqueAndWellFormed(t *testing.T) {
	entries, err := loadEntries(filepath.Join("..", "..", "..", skillsFilePath))
	if err != nil {
		t.Fatal(err)
	}
	seen := map[string]string{}
	for _, e := range entries {
		if e.LanguageSlug == nil {
			continue
		}
		if prev, dup := seen[*e.LanguageSlug]; dup {
			t.Fatalf("slug %q on both %q and %q", *e.LanguageSlug, prev, e.Name)
		}
		seen[*e.LanguageSlug] = e.Name
	}
	if len(seen) != 14 {
		t.Fatalf("got %d slugs, want 14", len(seen))
	}
}

func TestSeedingSkillsFileKeepsSlugsAndAddsReactAndSQL(t *testing.T) {
	path := filepath.Join("..", "..", "..", skillsFilePath)
	entries, err := loadEntries(path)
	if err != nil {
		t.Fatal(err)
	}
	order, err := orderParentsFirst(entries)
	if err != nil {
		t.Fatal(err)
	}
	repo := fakerepo.New()
	// Seed twice: a re-seed must keep every slug from the file.
	for i := 0; i < 2; i++ {
		if _, err := apply(context.Background(), repo, entries, order); err != nil {
			t.Fatal(err)
		}
	}
	for _, e := range entries {
		got, err := repo.GetByName(context.Background(), e.Name)
		if err != nil {
			t.Fatal(err)
		}
		switch {
		case e.LanguageSlug == nil && got.LanguageSlug != nil:
			t.Errorf("%s: slug = %q, want nil", e.Name, *got.LanguageSlug)
		case e.LanguageSlug != nil && (got.LanguageSlug == nil || *got.LanguageSlug != *e.LanguageSlug):
			t.Errorf("%s: slug = %v, want %q", e.Name, got.LanguageSlug, *e.LanguageSlug)
		}
	}
	for name, want := range map[string]string{"React.js": "react", "SQL": "sql"} {
		got, _ := repo.GetByName(context.Background(), name)
		if got.LanguageSlug == nil || *got.LanguageSlug != want {
			t.Errorf("%s: slug = %v, want %q", name, got.LanguageSlug, want)
		}
	}
}
