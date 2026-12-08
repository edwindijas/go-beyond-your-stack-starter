package seeds

import (
	"errors"
	"fmt"
	"sort"
	"strings"

	"github.com/edwindijas/go-beyond-your-stack/apps/server/catalogue"
)

// plan is the in-memory set of rows the database must hold after a Run. It
// uses codes and names, never numeric IDs. Every slice is sorted by its key so
// the order does not depend on file read order.
type plan struct {
	constructs []constructRow
	concepts   []conceptRow
	tags       []string
	objectives []objectiveRow
	prereqs    []pairRow
	related    []pairRow
	conceptTag []pairRow
	mappings   []mappingRow
	tasks      []taskRow
	snippets   []snippetRow
}

// taskRow is one task.json. The JSON columns are already encoded.
type taskRow struct {
	code, conceptCode, title, taskType, difficulty string
	description, question, expectedOutcome         string
	optional                                       bool
	position, estimatedMinutes                     int
	hints, tags, answer, multipleChoice            string
}

// snippetRow is one language entry of a snippets.json.
type snippetRow struct {
	conceptCode, language, code, description string
}

type constructRow struct {
	code, language, name, description string
}

type conceptRow struct {
	code, name, slug, description, level, category string
	parentCode                                     *string
	catalogue                                      string
	supported                                      []string
	learningOrder                                  int
}

type objectiveRow struct {
	conceptCode string
	position    int
	text        string
}

// pairRow links a concept to another concept (prerequisite, related) or to a
// tag name (concept tag).
type pairRow struct {
	conceptCode, otherCode string
}

type mappingRow struct {
	conceptCode  string
	srcLang      string
	tgtLang      string
	srcCode      *string // nil when the source language has no construct
	tgtCode      *string // nil for an Empty_Mapping
	scores       catalogue.Scores
	overall      float64
	relationship string
	action       string
}

// buildPlan turns the loaded catalogue into a plan. It is pure: no I/O and no
// database values. It returns an error wrapping ErrUnresolved, naming the
// concept and the missing code, for an unknown parent, prerequisite, related
// concept or construct code.
func buildPlan(src *source) (*plan, error) {
	p := &plan{}

	known := make(map[string]struct{}, len(src.entries))
	for _, e := range src.entries {
		known[e.Concept.ID] = struct{}{}
	}

	constructCodes := make(map[string]struct{})
	for lang, list := range src.registry {
		for _, c := range list {
			constructCodes[c.ID] = struct{}{}
			p.constructs = append(p.constructs, constructRow{
				code: c.ID, language: lang, name: c.Name, description: c.Description,
			})
		}
	}
	sort.Slice(p.constructs, func(i, j int) bool { return p.constructs[i].code < p.constructs[j].code })

	entries := make([]catalogue.Entry, len(src.entries))
	copy(entries, src.entries)
	sort.Slice(entries, func(i, j int) bool { return entries[i].Concept.ID < entries[j].Concept.ID })

	tagSet := make(map[string]struct{})
	for _, e := range entries {
		c := e.Concept
		row := conceptRow{
			code: c.ID, name: c.Name, slug: c.Slug, description: c.Description,
			level: c.Level, category: c.Category,
			catalogue: catalogueName(e), supported: supportedOrUniversal(c.Supported),
			learningOrder: c.LearningOrder,
		}
		if c.ParentID != nil {
			if _, ok := known[*c.ParentID]; !ok {
				return nil, unresolved(c.ID, "parent", *c.ParentID)
			}
			parent := *c.ParentID
			row.parentCode = &parent
		}
		p.concepts = append(p.concepts, row)

		for i, text := range c.LearningObjectives {
			p.objectives = append(p.objectives, objectiveRow{conceptCode: c.ID, position: i, text: text})
		}

		var err error
		if p.prereqs, err = appendRelations(p.prereqs, c.ID, "prerequisite", c.Prerequisites, known); err != nil {
			return nil, err
		}
		if p.related, err = appendRelations(p.related, c.ID, "related concept", c.RelatedConcepts, known); err != nil {
			return nil, err
		}

		for _, tag := range uniqueSorted(c.Tags) {
			tagSet[tag] = struct{}{}
			p.conceptTag = append(p.conceptTag, pairRow{conceptCode: c.ID, otherCode: tag})
		}

		rows, err := buildMappings(c.ID, src.comparisons[c.ID], constructCodes)
		if err != nil {
			return nil, err
		}
		p.mappings = append(p.mappings, rows...)
		rows2, err := buildSnippets(c.ID, src.snippets[c.ID])
		if err != nil {
			return nil, err
		}
		p.snippets = append(p.snippets, rows2...)
		if t, ok := src.tasks[c.ID]; ok {
			row, err := buildTask(c.ID, t)
			if err != nil {
				return nil, err
			}
			p.tasks = append(p.tasks, row)
		}
	}

	p.tags = make([]string, 0, len(tagSet))
	for t := range tagSet {
		p.tags = append(p.tags, t)
	}
	sort.Strings(p.tags)

	return p, nil
}

// ErrBlankSnippet means a snippets.json entry has an empty code or description.
var ErrBlankSnippet = errors.New("blank snippet field")

// buildSnippets flattens one concept's snippets.json into rows sorted by
// language. A blank code or description is an error that names the concept.
func buildSnippets(conceptCode string, sn catalogue.Snippets) ([]snippetRow, error) {
	langs := make([]string, 0, len(sn))
	for lang := range sn {
		langs = append(langs, lang)
	}
	sort.Strings(langs)
	rows := make([]snippetRow, 0, len(langs))
	for _, lang := range langs {
		s := sn[lang]
		if strings.TrimSpace(s.Code) == "" {
			return nil, fmt.Errorf("concept %s: snippet %q: code is empty: %w", conceptCode, lang, ErrBlankSnippet)
		}
		if strings.TrimSpace(s.Description) == "" {
			return nil, fmt.Errorf("concept %s: snippet %q: description is empty: %w", conceptCode, lang, ErrBlankSnippet)
		}
		rows = append(rows, snippetRow{conceptCode: conceptCode, language: lang, code: s.Code, description: s.Description})
	}
	return rows, nil
}

// appendRelations resolves codes against known and appends one pair per
// distinct code, in sorted order.
func appendRelations(dst []pairRow, conceptCode, kind string, codes []string, known map[string]struct{}) ([]pairRow, error) {
	for _, code := range uniqueSorted(codes) {
		if _, ok := known[code]; !ok {
			return nil, unresolved(conceptCode, kind, code)
		}
		dst = append(dst, pairRow{conceptCode: conceptCode, otherCode: code})
	}
	return dst, nil
}

// buildMappings flattens one concept's comparison into sorted rows and
// resolves construct codes. An Empty_Mapping (nil target) is normalised to
// relationship none, action new and zero scores.
func buildMappings(conceptCode string, cmp catalogue.Comparison, constructs map[string]struct{}) ([]mappingRow, error) {
	var rows []mappingRow
	for srcLang, targets := range cmp {
		for tgtLang, list := range targets {
			for _, m := range list {
				row := mappingRow{
					conceptCode: conceptCode, srcLang: srcLang, tgtLang: tgtLang,
					scores: m.Scores, overall: m.Overall,
					relationship: m.Relationship, action: m.LearningAction,
				}
				if m.Source != "" {
					if _, ok := constructs[m.Source]; !ok {
						return nil, unresolved(conceptCode, "source construct", m.Source)
					}
					code := m.Source
					row.srcCode = &code
				}
				if m.Target == nil {
					row.scores = catalogue.Scores{}
					row.overall = 0
					row.relationship = catalogue.RelNone
					row.action = catalogue.ActionNew
				} else {
					if _, ok := constructs[*m.Target]; !ok {
						return nil, unresolved(conceptCode, "target construct", *m.Target)
					}
					code := *m.Target
					row.tgtCode = &code
				}
				rows = append(rows, row)
			}
		}
	}
	sort.Slice(rows, func(i, j int) bool { return mappingLess(rows[i], rows[j]) })
	return rows, nil
}

// mappingLess orders mappings by (source language, target language, source
// code, target code). A nil code sorts before any value.
func mappingLess(a, b mappingRow) bool {
	if a.srcLang != b.srcLang {
		return a.srcLang < b.srcLang
	}
	if a.tgtLang != b.tgtLang {
		return a.tgtLang < b.tgtLang
	}
	if c := compareCode(a.srcCode, b.srcCode); c != 0 {
		return c < 0
	}
	return compareCode(a.tgtCode, b.tgtCode) < 0
}

func compareCode(a, b *string) int {
	switch {
	case a == nil && b == nil:
		return 0
	case a == nil:
		return -1
	case b == nil:
		return 1
	case *a < *b:
		return -1
	case *a > *b:
		return 1
	}
	return 0
}

// uniqueSorted returns the distinct values of in, sorted.
func uniqueSorted(in []string) []string {
	if len(in) == 0 {
		return nil
	}
	out := make([]string, len(in))
	copy(out, in)
	sort.Strings(out)
	j := 0
	for i, v := range out {
		if i == 0 || v != out[j-1] {
			out[j] = v
			j++
		}
	}
	return out[:j]
}

// unresolved builds an ErrUnresolved error naming the concept and the code.
func unresolved(conceptCode, kind, code string) error {
	return fmt.Errorf("concept %s: %s %q not found: %w", conceptCode, kind, code, ErrUnresolved)
}

// supportedOrUniversal returns supported, or the universal marker when it is empty.
func supportedOrUniversal(supported []string) []string {
	if len(supported) == 0 {
		return []string{"*"}
	}
	return supported
}

// catalogueName returns the entry's catalogue, "programming" when unset.
func catalogueName(e catalogue.Entry) string {
	if e.Catalogue == "" {
		return programmingCatalogue
	}
	return e.Catalogue
}
