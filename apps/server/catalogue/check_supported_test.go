package catalogue

import (
	"strings"
	"testing"

	"pgregory.net/rapid"
)

func supEntry(path, cat, level string, sup []string, order int) Entry {
	return Entry{Path: path, Catalogue: cat, Concept: Concept{Level: level, Supported: sup, LearningOrder: order}}
}

func hasMsg(issues []Issue, sub string) bool {
	for _, i := range issues {
		if strings.Contains(i.Message, sub) {
			return true
		}
	}
	return false
}

func TestCheckSupportedRules(t *testing.T) {
	known := map[string]bool{"react": true, "sql": true}
	tests := []struct {
		name   string
		e      []Entry
		strict bool
		want   string // empty means no issues
	}{
		{"universal ok", []Entry{supEntry("a", "programming", "basic", []string{"*"}, 10)}, true, ""},
		{"empty", []Entry{supEntry("a", "programming", "basic", nil, 10)}, true, "non-empty"},
		{"duplicate", []Entry{supEntry("a", "programming", "basic", []string{"sql", "sql"}, 10)}, true, "duplicate entry"},
		{"mixed", []Entry{supEntry("a", "programming", "basic", []string{"*", "sql"}, 10)}, true, "mixes"},
		{"unknown slug", []Entry{supEntry("a", "programming", "basic", []string{"cobol"}, 10)}, true, "not a skill slug"},
		{"skill universal", []Entry{supEntry("a", "react", "basic", []string{"*"}, 10)}, true, "must not be"},
		{"skill missing own", []Entry{supEntry("a", "react", "basic", []string{"sql"}, 10)}, true, "must include"},
		{"skill own ok", []Entry{supEntry("a", "react", "basic", []string{"react"}, 10)}, true, ""},
		{"zero strict", []Entry{supEntry("a", "programming", "basic", []string{"*"}, 0)}, true, "at least 1"},
		{"zero lenient", []Entry{supEntry("a", "programming", "basic", []string{"*"}, 0)}, false, ""},
		{"negative lenient", []Entry{supEntry("a", "programming", "basic", []string{"*"}, -1)}, false, "at least 1"},
		{"dup in level", []Entry{
			supEntry("a", "programming", "basic", []string{"*"}, 10),
			supEntry("b", "programming", "basic", []string{"*"}, 10)}, true, "not unique"},
		{"same order other level", []Entry{
			supEntry("a", "programming", "basic", []string{"*"}, 10),
			supEntry("b", "programming", "advanced", []string{"*"}, 10)}, true, ""},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := checkSupported(tc.e, known, tc.strict)
			if tc.want == "" {
				if len(got) != 0 {
					t.Fatalf("unexpected issues: %v", got)
				}
				return
			}
			if !hasMsg(got, tc.want) {
				t.Fatalf("want message containing %q, got %v", tc.want, got)
			}
		})
	}
}

// Valid entries (universal, distinct positive orders per level) never produce issues.
func TestPropCheckSupportedValidHasNoIssues(t *testing.T) {
	rapid.Check(t, func(t *rapid.T) {
		levels := []string{"basic", "intermediate", "advanced"}
		n := rapid.IntRange(0, 30).Draw(t, "n")
		var entries []Entry
		for i := 0; i < n; i++ {
			lvl := rapid.SampledFrom(levels).Draw(t, "level")
			entries = append(entries, supEntry("p"+string(rune('a'+i)), "programming", lvl, []string{"*"}, i+1))
		}
		if got := checkSupported(entries, nil, true); len(got) != 0 {
			t.Fatalf("unexpected issues: %v", got)
		}
	})
}
