package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// Requirements: 1.6, 7.4, 8.1, 8.4

const driftedDoc = `{"a":{"b":[{"source":"x","target":"y","scores":{"purpose":1,"syntax":1,"semantics":1,"behaviour":1,"memory":1,"type_system":1,"runtime":1},"overall_similarity":0.3,"relationship":"equivalent","learning_action":"ignore"}]}}`

func write(t *testing.T, path, content string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestRunRewritesAndCounts(t *testing.T) {
	root := t.TempDir()
	drifted := filepath.Join(root, "basic", "one", "comparison.json")
	write(t, drifted, driftedDoc)
	write(t, filepath.Join(root, "basic", "two", "comparison.json"), driftedDoc)
	other := filepath.Join(root, "basic", "one", "concept.json")
	write(t, other, "not touched")

	changed, total, err := run(root)
	if err != nil {
		t.Fatal(err)
	}
	if changed != 2 || total != 2 {
		t.Fatalf("changed,total = %d,%d; want 2,2", changed, total)
	}
	got, _ := os.ReadFile(drifted)
	if !strings.Contains(string(got), `"overall_similarity": 1`) || !bytes.HasSuffix(got, []byte("\n")) {
		t.Errorf("file not normalised:\n%s", got)
	}
	if c, _ := os.ReadFile(other); string(c) != "not touched" {
		t.Error("non-comparison file was modified")
	}

	// Second run: everything already normalised.
	changed, total, err = run(root)
	if err != nil || changed != 0 || total != 2 {
		t.Fatalf("second run = %d,%d,%v; want 0,2,nil", changed, total, err)
	}
}

func TestRunLeavesFileUntouchedOnParseError(t *testing.T) {
	root := t.TempDir()
	bad := filepath.Join(root, "bad", "comparison.json")
	write(t, bad, `{"a": `)

	_, _, err := run(root)
	if err == nil {
		t.Fatal("expected error for invalid JSON")
	}
	if !strings.Contains(err.Error(), bad) {
		t.Errorf("error should name the file: %v", err)
	}
	if got, _ := os.ReadFile(bad); string(got) != `{"a": ` {
		t.Errorf("file modified: %q", got)
	}
}

func TestRunMissingRoot(t *testing.T) {
	if _, _, err := run(filepath.Join(t.TempDir(), "nope")); err == nil {
		t.Fatal("expected error for missing root")
	}
}
