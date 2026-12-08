package seeds

// Shared building blocks for the seeder property tests (tasks 6.2 to 6.6).
//
//   - genCatalogue is a small in-memory catalogue model (concepts, constructs,
//     mappings). It is built with rapid generators (drawCatalogue) and changed
//     with an edit generator (applyEdit). Every edit ends in normalise, which
//     repairs the model so it stays a catalogue that passes validation.
//   - writeCatalogue writes the model to a directory as concept.json,
//     comparison.json, skills.json and constructs.json and returns Options.
//   - checkGenerated runs the catalogue validators over the written files.
//   - expected is the pure reference model: the rows the database must hold.
//   - snapshot reads the database into the same shape, joining numeric IDs
//     back to codes and names, so the two can be compared with diffViews.
//
// A view is a map from table name to sorted text lines. No line holds a
// numeric ID or a timestamp.

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"sort"
	"strings"

	"github.com/edwindijas/go-beyond-your-stack/apps/server/catalogue"
	"github.com/jackc/pgx/v5/pgxpool"
	"pgregory.net/rapid"
)

// propT is the part of testing.TB that both *testing.T and *rapid.T provide.
type propT interface {
	Helper()
	Fatalf(format string, args ...any)
}

const (
	maxGenConcepts = 12
	numGenTags     = 6
)

var (
	genLevels = []string{"basic", "intermediate", "advanced"}
	// genLangs are the generated Language_Keys, with their skills.json names.
	genLangs      = []string{"go", "python", "java"}
	genLangNames  = map[string]string{"go": "Golang", "python": "Python", "java": "Java"}
	genVerbs      = []string{"Understand", "Explain", "Describe", "Identify", "Apply", "Compare", "Use", "Recognise", "Read", "Write", "Design", "Analyse", "Choose", "Implement"}
	genCategories = []string{"cat-a", "cat-b", "cat-c"}
)

func levelRank(level string) int {
	for i, l := range genLevels {
		if l == level {
			return i
		}
	}
	return 0
}

// genConstruct is one registry entry.
type genConstruct struct{ Code, Name, Description string }

// genMapping is one mapping of a comparison. Source "" is a null source and
// Target "" is a null target (an Empty_Mapping). Scores are tenths, 2 to 10,
// so the relationship is never none for a real target.
type genMapping struct {
	Source, Target string
	Scores         [7]int
}

func (m genMapping) empty() bool { return m.Target == "" }

// genConcept is one concept. Parent, Prereqs and Related hold slugs.
type genConcept struct {
	Slug, Name, Description, Level, Category string
	Parent                                   string
	Prereqs, Related                         []string
	Objectives, Tags                         []string
	HasComparison                            bool
	// Mappings is keyed "<src>><tgt>". Only set when HasComparison is true.
	Mappings map[string][]genMapping
}

func (k genConcept) code() string { return "prog." + k.Category + "." + k.Slug }

// genCatalogue is the whole generated catalogue. The slice order of Concepts
// is the generation order: a parent or prerequisite always comes earlier.
type genCatalogue struct {
	Concepts                   []genConcept
	Constructs                 map[string][]genConstruct // language key -> constructs
	nextConcept, nextConstruct int
}

func pairKey(src, tgt string) string { return src + ">" + tgt }

// ---------------------------------------------------------------- generators

// drawCatalogue draws a valid catalogue of 1 to maxGenConcepts concepts.
func drawCatalogue(t *rapid.T) *genCatalogue {
	c := &genCatalogue{Constructs: map[string][]genConstruct{}}
	for _, lang := range genLangs {
		n := rapid.IntRange(1, 4).Draw(t, "constructs "+lang)
		for i := 0; i < n; i++ {
			c.addConstruct(lang)
		}
	}
	n := rapid.IntRange(1, maxGenConcepts).Draw(t, "concepts")
	for i := 0; i < n; i++ {
		c.Concepts = append(c.Concepts, drawConcept(t, c))
		c.normalise() // keep earlier-concept rules for the next draw
	}
	return c
}

func (c *genCatalogue) addConstruct(lang string) {
	n := c.nextConstruct
	c.nextConstruct++
	c.Constructs[lang] = append(c.Constructs[lang], genConstruct{
		Code:        fmt.Sprintf("%s.k%d", lang, n),
		Name:        fmt.Sprintf("Construct k%d", n),
		Description: fmt.Sprintf("Describes construct k%d.", n),
	})
}

// drawConcept draws a new concept that would be appended to c.
func drawConcept(t *rapid.T, c *genCatalogue) genConcept {
	n := c.nextConcept
	c.nextConcept++
	k := genConcept{
		Slug:        fmt.Sprintf("c%d", n),
		Name:        fmt.Sprintf("Concept c%d", n),
		Description: fmt.Sprintf("Describes concept c%d.", n),
		Level:       rapid.SampledFrom(genLevels).Draw(t, "level"),
		Category:    rapid.SampledFrom(genCategories).Draw(t, "category"),
		Objectives:  drawObjectives(t),
		Tags:        drawTags(t),
	}
	if len(c.Concepts) > 0 {
		if rapid.Bool().Draw(t, "has parent") {
			k.Parent = c.Concepts[rapid.IntRange(0, len(c.Concepts)-1).Draw(t, "parent")].Slug
		}
		for _, other := range c.Concepts {
			if rapid.IntRange(0, 4).Draw(t, "prereq?") == 0 {
				k.Prereqs = append(k.Prereqs, other.Slug)
			}
			if rapid.IntRange(0, 5).Draw(t, "related?") == 0 {
				k.Related = append(k.Related, other.Slug)
			}
		}
	}
	if rapid.Bool().Draw(t, "has comparison") {
		k.HasComparison = true
		k.Mappings = drawMappings(t, c)
	}
	return k
}

func drawObjectives(t *rapid.T) []string {
	n := rapid.IntRange(1, 4).Draw(t, "objectives")
	out := make([]string, n)
	for i := range out {
		out[i] = fmt.Sprintf("%s topic %d.", rapid.SampledFrom(genVerbs).Draw(t, "verb"), rapid.IntRange(0, 99).Draw(t, "topic"))
	}
	return out
}

func drawTags(t *rapid.T) []string {
	n := rapid.IntRange(1, 3).Draw(t, "tags")
	out := make([]string, n)
	for i := range out {
		out[i] = fmt.Sprintf("tag-%d", rapid.IntRange(0, numGenTags-1).Draw(t, "tag"))
	}
	return out
}

func drawMappings(t *rapid.T, c *genCatalogue) map[string][]genMapping {
	out := map[string][]genMapping{}
	for _, src := range genLangs {
		for _, tgt := range genLangs {
			if src != tgt {
				out[pairKey(src, tgt)] = drawMappingList(t, c, src, tgt)
			}
		}
	}
	return out
}

func drawMappingList(t *rapid.T, c *genCatalogue, src, tgt string) []genMapping {
	n := rapid.IntRange(1, 3).Draw(t, "mappings")
	out := make([]genMapping, 0, n)
	for i := 0; i < n; i++ {
		var m genMapping
		// -1 picks a null source.
		if s := rapid.IntRange(-1, len(c.Constructs[src])-1).Draw(t, "source"); s >= 0 {
			m.Source = c.Constructs[src][s].Code
		}
		if rapid.IntRange(0, 5).Draw(t, "empty?") == 0 {
			out = append(out, m) // Empty_Mapping: normalise keeps just one
			continue
		}
		m.Target = c.Constructs[tgt][rapid.IntRange(0, len(c.Constructs[tgt])-1).Draw(t, "target")].Code
		for d := range m.Scores {
			m.Scores[d] = rapid.IntRange(2, 10).Draw(t, "score")
		}
		out = append(out, m)
	}
	return out
}

// applyEdit applies one random change to c and repairs the model. The changes
// are: rename, add, remove (also parents with children), grow or shrink
// objectives, change tags, add or drop relations, change parents, switch a
// comparison on or off, change mappings, and add, remove or rename constructs.
func applyEdit(t *rapid.T, c *genCatalogue) {
	pickConcept := func(label string) int {
		return rapid.IntRange(0, len(c.Concepts)-1).Draw(t, label)
	}
	op := rapid.SampledFrom([]string{
		"rename", "add", "remove", "objectives", "tags", "related", "prereq",
		"parent", "comparison", "mappings", "construct",
	}).Draw(t, "edit")

	switch op {
	case "rename":
		k := &c.Concepts[pickConcept("rename concept")]
		v := rapid.IntRange(0, 99).Draw(t, "variant")
		k.Name = fmt.Sprintf("Renamed %s %d", k.Slug, v)
		k.Description = fmt.Sprintf("Describes %s variant %d.", k.Slug, v)
	case "add":
		if len(c.Concepts) < maxGenConcepts {
			c.Concepts = append(c.Concepts, drawConcept(t, c))
		}
	case "remove":
		if len(c.Concepts) > 1 {
			i := pickConcept("remove concept")
			c.Concepts = slices.Delete(c.Concepts, i, i+1)
		}
	case "objectives":
		c.Concepts[pickConcept("objectives concept")].Objectives = drawObjectives(t)
	case "tags":
		c.Concepts[pickConcept("tags concept")].Tags = drawTags(t)
	case "related":
		i, j := pickConcept("related a"), pickConcept("related b")
		a, b := &c.Concepts[i], &c.Concepts[j]
		if i == j {
			break
		}
		if slices.Contains(a.Related, b.Slug) {
			a.Related = slices.DeleteFunc(slices.Clone(a.Related), func(s string) bool { return s == b.Slug })
			b.Related = slices.DeleteFunc(slices.Clone(b.Related), func(s string) bool { return s == a.Slug })
		} else {
			a.Related = append(slices.Clone(a.Related), b.Slug)
		}
	case "prereq":
		i, j := pickConcept("prereq a"), pickConcept("prereq b")
		a, b := &c.Concepts[i], &c.Concepts[j]
		if slices.Contains(a.Prereqs, b.Slug) {
			a.Prereqs = slices.DeleteFunc(slices.Clone(a.Prereqs), func(s string) bool { return s == b.Slug })
		} else {
			a.Prereqs = append(slices.Clone(a.Prereqs), b.Slug) // normalise drops it if not allowed
		}
	case "parent":
		k := &c.Concepts[pickConcept("parent child")]
		if j := rapid.IntRange(-1, len(c.Concepts)-1).Draw(t, "new parent"); j >= 0 {
			k.Parent = c.Concepts[j].Slug // normalise clears it unless earlier
		} else {
			k.Parent = ""
		}
	case "comparison":
		k := &c.Concepts[pickConcept("comparison concept")]
		k.HasComparison = !k.HasComparison
		k.Mappings = nil
		if k.HasComparison {
			k.Mappings = drawMappings(t, c)
		}
	case "mappings":
		k := &c.Concepts[pickConcept("mappings concept")]
		if k.HasComparison {
			src := rapid.SampledFrom(genLangs).Draw(t, "mapping src")
			tgt := rapid.SampledFrom(genLangs).Draw(t, "mapping tgt")
			if src != tgt {
				k.Mappings[pairKey(src, tgt)] = drawMappingList(t, c, src, tgt)
			}
		}
	case "construct":
		lang := rapid.SampledFrom(genLangs).Draw(t, "construct lang")
		list := c.Constructs[lang]
		switch rapid.IntRange(0, 2).Draw(t, "construct op") {
		case 0:
			c.addConstruct(lang)
		case 1: // remove; mappings that use it are dropped by normalise
			i := rapid.IntRange(0, len(list)-1).Draw(t, "construct to remove")
			c.Constructs[lang] = slices.Delete(slices.Clone(list), i, i+1)
		default:
			i := rapid.IntRange(0, len(list)-1).Draw(t, "construct to rename")
			list = slices.Clone(list)
			list[i].Name = fmt.Sprintf("Renamed %s %d", list[i].Code, rapid.IntRange(0, 99).Draw(t, "construct variant"))
			c.Constructs[lang] = list
		}
	}
	c.normalise()
}

// normalise repairs the model after a change so that it is a valid catalogue:
// parents and prerequisites point to earlier concepts (no cycles) and
// prerequisites never to a higher level; related links are symmetric and
// exist; every language has a construct; every comparison has a complete,
// duplicate-free matrix that only uses existing constructs; Empty_Mappings
// stand alone; tags and objectives are non-empty.
func (c *genCatalogue) normalise() {
	for _, lang := range genLangs {
		if len(c.Constructs[lang]) == 0 {
			c.addConstruct(lang)
		}
	}
	index := make(map[string]int, len(c.Concepts))
	for i, k := range c.Concepts {
		index[k.Slug] = i
	}
	extraRelated := make(map[string][]string)
	for i := range c.Concepts {
		k := &c.Concepts[i]
		if j, ok := index[k.Parent]; !ok || j >= i {
			k.Parent = ""
		}
		k.Prereqs = cleanSlugs(k.Prereqs, func(s string) bool {
			j, ok := index[s]
			return ok && j < i && levelRank(c.Concepts[j].Level) <= levelRank(k.Level)
		})
		k.Related = cleanSlugs(k.Related, func(s string) bool {
			_, ok := index[s]
			return ok && s != k.Slug
		})
		for _, r := range k.Related {
			extraRelated[r] = append(extraRelated[r], k.Slug)
		}
		k.Tags = cleanSlugs(k.Tags, func(string) bool { return true })
		if len(k.Tags) == 0 {
			k.Tags = []string{"tag-0"}
		}
		if len(k.Objectives) == 0 {
			k.Objectives = []string{"Use the concept."}
		}
		c.normaliseMappings(k)
	}
	for i := range c.Concepts {
		k := &c.Concepts[i]
		k.Related = cleanSlugs(append(slices.Clone(k.Related), extraRelated[k.Slug]...), func(string) bool { return true })
	}
}

func (c *genCatalogue) hasConstruct(lang, code string) bool {
	return slices.ContainsFunc(c.Constructs[lang], func(x genConstruct) bool { return x.Code == code })
}

func (c *genCatalogue) normaliseMappings(k *genConcept) {
	if !k.HasComparison {
		k.Mappings = nil
		return
	}
	out := map[string][]genMapping{}
	for _, src := range genLangs {
		for _, tgt := range genLangs {
			if src == tgt {
				continue
			}
			var list []genMapping
			seen := map[[2]string]bool{}
			for _, m := range k.Mappings[pairKey(src, tgt)] {
				if (m.Source != "" && !c.hasConstruct(src, m.Source)) || (m.Target != "" && !c.hasConstruct(tgt, m.Target)) {
					continue
				}
				key := [2]string{m.Source, m.Target}
				if seen[key] {
					continue
				}
				seen[key] = true
				list = append(list, m)
			}
			if i := slices.IndexFunc(list, genMapping.empty); i >= 0 {
				list = []genMapping{list[i]} // an Empty_Mapping stands alone
			}
			if len(list) == 0 {
				list = []genMapping{{}}
			}
			out[pairKey(src, tgt)] = list
		}
	}
	k.Mappings = out
}

// cleanSlugs keeps the values accepted by keep, sorted and without duplicates.
func cleanSlugs(in []string, keep func(string) bool) []string {
	out := make([]string, 0, len(in))
	for _, s := range in {
		if keep(s) {
			out = append(out, s)
		}
	}
	sort.Strings(out)
	return slices.Compact(out)
}

// ------------------------------------------------------------------- writing

// toMapping builds the catalogue mapping for a generated one. The relationship
// is the suggested one, so the validator raises no warning.
func (m genMapping) toMapping() (catalogue.Mapping, *string) {
	var source *string
	if m.Source != "" {
		s := m.Source
		source = &s
	}
	if m.empty() {
		return catalogue.Mapping{
			Relationship: catalogue.RelNone, LearningAction: catalogue.ActionNew,
		}, source
	}
	f := func(i int) float64 { return float64(m.Scores[i]) / 10 }
	sc := catalogue.Scores{
		Purpose: f(0), Syntax: f(1), Semantics: f(2), Behaviour: f(3),
		Memory: f(4), TypeSystem: f(5), Runtime: f(6),
	}
	target := m.Target
	overall := catalogue.Overall(sc)
	rel := catalogue.SuggestedRelationship(overall)
	action := map[string]string{
		catalogue.RelEquivalent: catalogue.ActionIgnore,
		catalogue.RelSimilar:    catalogue.ActionAdapt,
		catalogue.RelPartial:    catalogue.ActionAdaptAndFill,
		catalogue.RelDifferent:  catalogue.ActionReview,
	}[rel]
	return catalogue.Mapping{
		Source: m.Source, Target: &target, Scores: sc, Overall: overall,
		Relationship: rel, LearningAction: action,
	}, source
}

// jsonMapping is catalogue.Mapping with a nullable source, for writing.
type jsonMapping struct {
	Source  *string          `json:"source"`
	Target  *string          `json:"target"`
	Scores  catalogue.Scores `json:"scores"`
	Overall float64          `json:"overall_similarity"`
	Rel     string           `json:"relationship"`
	Action  string           `json:"learning_action"`
}

// writeCatalogue replaces dir with the files of c and returns Options that
// point at them. Layout: dir/programming/<level>/<slug>/..., dir/lang/....
func writeCatalogue(t propT, dir string, c *genCatalogue) Options {
	t.Helper()
	if err := os.RemoveAll(dir); err != nil {
		t.Fatalf("clear %s: %v", dir, err)
	}
	write := func(path string, v any) {
		data, err := json.MarshalIndent(v, "", "  ")
		if err != nil {
			t.Fatalf("marshal %s: %v", path, err)
		}
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatalf("mkdir for %s: %v", path, err)
		}
		if err := os.WriteFile(path, data, 0o644); err != nil {
			t.Fatalf("write %s: %v", path, err)
		}
	}

	type skill struct {
		Name     string  `json:"name"`
		Parent   *string `json:"parent"`
		Type     string  `json:"type"`
		CanTutor bool    `json:"can_tutor"`
	}
	var skills []skill
	for _, l := range genLangs {
		skills = append(skills, skill{Name: genLangNames[l], Type: "language", CanTutor: true})
	}
	langDir := filepath.Join(dir, "lang")
	write(filepath.Join(langDir, "skills.json"), skills)
	reg := map[string][]catalogue.Construct{}
	for lang, list := range c.Constructs {
		for _, k := range list {
			reg[lang] = append(reg[lang], catalogue.Construct{ID: k.Code, Name: k.Name, Description: k.Description, Order: len(reg[lang]) + 1})
		}
	}
	write(filepath.Join(langDir, "constructs.json"), reg)

	codes := make(map[string]string, len(c.Concepts))
	children := make(map[string][]string)
	for _, k := range c.Concepts {
		codes[k.Slug] = k.code()
	}
	for _, k := range c.Concepts {
		if k.Parent != "" {
			children[k.Parent] = append(children[k.Parent], k.code())
		}
	}
	toCodes := func(slugs []string) []string {
		out := make([]string, 0, len(slugs))
		for _, s := range slugs {
			out = append(out, codes[s])
		}
		return out
	}

	root := filepath.Join(dir, "programming")
	nextOrder := map[string]int{} // learning_order must be unique per level
	for _, k := range c.Concepts {
		nextOrder[k.Level] += 10
		cd := catalogue.Concept{
			ID: k.code(), Name: k.Name, Slug: k.Slug, Description: k.Description,
			Level: k.Level, Category: k.Category,
			Prerequisites:      toCodes(k.Prereqs),
			LearningObjectives: k.Objectives,
			SubConcepts:        append([]string{}, children[k.Slug]...),
			RelatedConcepts:    toCodes(k.Related),
			Tags:               k.Tags,
			Supported:          []string{"*"},
			LearningOrder:      nextOrder[k.Level],
		}
		if k.Parent != "" {
			p := codes[k.Parent]
			cd.ParentID = &p
		}
		sort.Strings(cd.SubConcepts)
		conceptDir := filepath.Join(root, k.Level, k.Slug)
		write(filepath.Join(conceptDir, "concept.json"), cd)

		if !k.HasComparison {
			continue
		}
		cmp := map[string]map[string][]jsonMapping{}
		for _, src := range genLangs {
			cmp[src] = map[string][]jsonMapping{}
			for _, tgt := range genLangs {
				if src == tgt {
					continue
				}
				list := []jsonMapping{}
				for _, gm := range k.Mappings[pairKey(src, tgt)] {
					m, source := gm.toMapping()
					list = append(list, jsonMapping{
						Source: source, Target: m.Target, Scores: m.Scores,
						Overall: m.Overall, Rel: m.Relationship, Action: m.LearningAction,
					})
				}
				cmp[src][tgt] = list
			}
		}
		write(filepath.Join(conceptDir, catalogue.ComparisonFileName), cmp)
	}
	return Options{Root: root, LangDir: langDir}
}

// checkGenerated fails t when the files written for opts do not pass the
// catalogue validators (concept files, registry, every comparison). Only
// error issues fail the check.
func checkGenerated(t propT, opts Options) {
	t.Helper()
	entries, issues := catalogue.Load(opts.Root)
	issues = append(issues, catalogue.ValidateEntries(entries)...)
	langs, li := catalogue.LoadLanguages(filepath.Join(opts.LangDir, "skills.json"))
	issues = append(issues, li...)
	reg, ri := catalogue.LoadRegistry(filepath.Join(opts.LangDir, "constructs.json"), langs)
	issues = append(issues, ri...)
	for _, e := range entries {
		rel := filepath.Join(filepath.Dir(e.Path), catalogue.ComparisonFileName)
		data, err := os.ReadFile(filepath.Join(opts.Root, rel))
		if err != nil {
			continue
		}
		issues = append(issues, catalogue.CheckComparisonBytes(rel, e.Concept.ID, data, langs, reg)...)
	}
	var b strings.Builder
	for _, is := range issues {
		if is.IsError() {
			fmt.Fprintf(&b, "\n  %s: %s", is.Path, is.Message)
		}
	}
	if b.Len() > 0 {
		t.Fatalf("generated catalogue is invalid:%s", b.String())
	}
}

// ----------------------------------------------------------- reference model

// view maps a table name to its sorted text lines.
type view map[string][]string

func f3(v float64) string { return fmt.Sprintf("%.3f", v) }

func orDash(s string) string {
	if s == "" {
		return "-"
	}
	return s
}

// expected returns the rows the database must hold for c, written with codes
// and names. It does not use the seeder code. Line formats match snapshot.
func expected(c *genCatalogue) view {
	v := view{}
	codes := make(map[string]string, len(c.Concepts))
	for _, k := range c.Concepts {
		codes[k.Slug] = k.code()
	}
	for lang, list := range c.Constructs {
		for _, k := range list {
			v[tableConstructs] = append(v[tableConstructs], strings.Join([]string{k.Code, lang, k.Name, k.Description}, "|"))
		}
	}
	tags := map[string]bool{}
	for _, k := range c.Concepts {
		code := k.code()
		parent := ""
		if k.Parent != "" {
			parent = codes[k.Parent]
		}
		v[tableConcepts] = append(v[tableConcepts], strings.Join([]string{
			code, k.Name, k.Slug, k.Description, k.Level, k.Category, orDash(parent)}, "|"))
		for i, o := range k.Objectives {
			v[tableObjectives] = append(v[tableObjectives], fmt.Sprintf("%s|%03d|%s", code, i, o))
		}
		for _, p := range k.Prereqs {
			v[tablePrereqs] = append(v[tablePrereqs], code+">"+codes[p])
		}
		for _, r := range k.Related {
			v[tableRelated] = append(v[tableRelated], code+">"+codes[r])
		}
		for _, tag := range k.Tags {
			tags[tag] = true
			v[tableConceptTags] = append(v[tableConceptTags], code+">"+tag)
		}
		for key, list := range k.Mappings {
			src, tgt, _ := strings.Cut(key, ">")
			for _, gm := range list {
				m, _ := gm.toMapping()
				tgtCode := ""
				if m.Target != nil {
					tgtCode = *m.Target
				}
				s := m.Scores
				v[tableMappings] = append(v[tableMappings], strings.Join([]string{
					code, src, tgt, orDash(gm.Source), orDash(tgtCode),
					strings.Join([]string{f3(s.Purpose), f3(s.Syntax), f3(s.Semantics), f3(s.Behaviour),
						f3(s.Memory), f3(s.TypeSystem), f3(s.Runtime)}, ","),
					f3(m.Overall), m.Relationship, m.LearningAction}, "|"))
			}
		}
	}
	for tag := range tags {
		v[tableTags] = append(v[tableTags], tag)
	}
	return v.sorted()
}

// sorted sorts every table and gives every seeded table a non-nil slice.
func (v view) sorted() view {
	for _, table := range seededTables {
		if v[table] == nil {
			v[table] = []string{}
		}
		sort.Strings(v[table])
	}
	return v
}

// snapshotQueries read each table with numeric IDs joined back to codes. The
// text is constant; no input is interpolated.
var snapshotQueries = map[string]string{
	tableConstructs: `SELECT code || '|' || language || '|' || name || '|' || description FROM constructs`,
	tableConcepts: `SELECT c.code || '|' || c.name || '|' || c.slug || '|' || c.description || '|' || c.level::text
		|| '|' || c.category || '|' || COALESCE(p.code, '-')
		FROM programming_concepts c LEFT JOIN programming_concepts p ON p.id = c.parent_id`,
	tableTags: `SELECT name FROM tags`,
	tableObjectives: `SELECT c.code || '|' || lpad(o.position::text, 3, '0') || '|' || o.objective
		FROM concept_learning_objectives o JOIN programming_concepts c ON c.id = o.concept_id`,
	tablePrereqs: `SELECT c.code || '>' || p.code FROM concept_prerequisites r
		JOIN programming_concepts c ON c.id = r.concept_id
		JOIN programming_concepts p ON p.id = r.prerequisite_concept_id`,
	tableRelated: `SELECT c.code || '>' || p.code FROM concept_related_concepts r
		JOIN programming_concepts c ON c.id = r.concept_id
		JOIN programming_concepts p ON p.id = r.related_concept_id`,
	tableConceptTags: `SELECT c.code || '>' || g.name FROM concept_tags ct
		JOIN programming_concepts c ON c.id = ct.concept_id
		JOIN tags g ON g.id = ct.tag_id`,
	tableMappings: `SELECT c.code || '|' || m.source_language || '|' || m.target_language
		|| '|' || COALESCE(s.code, '-') || '|' || COALESCE(g.code, '-')
		|| '|' || m.scores_purpose::text || ',' || m.scores_syntax::text || ',' || m.scores_semantics::text
		|| ',' || m.scores_behaviour::text || ',' || m.scores_memory::text || ',' || m.scores_type_system::text
		|| ',' || m.scores_runtime::text
		|| '|' || m.overall_similarity::text || '|' || m.relationship::text || '|' || m.learning_action::text
		FROM skill_similarity_mappings m
		JOIN programming_concepts c ON c.id = m.skill_id
		LEFT JOIN constructs s ON s.id = m.source_construct_id
		LEFT JOIN constructs g ON g.id = m.target_construct_id`,
}

// snapshot reads the seeded tables into a view, using codes and names only.
func snapshot(t propT, pool *pgxpool.Pool) view {
	t.Helper()
	v := view{}
	for table, query := range snapshotQueries {
		rows, err := pool.Query(context.Background(), query)
		if err != nil {
			t.Fatalf("snapshot %s: %v", table, err)
		}
		for rows.Next() {
			var s string
			if err := rows.Scan(&s); err != nil {
				rows.Close()
				t.Fatalf("snapshot %s: scan: %v", table, err)
			}
			v[table] = append(v[table], s)
		}
		rows.Close()
		if err := rows.Err(); err != nil {
			t.Fatalf("snapshot %s: %v", table, err)
		}
	}
	return v.sorted()
}

// diffViews returns "" when a and b are equal, otherwise a description of the
// lines that differ per table.
func diffViews(got, want view) string {
	var b strings.Builder
	for _, table := range seededTables {
		if slices.Equal(got[table], want[table]) {
			continue
		}
		fmt.Fprintf(&b, "table %s differs\n", table)
		for _, l := range got[table] {
			if !slices.Contains(want[table], l) {
				fmt.Fprintf(&b, "  only in database: %s\n", l)
			}
		}
		for _, l := range want[table] {
			if !slices.Contains(got[table], l) {
				fmt.Fprintf(&b, "  only in catalogue: %s\n", l)
			}
		}
	}
	return b.String()
}

// resetSeededTables empties every seeded table and restarts the IDs, so each
// property iteration starts from an empty database without re-running the
// migrations.
func resetSeededTables(t propT, pool *pgxpool.Pool) {
	t.Helper()
	_, err := pool.Exec(context.Background(),
		"TRUNCATE "+strings.Join(seededTables, ", ")+" RESTART IDENTITY CASCADE")
	if err != nil {
		t.Fatalf("reset tables: %v", err)
	}
}
