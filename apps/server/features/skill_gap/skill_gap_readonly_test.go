package skillgap_test

import (
	"os"
	"path/filepath"
	"regexp"
	"testing"
)

var (
	roLineComment  = regexp.MustCompile(`--[^\n]*`)
	roBlockComment = regexp.MustCompile(`(?s)/\*.*?\*/`)
	// Whole-word keywords, so identifiers such as updated_at do not match.
	roForbidden = regexp.MustCompile(`(?i)\b(insert|update|delete|user_path\w*)\b`)
)

// roViolations returns the forbidden tokens found in sql after comments are stripped.
func roViolations(sql string) []string {
	sql = roBlockComment.ReplaceAllString(sql, " ")
	sql = roLineComment.ReplaceAllString(sql, " ")
	return roForbidden.FindAllString(sql, -1)
}

func TestReadOnlyMatcherFlagsBadSamples(t *testing.T) {
	bad := []string{
		"INSERT INTO skills (name) VALUES ('x')",
		"update skills SET name = 'x'",
		"WITH d AS (DELETE FROM skills RETURNING id) SELECT * FROM d",
		"SELECT * FROM user_path",
		"SELECT * FROM public.user_path_tasks",
		"INSERT INTO t VALUES (1) ON CONFLICT DO UPDATE SET a = 1",
	}
	for _, s := range bad {
		if len(roViolations(s)) == 0 {
			t.Errorf("matcher missed %q", s)
		}
	}

	good := []string{
		"SELECT updated_at, created_at FROM skills",
		"SELECT 1 -- insert update delete user_path",
		"/* DELETE user_path_tasks */ SELECT 1",
		"SELECT id FROM user_skills",
	}
	for _, s := range good {
		if v := roViolations(s); len(v) != 0 {
			t.Errorf("false positive %v in %q", v, s)
		}
	}
}

func TestQueriesAreReadOnly(t *testing.T) {
	files, err := filepath.Glob(filepath.Join("queries", "*.sql"))
	if err != nil {
		t.Fatalf("glob queries: %v", err)
	}
	if len(files) == 0 {
		t.Fatal("no SQL files found in queries/")
	}
	for _, f := range files {
		b, err := os.ReadFile(f)
		if err != nil {
			t.Fatalf("read %s: %v", f, err)
		}
		if v := roViolations(string(b)); len(v) != 0 {
			t.Errorf("%s contains forbidden tokens: %v", f, v)
		}
	}
}
