package seeds

import (
	"context"
	"fmt"
	"path/filepath"
	"slices"
	"testing"

	"github.com/edwindijas/go-beyond-your-stack/apps/server/catalogue"
	"github.com/edwindijas/go-beyond-your-stack/apps/server/features/concepts/db"
	"github.com/jackc/pgx/v5/pgxpool"
	"pgregory.net/rapid"
)

// permute reorders s in place with a Fisher-Yates shuffle driven by rapid
// draws, so a failing order shrinks.
func permute[T any](t *rapid.T, s []T, label string) {
	for i := len(s) - 1; i > 0; i-- {
		j := rapid.IntRange(0, i).Draw(t, fmt.Sprintf("%s swap %d", label, i))
		s[i], s[j] = s[j], s[i]
	}
}

// depthOf returns the number of ancestors of code in the plan.
func depthOf(parents map[string]*string, code string) int {
	d := 0
	for p := parents[code]; p != nil && d <= len(parents); p = parents[*p] {
		d++
	}
	return d
}

// permuteSource returns a copy of src with entries, registry lists and
// comparison mapping lists reordered.
func permuteSource(t *rapid.T, src *source) *source {
	out := &source{
		entries:     slices.Clone(src.entries),
		languages:   slices.Clone(src.languages),
		registry:    catalogue.Registry{},
		comparisons: make(map[string]catalogue.Comparison, len(src.comparisons)),
	}
	permute(t, out.entries, "entries")
	permute(t, out.languages, "languages")
	for lang, list := range src.registry {
		l := slices.Clone(list)
		permute(t, l, "registry "+lang)
		out.registry[lang] = l
	}
	for id, cmp := range src.comparisons {
		nc := catalogue.Comparison{}
		for s, targets := range cmp {
			nc[s] = map[string][]catalogue.Mapping{}
			for tg, list := range targets {
				l := slices.Clone(list)
				permute(t, l, "mappings "+id+s+tg)
				nc[s][tg] = l
			}
		}
		out.comparisons[id] = nc
	}
	return out
}

// permutePlan reorders every plan slice. In "children first" mode the concepts
// are ordered so that every child precedes its parent.
func permutePlan(t *rapid.T, p *plan) {
	permute(t, p.constructs, "constructs")
	permute(t, p.concepts, "concepts")
	permute(t, p.tags, "tags")
	permute(t, p.objectives, "objectives")
	permute(t, p.prereqs, "prereqs")
	permute(t, p.related, "related")
	permute(t, p.conceptTag, "conceptTag")
	permute(t, p.mappings, "mappings")

	if rapid.Bool().Draw(t, "children first") {
		parents := make(map[string]*string, len(p.concepts))
		for _, c := range p.concepts {
			parents[c.code] = c.parentCode
		}
		slices.SortStableFunc(p.concepts, func(a, b conceptRow) int {
			return depthOf(parents, b.code) - depthOf(parents, a.code)
		})
	}
}

// applyPermuted plans src and applies it in one transaction.
func applyPermuted(t *rapid.T, pool *pgxpool.Pool, src *source) {
	t.Helper()
	p, err := buildPlan(permuteSource(t, src))
	if err != nil {
		t.Fatalf("plan: %v", err)
	}
	permutePlan(t, p)

	ctx := context.Background()
	tx, err := pool.Begin(ctx)
	if err != nil {
		t.Fatalf("begin: %v", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()
	if _, err := apply(ctx, db.New(tx), p); err != nil {
		t.Fatalf("apply permuted: %v", err)
	}
	if err := tx.Commit(ctx); err != nil {
		t.Fatalf("commit: %v", err)
	}
}

// Property 4: Input order does not matter.
//
// For any valid catalogue, applying its concepts, tags, relations and mappings
// in a permuted order (including children before their parents) gives the same
// code-based snapshot as seeding the unpermuted catalogue.
//
// **Validates: Requirements 2.5**
func TestPropSeedOrderIndependent(t *testing.T) {
	pool := newTestPool(t)
	base := t.TempDir()
	iteration := 0

	rapid.Check(t, func(rt *rapid.T) {
		iteration++
		dir := filepath.Join(base, fmt.Sprintf("it%d", iteration))
		c := drawCatalogue(rt)
		opts := writeCatalogue(rt, dir, c)
		checkGenerated(rt, opts)

		resetSeededTables(rt, pool)
		if _, err := Run(context.Background(), pool, opts); err != nil {
			rt.Fatalf("baseline run: %v", err)
		}
		want := snapshot(rt, pool)
		if d := diffViews(want, expected(c)); d != "" {
			rt.Fatalf("baseline differs from catalogue:\n%s", d)
		}

		src, err := loadCatalogue(opts)
		if err != nil {
			rt.Fatalf("load: %v", err)
		}
		resetSeededTables(rt, pool)
		applyPermuted(rt, pool, src)
		if d := diffViews(snapshot(rt, pool), want); d != "" {
			rt.Fatalf("permuted input gave a different database:\n%s", d)
		}
	})
}
