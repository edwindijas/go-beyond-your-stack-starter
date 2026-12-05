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

func TestSkillsFilePathPointsAtRepoSkillsJSON(t *testing.T) {
	// Tests run in features/skills/seeds; the constant is relative to apps/server.
	p := filepath.Join("..", "..", "..", skillsFilePath)
	entries, err := loadEntries(p)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := orderParentsFirst(entries); err != nil {
		t.Fatalf("repo skills.json is invalid: %v", err)
	}
}

func TestSeedChildBeforeParentUsesGeneratedIDs(t *testing.T) {
	repo := fakerepo.New()
	res, err := seedFile(t, repo, `[
		{"id": 225, "name": "Jira", "parent_id": 60},
		{"id": 60, "name": "Project Management", "parent_id": null}
	]`)
	if err != nil {
		t.Fatal(err)
	}
	if res.Inserted != 2 || res.Skipped != 0 {
		t.Fatalf("res = %+v", res)
	}
	pm, _ := repo.GetByName(context.Background(), "Project Management")
	jira, _ := repo.GetByName(context.Background(), "Jira")
	if pm.ID == 60 || jira.ID == 225 {
		t.Fatalf("file ids leaked into database ids: %+v %+v", pm, jira)
	}
	if jira.ParentID == nil || *jira.ParentID != pm.ID {
		t.Fatalf("jira parent = %v, want %d", jira.ParentID, pm.ID)
	}
}

func TestSeedTwiceInsertsNothingSecondTime(t *testing.T) {
	repo := fakerepo.New()
	const data = `[{"id":1,"name":"A","parent_id":null},{"id":2,"name":"B","parent_id":1}]`
	if _, err := seedFile(t, repo, data); err != nil {
		t.Fatal(err)
	}
	res, err := seedFile(t, repo, data)
	if err != nil {
		t.Fatal(err)
	}
	if res.Inserted != 0 || res.Skipped != 2 {
		t.Fatalf("second run = %+v, want 0 inserted, 2 skipped", res)
	}
}

func TestOrderRejectsBadData(t *testing.T) {
	tests := map[string]string{
		"dangling parent": `[{"id":1,"name":"A","parent_id":9}]`,
		"cycle":           `[{"id":1,"name":"A","parent_id":2},{"id":2,"name":"B","parent_id":1}]`,
		"self parent":     `[{"id":1,"name":"A","parent_id":1}]`,
		"duplicate id":    `[{"id":1,"name":"A","parent_id":null},{"id":1,"name":"B","parent_id":null}]`,
		"blank name":      `[{"id":1,"name":"  ","parent_id":null}]`,
	}
	for name, data := range tests {
		t.Run(name, func(t *testing.T) {
			if _, err := seedFile(t, fakerepo.New(), data); err == nil {
				t.Fatal("want error")
			}
		})
	}
}
