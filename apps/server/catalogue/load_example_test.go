package catalogue_test

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/edwindijas/go-beyond-your-stack/apps/server/catalogue"
)

func TestLoadExample_ValidFixture(t *testing.T) {
	entries, issues := catalogue.Load(filepath.Join("testdata", "example_valid"))
	if len(issues) != 0 {
		t.Fatalf("unexpected load issues: %v", issues)
	}
	if len(entries) != 1 || entries[0].Concept.ID != "prog.what-is-programming" {
		t.Fatalf("unexpected entries: %+v", entries)
	}
	if got := catalogue.ValidateEntries(entries); len(got) != 0 {
		t.Fatalf("valid fixture reported issues: %v", got)
	}
}

// Requirement 9.2: invalid JSON yields an issue naming the file.
func TestLoadExample_InvalidJSON(t *testing.T) {
	entries, issues := catalogue.Load(filepath.Join("testdata", "example_invalid_json"))
	if len(entries) != 0 {
		t.Fatalf("expected no entries, got %+v", entries)
	}
	if len(issues) != 1 {
		t.Fatalf("expected 1 issue, got %v", issues)
	}
	if issues[0].Path != "basic/broken/concept.json" || !strings.Contains(issues[0].Message, "invalid JSON") {
		t.Fatalf("unexpected issue: %+v", issues[0])
	}
}

// Requirement 10.5: an empty root yields one catalogue-wide issue.
func TestLoadExample_EmptyRoot(t *testing.T) {
	entries, issues := catalogue.Load(filepath.Join("testdata", "example_empty"))
	if len(entries) != 0 || len(issues) != 1 {
		t.Fatalf("expected 0 entries and 1 issue, got %+v / %v", entries, issues)
	}
	if issues[0].Path != "" || !strings.Contains(issues[0].Message, "contains no concept.json") {
		t.Fatalf("unexpected issue: %+v", issues[0])
	}
}

// Requirement 10.5: a missing root yields one catalogue-wide issue.
func TestLoadExample_MissingRoot(t *testing.T) {
	entries, issues := catalogue.Load(filepath.Join("testdata", "example_does_not_exist"))
	if len(entries) != 0 || len(issues) != 1 {
		t.Fatalf("expected 0 entries and 1 issue, got %+v / %v", entries, issues)
	}
	if issues[0].Path != "" || !strings.Contains(issues[0].Message, "cannot be read") {
		t.Fatalf("unexpected issue: %+v", issues[0])
	}
}
