package catalogue

import (
	"encoding/json"
	"os"
	"path"
	"path/filepath"
	"strings"
	"testing"

	"pgregory.net/rapid"
)

// Property 8 (skill-specific-catalogue design): random valid catalogues
// produce no errors, and each injected single fault produces at least one
// error that names the faulty file.
//
// **Validates: Requirements 9.1, 9.2**

const genSkillsJSON = `[
  {"name": "JavaScript", "parent": null, "type": "language", "can_tutor": true, "language_slug": "javascript"},
  {"name": "React.js", "parent": "JavaScript", "type": "framework", "can_tutor": true, "language_slug": "react"},
  {"name": "SQL", "parent": null, "type": "language", "can_tutor": true, "language_slug": "sql"}
]
`

// genWorldData holds one generated data directory: the Programming_Catalogue
// and two Skill_Catalogues. Entry paths are relative to their own root.
type genWorldData struct {
	prog, react, sql []Entry
}

// genSkillCatalogue draws 1 to 4 skill concepts for slug. Each may require
// programming concepts of the same or a lower level. The programming concepts
// are Universal, so the coverage rule holds.
func genSkillCatalogue(t *rapid.T, slug string, prog []Entry) []Entry {
	n := rapid.IntRange(1, 4).Draw(t, slug+"_n")
	out := make([]Entry, n)
	for i := range out {
		cslug := "c" + string(rune('a'+i))
		c := Concept{
			ID:                 slug + "." + cslug,
			Name:               "Skill " + cslug,
			Slug:               cslug,
			Description:        "A fixture concept used to test cross catalogue validation rules.",
			Level:              rapid.SampledFrom(genLevels).Draw(t, slug+"_level"),
			Category:           slug,
			Prerequisites:      []string{},
			LearningObjectives: []string{"Explain the concept"},
			SubConcepts:        []string{},
			RelatedConcepts:    []string{},
			Tags:               []string{"fixture"},
			Supported:          []string{slug},
			LearningOrder:      (i + 1) * 10,
		}
		for _, p := range prog {
			if genLevelRank(p.Concept.Level) <= genLevelRank(c.Level) &&
				rapid.IntRange(0, 2).Draw(t, slug+"_prereq") == 0 {
				c.Prerequisites = append(c.Prerequisites, p.Concept.ID)
			}
		}
		out[i] = genEntry(c)
	}
	return out
}

func genWorld() *rapid.Generator[genWorldData] {
	return rapid.Custom(func(t *rapid.T) genWorldData {
		prog := genValidCatalogue(8).Draw(t, "programming")
		return genWorldData{
			prog:  prog,
			react: genSkillCatalogue(t, "react", prog),
			sql:   genSkillCatalogue(t, "sql", prog),
		}
	})
}

// genWriteWorld writes the world to a new temporary data directory.
func genWriteWorld(w genWorldData) (string, func(), error) {
	dir, err := os.MkdirTemp("", "catalogue-world-")
	if err != nil {
		return "", func() {}, err
	}
	cleanup := func() { _ = os.RemoveAll(dir) }
	write := func() error {
		if err := genWriteCatalogue(filepath.Join(dir, "programming"), w.prog); err != nil {
			return err
		}
		if err := genWriteCatalogue(filepath.Join(dir, "lang", "react"), w.react); err != nil {
			return err
		}
		if err := genWriteCatalogue(filepath.Join(dir, "lang", "sql"), w.sql); err != nil {
			return err
		}
		return genWriteFile(dir, "lang/skills.json", []byte(genSkillsJSON))
	}
	if err := write(); err != nil {
		cleanup()
		return "", func() {}, err
	}
	return dir, cleanup, nil
}

// genAllIssues returns every issue of res with paths qualified by dataDir.
func genAllIssues(dataDir string, res AllResult) []Issue {
	qualifyPath := func(base, p string) string {
		if strings.HasPrefix(filepath.ToSlash(p), filepath.ToSlash(dataDir)) {
			return filepath.ToSlash(p)
		}
		return filepath.ToSlash(filepath.Join(base, p))
	}
	var out []Issue
	for _, is := range res.Programming.Issues {
		// Comparison, snippet and language registry checks are outside the
		// scope of this property; the fixtures carry no such files.
		if !strings.HasSuffix(is.Path, ConceptFileName) {
			continue
		}
		is.Path = qualifyPath(filepath.Join(dataDir, "programming"), is.Path)
		out = append(out, is)
	}
	for _, s := range res.Skills {
		for _, is := range s.Issues {
			is.Path = qualifyPath(filepath.Join(dataDir, "lang", s.Name), is.Path)
			out = append(out, is)
		}
	}
	for _, is := range res.Shared {
		is.Path = qualifyPath(dataDir, is.Path)
		out = append(out, is)
	}
	return out
}

func TestPropAllRootsValidHasNoErrors(t *testing.T) {
	rapid.Check(t, func(t *rapid.T) {
		w := genWorld().Draw(t, "world")
		dir, cleanup, err := genWriteWorld(w)
		if err != nil {
			t.Fatalf("write world: %v", err)
		}
		defer cleanup()

		res := ValidateAllRoots(dir)
		for _, is := range genAllIssues(dir, res) {
			if is.IsError() {
				t.Fatalf("valid catalogues reported an error: %+v", is)
			}
		}
	})
}

// genFault describes one injected fault. apply mutates the world and returns
// the data-directory-relative path the error must name. post, when set, edits
// the written directory afterwards.
type genFault struct {
	name  string
	apply func(t *rapid.T, w *genWorldData) (faulty string, post func(dir string) error)
}

func genPick(t *rapid.T, label string, entries []Entry) int {
	return rapid.IntRange(0, len(entries)-1).Draw(t, label)
}

func genRewriteJSON(file string, edit func(m map[string]any)) error {
	data, err := os.ReadFile(file)
	if err != nil {
		return err
	}
	var m map[string]any
	if err := json.Unmarshal(data, &m); err != nil {
		return err
	}
	edit(m)
	out, err := json.MarshalIndent(m, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(file, out, 0o644)
}

func genFaults() []genFault {
	skillPath := func(root string, e Entry) string { return path.Join("lang", root, e.Path) }
	return []genFault{
		{"unknown supported slug", func(t *rapid.T, w *genWorldData) (string, func(string) error) {
			i := genPick(t, "i", w.react)
			w.react[i].Concept.Supported = []string{"nope"}
			return skillPath("react", w.react[i]), nil
		}},
		{"empty supported", func(t *rapid.T, w *genWorldData) (string, func(string) error) {
			i := genPick(t, "i", w.prog)
			w.prog[i].Concept.Supported = []string{}
			return path.Join("programming", w.prog[i].Path), nil
		}},
		{"missing prerequisite", func(t *rapid.T, w *genWorldData) (string, func(string) error) {
			i := genPick(t, "i", w.sql)
			w.sql[i].Concept.Prerequisites = append(w.sql[i].Concept.Prerequisites, "prog.ghost-concept")
			return skillPath("sql", w.sql[i]), nil
		}},
		{"skill references another skill", func(t *rapid.T, w *genWorldData) (string, func(string) error) {
			i := genPick(t, "i", w.react)
			j := genPick(t, "j", w.sql)
			w.react[i].Concept.Prerequisites = append(w.react[i].Concept.Prerequisites, w.sql[j].Concept.ID)
			return skillPath("react", w.react[i]), nil
		}},
		{"programming references skill", func(t *rapid.T, w *genWorldData) (string, func(string) error) {
			i := genPick(t, "i", w.prog)
			j := genPick(t, "j", w.react)
			w.prog[i].Concept.RelatedConcepts = append(w.prog[i].Concept.RelatedConcepts, w.react[j].Concept.ID)
			return path.Join("programming", w.prog[i].Path), nil
		}},
		{"duplicate id across catalogues", func(t *rapid.T, w *genWorldData) (string, func(string) error) {
			i := genPick(t, "i", w.sql)
			j := genPick(t, "j", w.prog)
			w.sql[i].Concept.ID = w.prog[j].Concept.ID
			return skillPath("sql", w.sql[i]), nil
		}},
		{"prerequisite not covered", func(t *rapid.T, w *genWorldData) (string, func(string) error) {
			i := genPick(t, "i", w.react)
			j := genPick(t, "j", w.prog)
			w.prog[j].Concept.Supported = []string{"sql"}
			ids := w.react[i].Concept.Prerequisites
			if !genContains(ids, w.prog[j].Concept.ID) {
				w.react[i].Concept.Prerequisites = append(ids, w.prog[j].Concept.ID)
			}
			return skillPath("react", w.react[i]), nil
		}},
		{"invalid JSON", func(t *rapid.T, w *genWorldData) (string, func(string) error) {
			i := genPick(t, "i", w.react)
			rel := skillPath("react", w.react[i])
			return rel, func(dir string) error {
				return os.WriteFile(filepath.Join(dir, filepath.FromSlash(rel)), []byte("{not json"), 0o644)
			}
		}},
		{"unknown field", func(t *rapid.T, w *genWorldData) (string, func(string) error) {
			i := genPick(t, "i", w.sql)
			rel := skillPath("sql", w.sql[i])
			return rel, func(dir string) error {
				return genRewriteJSON(filepath.Join(dir, filepath.FromSlash(rel)), func(m map[string]any) { m["extra"] = 1 })
			}
		}},
		{"orphan directory", func(t *rapid.T, w *genWorldData) (string, func(string) error) {
			return "lang/orphan", func(dir string) error {
				return genWriteFile(dir, "lang/orphan/.gitkeep", nil)
			}
		}},
		{"empty skill directory", func(t *rapid.T, w *genWorldData) (string, func(string) error) {
			w.sql = nil
			return "lang/sql", func(dir string) error {
				return genWriteFile(dir, "lang/sql/.gitkeep", nil)
			}
		}},
	}
}

func TestPropAllRootsInjectedFaultNamesFile(t *testing.T) {
	faults := genFaults()
	rapid.Check(t, func(t *rapid.T) {
		w := genWorld().Draw(t, "world")
		f := rapid.SampledFrom(faults).Draw(t, "fault")
		faulty, post := f.apply(t, &w)

		dir, cleanup, err := genWriteWorld(w)
		if err != nil {
			t.Fatalf("write world: %v", err)
		}
		defer cleanup()
		if post != nil {
			if err := post(dir); err != nil {
				t.Fatalf("inject %q: %v", f.name, err)
			}
		}

		res := ValidateAllRoots(dir)
		want := filepath.ToSlash(filepath.Join(dir, faulty))
		for _, is := range genAllIssues(dir, res) {
			if is.IsError() && strings.HasPrefix(is.Path, want) {
				return
			}
		}
		t.Fatalf("fault %q: no error names %s; issues: %+v", f.name, faulty, genAllIssues(dir, res))
	})
}
