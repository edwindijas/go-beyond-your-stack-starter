package catalogue

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// deliveredLangDir is the delivered language data, relative to this package directory.
const deliveredLangDir = "../data/lang"

const deliveredConceptCount = 391

// Validates: Requirements 1.1, 12.1, 12.7
func TestDeliveredComparisonAndSnippets(t *testing.T) {
	res := Validate(deliveredRoot, deliveredLangDir, false)
	for _, is := range res.Issues {
		if is.IsError() {
			t.Errorf("%s: %s", is.Path, is.Message)
		}
		if strings.Contains(is.Message, "has no mapping and no snippet") {
			t.Errorf("unused language reported: %s", is.Message)
		}
	}
	if res.ExitCode != 0 {
		t.Errorf("ExitCode = %d, want 0", res.ExitCode)
	}
	if res.Summary.Total != deliveredConceptCount {
		t.Errorf("concept count = %d, want %d", res.Summary.Total, deliveredConceptCount)
	}

	entries, _ := Load(deliveredRoot)
	if len(entries) != deliveredConceptCount {
		t.Fatalf("loaded %d concepts, want %d", len(entries), deliveredConceptCount)
	}
	for _, e := range entries {
		dir := filepath.Join(deliveredRoot, filepath.Dir(filepath.FromSlash(e.Path)))
		for _, name := range []string{ComparisonFileName, SnippetsFileName} {
			if _, err := os.Stat(filepath.Join(dir, name)); err != nil {
				t.Errorf("%s: missing %s", e.Concept.ID, name)
			}
		}
	}
}

// Validates: Requirements 13.2
func TestDeliveredConceptFilesUnchangedFromHEAD(t *testing.T) {
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git not available")
	}
	topOut, err := exec.Command("git", "rev-parse", "--show-toplevel").Output()
	if err != nil {
		t.Skip("not inside a git work tree")
	}
	top := strings.TrimSpace(string(topOut))
	absRoot, err := filepath.Abs(deliveredRoot)
	if err != nil {
		t.Fatal(err)
	}

	entries, _ := Load(deliveredRoot)
	checked := 0
	for _, e := range entries {
		abs := filepath.Join(absRoot, filepath.FromSlash(e.Path))
		rel, err := filepath.Rel(top, abs)
		if err != nil {
			t.Fatal(err)
		}
		rel = filepath.ToSlash(rel)
		committed, err := exec.Command("git", "-C", top, "show", "HEAD:"+rel).Output()
		if err != nil {
			continue // not tracked at HEAD
		}
		current, err := os.ReadFile(abs)
		if err != nil {
			t.Errorf("%s: %v", rel, err)
			continue
		}
		checked++
		if !bytes.Equal(committed, current) {
			t.Errorf("%s differs from HEAD", rel)
		}
	}
	if checked == 0 {
		t.Skip("no concept.json tracked at HEAD")
	}
}
