package catalogue

import (
	"bufio"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// deliveredRoot is the delivered catalogue, relative to this package directory.
const deliveredRoot = "../data/programming"

// languageNames are programming language names that must not appear as an ID segment.
var languageNames = map[string]bool{
	"go": true, "golang": true, "java": true, "javascript": true, "typescript": true,
	"python": true, "rust": true, "ruby": true, "php": true, "swift": true,
	"kotlin": true, "scala": true, "perl": true, "haskell": true, "erlang": true,
	"elixir": true, "lua": true, "dart": true, "csharp": true, "cpp": true,
	"c": true, "clojure": true, "fsharp": true, "cobol": true, "fortran": true,
}

var languageSubstrings = []string{"javascript", "typescript", "python", "golang", "kotlin", "csharp", "haskell"}

func readRequiredIDs(t *testing.T) []string {
	t.Helper()
	f, err := os.Open(filepath.Join("testdata", "required_ids.txt"))
	if err != nil {
		t.Fatalf("open required_ids.txt: %v", err)
	}
	defer f.Close()
	var ids []string
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		ids = append(ids, line)
	}
	if err := sc.Err(); err != nil {
		t.Fatalf("read required_ids.txt: %v", err)
	}
	return ids
}

func loadDelivered(t *testing.T) ([]Entry, []Issue) {
	t.Helper()
	entries, loadIssues := Load(deliveredRoot)
	return entries, append(loadIssues, ValidateEntries(entries)...)
}

func TestRequiredIDsFileWellFormed(t *testing.T) {
	idFormat := regexp.MustCompile(`^prog(\.[a-z0-9]+(-[a-z0-9]+)*)+$`)
	seen := map[string]bool{}
	lastSeg := map[string]string{}
	for _, id := range readRequiredIDs(t) {
		last := id[strings.LastIndex(id, ".")+1:]
		if prev, ok := lastSeg[last]; ok && prev != id {
			t.Errorf("required IDs %q and %q share last segment %q (directory collision if same level)", prev, id, last)
		}
		lastSeg[last] = id
		if !idFormat.MatchString(id) {
			t.Errorf("required ID %q is not a valid Concept_ID", id)
		}
		if seen[id] {
			t.Errorf("required ID %q is listed twice", id)
		}
		seen[id] = true
	}
	if len(seen) == 0 {
		t.Fatal("required_ids.txt is empty")
	}
}

// Validates: Requirements 11.1
func TestDeliveredCatalogueHasNoIssues(t *testing.T) {
	_, issues := loadDelivered(t)
	for _, is := range issues {
		if !is.IsError() {
			continue // transitional warnings for the new fields, until the backfill
		}
		t.Errorf("%s: %s", is.Path, is.Message)
	}
}

// Validates: Requirements 5.1-5.4, 6.1-6.4, 7.1-7.4
func TestDeliveredCatalogueHasRequiredIDs(t *testing.T) {
	entries, _ := loadDelivered(t)
	have := map[string]bool{}
	for _, e := range entries {
		have[e.Concept.ID] = true
	}
	for _, id := range readRequiredIDs(t) {
		if !have[id] {
			t.Errorf("required concept %q is missing", id)
		}
	}
}

// Validates: Requirements 1.3
func TestDeliveredCatalogueHasLevelDirectories(t *testing.T) {
	for _, level := range []string{"basic", "intermediate", "advanced"} {
		info, err := os.Stat(filepath.Join(deliveredRoot, level))
		if err != nil || !info.IsDir() {
			t.Errorf("level directory %q is missing under %s", level, deliveredRoot)
		}
	}
}

// Validates: Requirements 4.8
func TestConcurrencyAndParallelismAreRelated(t *testing.T) {
	entries, _ := loadDelivered(t)
	byID := map[string]Concept{}
	for _, e := range entries {
		byID[e.Concept.ID] = e.Concept
	}
	const a = "prog.concurrency.concurrency-fundamentals"
	const b = "prog.concurrency.parallelism-fundamentals"
	ca, okA := byID[a]
	cb, okB := byID[b]
	if !okA || !okB {
		t.Fatalf("missing concept(s): %s present=%v, %s present=%v", a, okA, b, okB)
	}
	contains := func(list []string, id string) bool {
		for _, v := range list {
			if v == id {
				return true
			}
		}
		return false
	}
	if !contains(ca.RelatedConcepts, b) {
		t.Errorf("%s does not list %s in related_concepts", a, b)
	}
	if !contains(cb.RelatedConcepts, a) {
		t.Errorf("%s does not list %s in related_concepts", b, a)
	}
}

// Validates: Requirements 2.4
func TestNoIDContainsLanguageName(t *testing.T) {
	entries, _ := loadDelivered(t)
	for _, e := range entries {
		for _, seg := range strings.FieldsFunc(e.Concept.ID, func(r rune) bool { return r == '.' || r == '-' }) {
			if languageNames[seg] {
				t.Errorf("%s: ID %q contains language name %q", e.Path, e.Concept.ID, seg)
			}
		}
		for _, sub := range languageSubstrings {
			if strings.Contains(e.Concept.ID, sub) {
				t.Errorf("%s: ID %q contains language name %q", e.Path, e.Concept.ID, sub)
			}
		}
	}
	// The required list itself must also be language-free.
	for _, id := range readRequiredIDs(t) {
		for _, seg := range strings.FieldsFunc(id, func(r rune) bool { return r == '.' || r == '-' }) {
			if languageNames[seg] {
				t.Errorf("required ID %q contains language name %q", id, seg)
			}
		}
	}
}
