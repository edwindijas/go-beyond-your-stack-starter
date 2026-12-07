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
