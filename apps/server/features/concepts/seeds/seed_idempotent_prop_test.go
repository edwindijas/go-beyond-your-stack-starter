package seeds

import (
	"context"
	"fmt"
	"path/filepath"
	"reflect"
	"testing"

	"pgregory.net/rapid"
)

// Property 2: Re-running is idempotent.
//
// For any valid catalogue, running the seeder a second time on the same
// catalogue leaves a full table snapshot, including numeric IDs and updated_at
// values, identical to the snapshot after the first run, and reports no
// inserts, updates or deletes.
//
// **Validates: Requirements 8.1, 8.2**
func TestPropSeedIdempotent(t *testing.T) {
	pool := newTestPool(t)
	base := t.TempDir()
	iteration := 0

	rapid.Check(t, func(rt *rapid.T) {
		resetSeededTables(rt, pool)
		iteration++
		dir := filepath.Join(base, fmt.Sprintf("it%d", iteration))

		c := drawCatalogue(rt)
		opts := writeCatalogue(rt, dir, c)
		checkGenerated(rt, opts)

		if _, err := Run(context.Background(), pool, opts); err != nil {
			rt.Fatalf("first run: %v", err)
		}
		first := snapshotDB(rt, pool)

		res, err := Run(context.Background(), pool, opts)
		if err != nil {
			rt.Fatalf("second run: %v", err)
		}
		for table, r := range res.Tables {
			if r != (TableResult{}) {
				rt.Fatalf("second run reported changes in %s: %+v", table, r)
			}
		}

		second := snapshotDB(rt, pool)
		for _, table := range seededTables {
			if !reflect.DeepEqual(first[table], second[table]) {
				rt.Fatalf("table %s changed on re-run:\n first  %q\n second %q", table, first[table], second[table])
			}
		}
	})
}
