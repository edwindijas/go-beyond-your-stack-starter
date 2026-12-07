package seeds

import (
	"context"
	"fmt"
	"path/filepath"
	"testing"

	"pgregory.net/rapid"
)

// Property 1: Database equals catalogue.
//
// For any valid catalogue reached by any sequence of edits, after the seeder
// runs on each version in turn, snapshot(db) equals expected(catalogue).
//
// **Validates: Requirements 2.1, 2.2, 2.3, 2.4, 3.1, 3.2, 3.4, 4.1, 4.3, 4.4, 5.1, 5.3, 5.4, 5.5, 6.1, 6.3, 7.1, 7.2, 7.3, 7.5, 7.7, 8.4, 8.5, 8.7**
func TestPropDatabaseEqualsCatalogue(t *testing.T) {
	pool := newTestPool(t)
	base := t.TempDir()
	iteration := 0

	rapid.Check(t, func(rt *rapid.T) {
		resetSeededTables(rt, pool)
		iteration++
		dir := filepath.Join(base, fmt.Sprintf("it%d", iteration))

		c := drawCatalogue(rt)
		versions := rapid.IntRange(1, 4).Draw(rt, "versions")
		for v := 1; v <= versions; v++ {
			opts := writeCatalogue(rt, dir, c)
			checkGenerated(rt, opts)

			if _, err := Run(context.Background(), pool, opts); err != nil {
				rt.Fatalf("version %d: seed: %v", v, err)
			}
			if diff := diffViews(snapshot(rt, pool), expected(c)); diff != "" {
				rt.Fatalf("version %d: database differs from catalogue:\n%s", v, diff)
			}
			if v < versions {
				applyEdit(rt, c)
			}
		}
	})
}
