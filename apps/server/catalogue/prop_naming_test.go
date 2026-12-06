package catalogue

import (
	"path"
	"strings"
	"testing"

	"pgregory.net/rapid"
)

// Property 2: Path, slug and ID naming rules.
// **Validates: Requirements 1.2, 1.5, 2.2, 2.5, 9.7, 9.8**

// propNamingRefValidID is an independent reference for the ID format.
func propNamingRefValidID(id string) bool {
	segs := strings.Split(id, ".")
	if len(segs) < 2 || segs[0] != "prog" {
		return false
	}
	for _, s := range segs[1:] {
		if s == "" {
			return false
		}
		parts := strings.Split(s, "-")
		for _, p := range parts {
			if p == "" {
				return false
			}
			for _, r := range p {
				if !(r >= 'a' && r <= 'z') && !(r >= '0' && r <= '9') {
					return false
				}
			}
		}
	}
	return true
}

// propNamingHasIssueFor reports whether any issue names the given file.
func propNamingHasIssueFor(issues []Issue, file string) bool {
	for _, is := range issues {
		if is.Path == file {
			return true
		}
	}
	return false
}

func TestPropNamingValidIDIff(t *testing.T) {
	rapid.Check(t, func(t *rapid.T) {
		id := rapid.OneOf(
			rapid.StringOfN(rapid.SampledFrom([]rune("prog.a-bZ0_ ")), 0, 14, -1),
			rapid.Custom(func(t *rapid.T) string {
				segs := rapid.SliceOfN(rapid.StringMatching(`[a-z0-9]+(-[a-z0-9]+){0,2}`), 1, 4).Draw(t, "segs")
				return "prog." + strings.Join(segs, ".")
			}),
			rapid.Custom(func(t *rapid.T) string {
				segs := rapid.SliceOfN(rapid.StringMatching(`[a-zA-Z0-9\-_]{0,4}`), 1, 4).Draw(t, "segs")
				return "prog." + strings.Join(segs, ".")
			}),
		).Draw(t, "id")

		if got, want := ValidID(id), propNamingRefValidID(id); got != want {
			t.Fatalf("ValidID(%q) = %v, want %v", id, got, want)
		}
	})
}

func TestPropNamingMutationsReported(t *testing.T) {
	rapid.Check(t, func(t *rapid.T) {
		entries := genCloneEntries(genValidCatalogue(8).Draw(t, "catalogue"))
		i := rapid.IntRange(0, len(entries)-1).Draw(t, "target")
		c := &entries[i].Concept
		kind := rapid.IntRange(0, 4).Draw(t, "mutation")

		switch kind {
		case 0: // directory name differs from slug
			entries[i].Path = path.Join(c.Level, c.Slug+"x", ConceptFileName)
		case 1: // level directory differs from level
			other := rapid.SampledFrom(genLevels).
				Filter(func(l string) bool { return l != c.Level }).Draw(t, "otherLevel")
			entries[i].Path = path.Join(other, c.Slug, ConceptFileName)
		case 2: // slug differs from last ID segment and directory
			c.Slug += "x"
		case 3: // ID with invalid format
			c.ID = rapid.SampledFrom([]string{
				"", "prog", "prog.", "Prog.a", "prog.A", "prog..a", "prog.a-", "prog.-a",
				"prog.a--b", "prog.a_b", "x.a", c.Slug,
			}).Draw(t, "badID")
		case 4: // ID whose last segment differs from slug
			c.ID += "x"
		}

		issues := ValidateEntries(entries)
		if !propNamingHasIssueFor(issues, entries[i].Path) {
			t.Fatalf("mutation %d on %s: no issue names the file; issues: %v", kind, entries[i].Path, issues)
		}
	})
}
