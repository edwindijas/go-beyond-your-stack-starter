package catalogue

import (
	"encoding/json"
	"fmt"
	"os"
	"path"
	"path/filepath"
	"reflect"
	"sort"
	"strings"
	"testing"

	"pgregory.net/rapid"
)

// This file holds the shared generator and helpers for the property tests.
// Every identifier starts with "gen" to avoid clashes with other test files in
// the package.

// genLevels lists the levels from lowest to highest.
var genLevels = []string{"basic", "intermediate", "advanced"}

// genLevelRank returns the position of a level in genLevels.
func genLevelRank(level string) int {
	for i, l := range genLevels {
		if l == level {
			return i
		}
	}
	return -1
}

var genWords = []string{
	"array", "loop", "state", "type", "scope", "queue", "graph", "cache",
	"index", "stream", "thread", "module", "parser", "buffer", "token", "pointer",
}

// genConceptPath returns the catalogue-relative path for a concept.
func genConceptPath(c Concept) string {
	return path.Join(c.Level, c.Slug, ConceptFileName)
}

// genEntry builds an Entry whose path matches the concept's level and slug.
func genEntry(c Concept) Entry {
	return Entry{Path: genConceptPath(c), Concept: c}
}

// genCloneConcept returns a deep copy of c so mutations never alias the original.
func genCloneConcept(c Concept) Concept {
	cp := c
	if c.ParentID != nil {
		p := *c.ParentID
		cp.ParentID = &p
	}
	cp.Prerequisites = append([]string{}, c.Prerequisites...)
	cp.LearningObjectives = append([]string{}, c.LearningObjectives...)
	cp.SubConcepts = append([]string{}, c.SubConcepts...)
	cp.RelatedConcepts = append([]string{}, c.RelatedConcepts...)
	cp.Tags = append([]string{}, c.Tags...)
	return cp
}

// genCloneEntries returns a deep copy of entries.
func genCloneEntries(entries []Entry) []Entry {
	out := make([]Entry, len(entries))
	for i, e := range entries {
		out[i] = Entry{Path: e.Path, Concept: genCloneConcept(e.Concept)}
	}
	return out
}

// genIndexByID maps each concept ID to its index in entries.
func genIndexByID(entries []Entry) map[string]int {
	m := make(map[string]int, len(entries))
	for i, e := range entries {
		m[e.Concept.ID] = i
	}
	return m
}

// genSetLevel changes the level of entries[i] and moves its path to match.
func genSetLevel(entries []Entry, i int, level string) {
	entries[i].Concept.Level = level
	entries[i].Path = genConceptPath(entries[i].Concept)
}

// genMarshalConcept encodes c as concept.json content with all twelve keys.
func genMarshalConcept(c Concept) ([]byte, error) {
	return json.MarshalIndent(c, "", "  ")
}

// genWriteFile writes data to root/relPath, creating directories as needed.
func genWriteFile(root, relPath string, data []byte) error {
	full := filepath.Join(root, filepath.FromSlash(relPath))
	if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
		return err
	}
	return os.WriteFile(full, data, 0o644)
}

// genWriteCatalogue writes every entry to root at its Path.
func genWriteCatalogue(root string, entries []Entry) error {
	for _, e := range entries {
		data, err := genMarshalConcept(e.Concept)
		if err != nil {
			return err
		}
		if err := genWriteFile(root, e.Path, data); err != nil {
			return err
		}
	}
	return nil
}

// genWriteTempCatalogue writes entries to a new temporary directory and
// returns its path and a cleanup function. It suits rapid properties, where
// each iteration needs its own directory.
func genWriteTempCatalogue(entries []Entry) (string, func(), error) {
	root, err := os.MkdirTemp("", "catalogue-gen-")
	if err != nil {
		return "", func() {}, err
	}
	cleanup := func() { _ = os.RemoveAll(root) }
	if err := genWriteCatalogue(root, entries); err != nil {
		cleanup()
		return "", func() {}, err
	}
	return root, cleanup, nil
}

// genSentence draws a single-sentence text of between minWords and maxWords words.
func genSentence(t *rapid.T, label string, minWords, maxWords int) string {
	n := rapid.IntRange(minWords, maxWords).Draw(t, label+"_words")
	words := make([]string, n)
	for i := range words {
		words[i] = rapid.SampledFrom(genWords).Draw(t, fmt.Sprintf("%s_word%d", label, i))
	}
	return strings.Join(words, " ")
}

// genValidCatalogue draws a valid in-memory catalogue of 1 to maxN concepts:
//   - parents form a random forest, and IDs extend the parent's ID;
//   - slugs are unique across the catalogue, so directories never collide;
//   - sub_concepts are computed from the parents;
//   - prerequisites follow a random topological order and never point to a
//     higher level;
//   - related links are symmetric, without self links or duplicates.
func genValidCatalogue(maxN int) *rapid.Generator[[]Entry] {
	return rapid.Custom(func(t *rapid.T) []Entry {
		n := rapid.IntRange(1, maxN).Draw(t, "n")

		cs := make([]Concept, n)
		for i := range cs {
			base := rapid.StringMatching(`[a-z][a-z0-9]{0,5}`).Draw(t, fmt.Sprintf("slug%d", i))
			slug := fmt.Sprintf("%s-%d", base, i) // the index keeps slugs unique
			cs[i].Slug = slug
			cs[i].Level = rapid.SampledFrom(genLevels).Draw(t, fmt.Sprintf("level%d", i))
			cs[i].Category = rapid.SampledFrom(genWords).Draw(t, fmt.Sprintf("category%d", i))
		}

		// Random forest: concept i is a root or a child of an earlier concept.
		parent := make([]int, n)
		for i := range cs {
			parent[i] = -1
			if i > 0 && rapid.Bool().Draw(t, fmt.Sprintf("hasParent%d", i)) {
				parent[i] = rapid.IntRange(0, i-1).Draw(t, fmt.Sprintf("parent%d", i))
			}
			if parent[i] < 0 {
				cs[i].ID = "prog." + cs[i].Slug
			} else {
				cs[i].ID = cs[parent[i]].ID + "." + cs[i].Slug
				pid := cs[parent[i]].ID
				cs[i].ParentID = &pid
			}
		}

		// sub_concepts computed from parents.
		for i := range cs {
			cs[i].SubConcepts = []string{}
			cs[i].Prerequisites = []string{}
			cs[i].RelatedConcepts = []string{}
		}
		for i := range cs {
			if parent[i] >= 0 {
				p := &cs[parent[i]]
				p.SubConcepts = append(p.SubConcepts, cs[i].ID)
			}
		}

		// Random topological order (Fisher-Yates); rank[i] is the position of i.
		order := make([]int, n)
		for i := range order {
			order[i] = i
		}
		for i := n - 1; i > 0; i-- {
			j := rapid.IntRange(0, i).Draw(t, fmt.Sprintf("shuffle%d", i))
			order[i], order[j] = order[j], order[i]
		}
		rank := make([]int, n)
		for pos, idx := range order {
			rank[idx] = pos
		}

		// Prerequisites: only concepts earlier in the order and at the same or lower level.
		for i := range cs {
			var cands []int
			for j := range cs {
				if rank[j] < rank[i] && genLevelRank(cs[j].Level) <= genLevelRank(cs[i].Level) {
					cands = append(cands, j)
				}
			}
			for _, j := range cands {
				if rapid.IntRange(0, 3).Draw(t, fmt.Sprintf("prereq%d_%d", i, j)) == 0 {
					cs[i].Prerequisites = append(cs[i].Prerequisites, cs[j].ID)
				}
			}
		}

		// Related links: symmetric, no self links, no duplicates.
		for i := range cs {
			for j := i + 1; j < n; j++ {
				if rapid.IntRange(0, 4).Draw(t, fmt.Sprintf("related%d_%d", i, j)) == 0 {
					cs[i].RelatedConcepts = append(cs[i].RelatedConcepts, cs[j].ID)
					cs[j].RelatedConcepts = append(cs[j].RelatedConcepts, cs[i].ID)
				}
			}
		}

		// Text fields and tags.
		verbs := make([]string, 0, len(objectiveVerbs))
		for v := range objectiveVerbs {
			verbs = append(verbs, v)
		}
		sort.Strings(verbs)
		for i := range cs {
			cs[i].Name = strings.Title(cs[i].Slug) //nolint:staticcheck // ASCII-only test data
			cs[i].Description = genSentence(t, fmt.Sprintf("desc%d", i), 3, 12) + "."
			nObj := rapid.IntRange(1, 3).Draw(t, fmt.Sprintf("nObjectives%d", i))
			for k := 0; k < nObj; k++ {
				verb := rapid.SampledFrom(verbs).Draw(t, fmt.Sprintf("verb%d_%d", i, k))
				rest := genSentence(t, fmt.Sprintf("obj%d_%d", i, k), 2, 8)
				cs[i].LearningObjectives = append(cs[i].LearningObjectives, verb+" "+rest+".")
			}
			cs[i].Tags = rapid.SliceOfNDistinct(rapid.SampledFrom(genWords), 1, 4, func(s string) string { return s }).
				Draw(t, fmt.Sprintf("tags%d", i))
			cs[i].Supported = []string{"*"}
			cs[i].LearningOrder = (i + 1) * 10
		}

		entries := make([]Entry, n)
		for i := range cs {
			entries[i] = genEntry(cs[i])
		}
		return entries
	})
}

// TestGenCatalogueIsValidAndRoundTrips checks the generator itself: each
// generated catalogue satisfies the model invariants, validates cleanly after
// being written to disk, and loads back to the same entries.
func TestGenCatalogueIsValidAndRoundTrips(t *testing.T) {
	rapid.Check(t, func(t *rapid.T) {
		entries := genValidCatalogue(12).Draw(t, "catalogue")
		idx := genIndexByID(entries)
		if len(idx) != len(entries) {
			t.Fatalf("generator produced duplicate IDs")
		}

		for _, e := range entries {
			c := e.Concept
			for _, p := range c.Prerequisites {
				pi, ok := idx[p]
				if !ok || genLevelRank(entries[pi].Concept.Level) > genLevelRank(c.Level) {
					t.Fatalf("%s: bad prerequisite %s", c.ID, p)
				}
			}
			for _, r := range c.RelatedConcepts {
				ri, ok := idx[r]
				if !ok || !genContains(entries[ri].Concept.RelatedConcepts, c.ID) {
					t.Fatalf("%s: related link to %s is not symmetric", c.ID, r)
				}
			}
		}

		root, cleanup, err := genWriteTempCatalogue(entries)
		if err != nil {
			t.Fatalf("write catalogue: %v", err)
		}
		defer cleanup()

		loaded, loadIssues := Load(root)
		if len(loadIssues) != 0 {
			t.Fatalf("load issues: %v", loadIssues)
		}
		if issues := ValidateEntries(loaded); len(issues) != 0 {
			t.Fatalf("generated catalogue is invalid: %v", issues)
		}

		want := genCloneEntries(entries)
		sort.Slice(want, func(i, j int) bool { return want[i].Path < want[j].Path })
		if !reflect.DeepEqual(want, loaded) {
			t.Fatalf("loaded entries differ from generated entries")
		}
	})
}

func genContains(list []string, s string) bool {
	for _, v := range list {
		if v == s {
			return true
		}
	}
	return false
}
