package seeds

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"pgregory.net/rapid"
)

// Property 5: Unresolvable or invalid input changes nothing.
//
// For any seeded database and a catalogue with an unknown parent,
// prerequisite, related concept or construct code (a source or target that is
// not in the registry, or a construct removed from the registry while a
// mapping still uses it), or one that fails validation, Run returns an error
// that names the concept and, for an unresolved code, the missing code. A
// snapshot of every seeded table is identical before and after the failed run.
//
// The loader checks concept references with ValidateEntries, so an unknown
// parent, prerequisite or related concept is rejected there (the error names
// the concept file and the code). The same unknown reference given straight to
// buildPlan returns ErrUnresolved. Construct codes are only resolved by
// buildPlan, so Run returns ErrUnresolved for them.
//
// **Validates: Requirements 2.6, 3.3, 6.4, 7.8, 9.2, 9.3**
func TestPropSeedErrorsChangeNothing(t *testing.T) {
	pool := newTestPool(t)
	base := t.TempDir()
	iteration := 0

	kinds := []string{"parent", "prereq", "related", "source", "target", "removed source", "removed target", "invalid"}

	rapid.Check(t, func(rt *rapid.T) {
		resetSeededTables(rt, pool)
		iteration++

		c := drawCatalogue(rt)
		good := writeCatalogue(rt, filepath.Join(base, fmt.Sprintf("good%d", iteration)), c)
		checkGenerated(rt, good)
		if _, err := Run(context.Background(), pool, good); err != nil {
			rt.Fatalf("seed valid catalogue: %v", err)
		}
		before := snapshotDB(rt, pool)

		kind := rapid.SampledFrom(kinds).Draw(rt, "kind")
		victim := rapid.IntRange(0, len(c.Concepts)-1).Draw(rt, "victim")
		k := c.Concepts[victim]
		badDir := filepath.Join(base, fmt.Sprintf("bad%d", iteration))

		var (
			opts    Options
			missing string // code the error must name; "" for a validation failure
			concept string // concept code the error must name
		)
		const ghostConcept = "prog.cat-a.ghost"

		switch kind {
		case "parent", "prereq", "related", "invalid":
			opts = writeCatalogue(rt, badDir, c)
			concept = k.code()
			mutateConceptFile(rt, opts, k, func(m map[string]any) {
				switch kind {
				case "parent":
					m["parent_id"] = ghostConcept
				case "prereq":
					m["prerequisites"] = append(anyList(m["prerequisites"]), ghostConcept)
				case "related":
					m["related_concepts"] = append(anyList(m["related_concepts"]), ghostConcept)
				default:
					m["unknown_field"] = 1
				}
			})
			if kind != "invalid" {
				missing = ghostConcept
			}

		default:
			var code string
			code, concept = breakConstruct(rt, c, victim, kind)
			missing = code
			opts = writeCatalogue(rt, badDir, c)
		}

		_, err := Run(context.Background(), pool, opts)
		if err == nil {
			rt.Fatalf("%s: Run succeeded, want an error", kind)
		}
		msg := err.Error()
		switch kind {
		case "source", "target", "removed source", "removed target":
			if !errors.Is(err, ErrUnresolved) {
				rt.Fatalf("%s: error does not wrap ErrUnresolved: %v", kind, err)
			}
			if !strings.Contains(msg, concept) {
				rt.Fatalf("%s: error does not name concept %s: %v", kind, concept, err)
			}
		default:
			// Validation error: it names the concept file by its slug.
			if !strings.Contains(msg, "/"+k.Slug+"/") && !strings.Contains(msg, k.code()) {
				rt.Fatalf("%s: error does not name concept %s: %v", kind, k.code(), err)
			}
		}
		if missing != "" && !strings.Contains(msg, missing) {
			rt.Fatalf("%s: error does not name %q: %v", kind, missing, err)
		}
		if diff := diffSnapshots(before, snapshotDB(rt, pool)); diff != "" {
			rt.Fatalf("%s: database changed after a failed run:\n%s", kind, diff)
		}

		// Unknown concept references: buildPlan returns ErrUnresolved.
		if kind == "parent" || kind == "prereq" || kind == "related" {
			checkPlanUnresolved(rt, good, k.code(), kind, ghostConcept)
		}
	})
}

// breakConstruct rewrites one comparison of concept victim to use a construct
// that the registry lacks, and returns the missing code and the code of the
// concept that buildPlan reports first (the lowest code among concepts that
// use the missing code).
func breakConstruct(t *rapid.T, c *genCatalogue, victim int, kind string) (code, concept string) {
	k := &c.Concepts[victim]
	// A fixed mapping in go>python makes sure both ends are set.
	k.HasComparison = true
	if k.Mappings == nil {
		k.Mappings = drawMappings(t, c)
	}
	src, tgt := "go", "python"
	m := genMapping{Source: c.Constructs[src][0].Code, Target: c.Constructs[tgt][0].Code, Scores: [7]int{5, 5, 5, 5, 5, 5, 5}}
	k.Mappings[pairKey(src, tgt)] = []genMapping{m}

	switch kind {
	case "source":
		code = "go.ghost"
		m.Source = code
	case "target":
		code = "python.ghost"
		m.Target = code
	case "removed source":
		code = m.Source
		c.Constructs[src] = removeConstruct(c.Constructs[src], code)
	case "removed target":
		code = m.Target
		c.Constructs[tgt] = removeConstruct(c.Constructs[tgt], code)
	}
	k.Mappings[pairKey(src, tgt)] = []genMapping{m}
	if len(c.Constructs[src]) == 0 {
		c.addConstruct(src)
	}
	if len(c.Constructs[tgt]) == 0 {
		c.addConstruct(tgt)
	}

	for _, o := range c.Concepts {
		if !usesCode(o, code) {
			continue
		}
		if concept == "" || o.code() < concept {
			concept = o.code()
		}
	}
	return code, concept
}

func removeConstruct(list []genConstruct, code string) []genConstruct {
	return slices.DeleteFunc(slices.Clone(list), func(x genConstruct) bool { return x.Code == code })
}

func usesCode(k genConcept, code string) bool {
	for _, list := range k.Mappings {
		for _, m := range list {
			if m.Source == code || m.Target == code {
				return true
			}
		}
	}
	return false
}

// mutateConceptFile reads the concept.json of k under opts, applies edit to
// its generic JSON form and writes it back.
func mutateConceptFile(t propT, opts Options, k genConcept, edit func(map[string]any)) {
	t.Helper()
	path := filepath.Join(opts.Root, k.Level, k.Slug, "concept.json")
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read %s: %v", path, err)
	}
	var m map[string]any
	if err := json.Unmarshal(data, &m); err != nil {
		t.Fatalf("parse %s: %v", path, err)
	}
	edit(m)
	out, err := json.MarshalIndent(m, "", "  ")
	if err != nil {
		t.Fatalf("marshal %s: %v", path, err)
	}
	if err := os.WriteFile(path, out, 0o644); err != nil {
		t.Fatalf("write %s: %v", path, err)
	}
}

func anyList(v any) []any {
	l, _ := v.([]any)
	return slices.Clone(l)
}

// checkPlanUnresolved loads the valid catalogue in opts, adds an unknown
// reference of the given kind to the concept with the given code, and expects
// buildPlan to return ErrUnresolved naming both.
func checkPlanUnresolved(t propT, opts Options, conceptCode, kind, ghost string) {
	t.Helper()
	src, err := loadCatalogue(opts)
	if err != nil {
		t.Fatalf("load valid catalogue: %v", err)
	}
	for i := range src.entries {
		c := &src.entries[i].Concept
		if c.ID != conceptCode {
			continue
		}
		switch kind {
		case "parent":
			g := ghost
			c.ParentID = &g
		case "prereq":
			c.Prerequisites = append(slices.Clone(c.Prerequisites), ghost)
		default:
			c.RelatedConcepts = append(slices.Clone(c.RelatedConcepts), ghost)
		}
	}
	_, err = buildPlan(src)
	if !errors.Is(err, ErrUnresolved) {
		t.Fatalf("%s: buildPlan error = %v, want ErrUnresolved", kind, err)
	}
	if !strings.Contains(err.Error(), conceptCode) || !strings.Contains(err.Error(), ghost) {
		t.Fatalf("%s: buildPlan error does not name %s and %s: %v", kind, conceptCode, ghost, err)
	}
}

// diffSnapshots returns "" when a and b are equal, otherwise the tables that differ.
func diffSnapshots(a, b dbSnapshot) string {
	var sb strings.Builder
	for _, table := range seededTables {
		if !slices.Equal(a[table], b[table]) {
			fmt.Fprintf(&sb, "  table %s:\n    before %q\n    after  %q\n", table, a[table], b[table])
		}
	}
	return sb.String()
}
