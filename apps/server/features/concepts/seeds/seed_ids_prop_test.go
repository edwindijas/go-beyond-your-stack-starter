package seeds

import (
	"context"
	"fmt"
	"path/filepath"
	"sort"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"
	"pgregory.net/rapid"
)

// idSnapshot maps "<table>|<natural key>" to the numeric IDs of the row, as
// text. Entity rows hold their own ID. Rows that reference other rows (parent
// links, relations, concept tags, objectives, mappings) hold the IDs of the
// rows they point to, so a stable value means the reference is unchanged.
type idSnapshot map[string]string

// idQueries return (natural key, ids) for each seeded table. The text is
// constant; no input is interpolated.
var idQueries = map[string]string{
	tableConstructs: `SELECT code, id::text FROM constructs`,
	tableConcepts:   `SELECT code, id::text FROM programming_concepts`,
	tableTags:       `SELECT name, id::text FROM tags`,
	tableConcepts + ".parent": `SELECT c.code || '>' || p.code, c.id::text || ',' || p.id::text
		FROM programming_concepts c JOIN programming_concepts p ON p.id = c.parent_id`,
	tableObjectives: `SELECT c.code || '|' || o.position::text, o.id::text || ',' || o.concept_id::text
		FROM concept_learning_objectives o JOIN programming_concepts c ON c.id = o.concept_id`,
	tablePrereqs: `SELECT c.code || '>' || p.code, r.concept_id::text || ',' || r.prerequisite_concept_id::text
		FROM concept_prerequisites r
		JOIN programming_concepts c ON c.id = r.concept_id
		JOIN programming_concepts p ON p.id = r.prerequisite_concept_id`,
	tableRelated: `SELECT c.code || '>' || p.code, r.concept_id::text || ',' || r.related_concept_id::text
		FROM concept_related_concepts r
		JOIN programming_concepts c ON c.id = r.concept_id
		JOIN programming_concepts p ON p.id = r.related_concept_id`,
	tableConceptTags: `SELECT c.code || '>' || g.name, ct.concept_id::text || ',' || ct.tag_id::text
		FROM concept_tags ct
		JOIN programming_concepts c ON c.id = ct.concept_id
		JOIN tags g ON g.id = ct.tag_id`,
	tableMappings: `SELECT c.code || '|' || m.source_language || '|' || m.target_language
		|| '|' || COALESCE(s.code, '-') || '|' || COALESCE(g.code, '-'),
		m.id::text || ',' || m.skill_id::text || ',' || COALESCE(m.source_construct_id::text, '-')
		|| ',' || COALESCE(m.target_construct_id::text, '-')
		FROM skill_similarity_mappings m
		JOIN programming_concepts c ON c.id = m.skill_id
		LEFT JOIN constructs s ON s.id = m.source_construct_id
		LEFT JOIN constructs g ON g.id = m.target_construct_id`,
}

// snapshotIDs reads every seeded table keyed by natural key.
func snapshotIDs(t propT, pool *pgxpool.Pool) idSnapshot {
	t.Helper()
	snap := idSnapshot{}
	for table, query := range idQueries {
		rows, err := pool.Query(context.Background(), query)
		if err != nil {
			t.Fatalf("id snapshot %s: %v", table, err)
		}
		for rows.Next() {
			var key, ids string
			if err := rows.Scan(&key, &ids); err != nil {
				rows.Close()
				t.Fatalf("id snapshot %s: scan: %v", table, err)
			}
			snap[table+"|"+key] = ids
		}
		rows.Close()
		if err := rows.Err(); err != nil {
			t.Fatalf("id snapshot %s: %v", table, err)
		}
	}
	return snap
}

// Property 3: IDs of unchanged natural keys are stable.
//
// For any valid catalogue and any edit, every row whose natural key exists
// both before and after the edit keeps its numeric ID, and every row that
// references it still points to the same row. This holds for concepts,
// constructs, tags, objectives, relations and mappings.
//
// **Validates: Requirements 4.2, 5.2, 6.2, 7.6, 8.3, 2.2**
func TestPropSeedIDsStable(t *testing.T) {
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
		before := snapshotIDs(rt, pool)

		for n := rapid.IntRange(1, 3).Draw(rt, "edits"); n > 0; n-- {
			applyEdit(rt, c)
		}
		opts = writeCatalogue(rt, dir, c)
		checkGenerated(rt, opts)
		if _, err := Run(context.Background(), pool, opts); err != nil {
			rt.Fatalf("second run: %v", err)
		}
		after := snapshotIDs(rt, pool)

		var bad []string
		for key, was := range before {
			if now, ok := after[key]; ok && now != was {
				bad = append(bad, fmt.Sprintf("%s: ids %s before, %s after", key, was, now))
			}
		}
		if len(bad) > 0 {
			sort.Strings(bad)
			rt.Fatalf("IDs changed for unchanged natural keys:\n  %s", strings.Join(bad, "\n  "))
		}
	})
}
