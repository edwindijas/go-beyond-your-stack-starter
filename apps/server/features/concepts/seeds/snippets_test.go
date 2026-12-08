package seeds

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/edwindijas/go-beyond-your-stack/apps/server/catalogue"
)

func TestBuildPlanSnippetRowsMatchEntries(t *testing.T) {
	src := planSource(planEntry("prog.x", nil))
	src.snippets = map[string]catalogue.Snippets{"prog.x": {
		"python": {Language: "python", Code: "p", Description: "dp"},
		"go":     {Language: "go", Code: "g", Description: "dg"},
	}}
	p, err := buildPlan(src)
	if err != nil {
		t.Fatalf("buildPlan: %v", err)
	}
	want := []snippetRow{
		{"prog.x", "go", "g", "dg"},
		{"prog.x", "python", "p", "dp"},
	}
	if len(p.snippets) != len(want) {
		t.Fatalf("snippets = %+v, want %+v", p.snippets, want)
	}
	for i := range want {
		if p.snippets[i] != want[i] {
			t.Errorf("snippet %d = %+v, want %+v", i, p.snippets[i], want[i])
		}
	}
}

func TestBuildPlanBlankSnippetNamesConcept(t *testing.T) {
	for name, s := range map[string]catalogue.Snippet{
		"code":        {Language: "go", Code: " \n", Description: "d"},
		"description": {Language: "go", Code: "c", Description: ""},
	} {
		t.Run(name, func(t *testing.T) {
			src := planSource(planEntry("prog.x", nil))
			src.snippets = map[string]catalogue.Snippets{"prog.x": {"go": s}}
			_, err := buildPlan(src)
			if !errors.Is(err, ErrBlankSnippet) || !strings.Contains(err.Error(), "prog.x") {
				t.Fatalf("err = %v, want ErrBlankSnippet naming prog.x", err)
			}
		})
	}
}

func TestSnippetsSeededMatchFile(t *testing.T) {
	pool := newTestPool(t)
	res := seedFixture(t, pool, "snippeted")
	if got := res.Tables[tableSnippets].Inserted; got != 2 {
		t.Fatalf("snippets inserted = %d, want 2", got)
	}
	got := queryStrings(t, pool, `SELECT language || '|' || description FROM concept_snippets ORDER BY language`)
	want := []string{"go|A function names a reusable block.", "python|A def statement names a reusable block."}
	if strings.Join(got, "\n") != strings.Join(want, "\n") {
		t.Fatalf("rows = %q, want %q", got, want)
	}
	res = seedFixture(t, pool, "snippeted")
	if tr := res.Tables[tableSnippets]; tr != (TableResult{}) {
		t.Errorf("second run changed snippets: %+v", tr)
	}
}

func TestRemovedSnippetLanguageIsDeleted(t *testing.T) {
	pool := newTestPool(t)
	root := copyFixture(t, "snippeted")
	seedRoot(t, pool, root)

	file := filepath.Join(root, "programming", "basic", "routines", "snippets.json")
	only := `{"go": {"language": "go", "code": "func f() {}", "description": "Changed."}}`
	if err := os.WriteFile(file, []byte(only), 0o644); err != nil {
		t.Fatal(err)
	}
	res := seedRoot(t, pool, root)
	if tr := res.Tables[tableSnippets]; tr.Deleted != 1 || tr.Updated != 1 || tr.Inserted != 0 {
		t.Fatalf("snippets result = %+v, want one update and one delete", tr)
	}
	got := queryStrings(t, pool, `SELECT language || '|' || code FROM concept_snippets`)
	if len(got) != 1 || got[0] != "go|func f() {}" {
		t.Fatalf("rows = %q", got)
	}
}
