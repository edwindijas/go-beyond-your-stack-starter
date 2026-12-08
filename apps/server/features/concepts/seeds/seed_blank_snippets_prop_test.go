package seeds

import (
	"context"
	"errors"
	"fmt"
	"path/filepath"
	"strings"
	"testing"

	"github.com/edwindijas/go-beyond-your-stack/apps/server/catalogue"
	"pgregory.net/rapid"
)

// Property 12: Blank snippet fields are rejected.
//
// For any snippet entry whose code or description is empty or whitespace, Run
// returns an error that names the concept and writes nothing: a snapshot of
// every seeded table is identical before and after the failed run.
//
// **Validates: Requirements 1.4**
func TestPropBlankSnippetFieldsRejected(t *testing.T) {
	pool := newTestPool(t)
	samples := loadSnippetSamples(t)
	base := t.TempDir()
	iteration := 0

	rapid.Check(t, func(rt *rapid.T) {
		resetSeededTables(rt, pool)
		iteration++

		c := drawCatalogue(rt)
		byConcept := make(map[string]catalogue.Snippets, len(c.Concepts))
		for _, k := range c.Concepts {
			byConcept[k.code()] = drawSnippets(rt, samples)
		}

		// Seed a valid catalogue first, so "writes nothing" also covers
		// updates and stale-row deletes.
		good := writeCatalogue(rt, filepath.Join(base, fmt.Sprintf("good%d", iteration)), c)
		writeSnippets(rt, good, c, byConcept)
		checkGenerated(rt, good)
		if _, err := Run(context.Background(), pool, good); err != nil {
			rt.Fatalf("seed valid catalogue: %v", err)
		}
		before := snapshotDB(rt, pool)

		// Blank one field of one snippet. Force the victim concept to hold
		// an entry for the chosen language.
		victim := c.Concepts[rapid.IntRange(0, len(c.Concepts)-1).Draw(rt, "victim")]
		lang := rapid.SampledFrom(genLangs).Draw(rt, "language")
		field := rapid.SampledFrom([]string{"code", "description", "both"}).Draw(rt, "field")
		blank := rapid.StringOfN(rapid.SampledFrom([]rune{' ', '\t', '\n', '\r'}), 0, 6, -1).Draw(rt, "blank")

		sn := catalogue.Snippets{}
		for l, s := range byConcept[victim.code()] {
			sn[l] = s
		}
		s, ok := sn[lang]
		if !ok {
			sm := rapid.SampledFrom(samples).Draw(rt, "sample")
			s = catalogue.Snippet{Language: lang, Code: sm.Code, Description: sm.Description}
		}
		if field == "code" || field == "both" {
			s.Code = blank
		}
		if field == "description" || field == "both" {
			s.Description = blank
		}
		sn[lang] = s

		bad := make(map[string]catalogue.Snippets, len(byConcept))
		for code, v := range byConcept {
			bad[code] = v
		}
		bad[victim.code()] = sn

		badOpts := writeCatalogue(rt, filepath.Join(base, fmt.Sprintf("bad%d", iteration)), c)
		writeSnippets(rt, badOpts, c, bad)

		_, err := Run(context.Background(), pool, badOpts)
		if err == nil {
			rt.Fatalf("%s blank %q: Run succeeded, want an error", field, blank)
		}
		if !errors.Is(err, ErrBlankSnippet) {
			rt.Fatalf("error does not wrap ErrBlankSnippet: %v", err)
		}
		if !strings.Contains(err.Error(), victim.code()) {
			rt.Fatalf("error does not name concept %s: %v", victim.code(), err)
		}
		if diff := diffSnapshots(before, snapshotDB(rt, pool)); diff != "" {
			rt.Fatalf("database changed after a failed run:\n%s", diff)
		}
	})
}
