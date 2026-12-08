package seeds

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"sort"
	"strconv"
	"strings"
	"testing"
	"unicode"

	"github.com/edwindijas/go-beyond-your-stack/apps/server/catalogue"
	"github.com/jackc/pgx/v5/pgxpool"
	"pgregory.net/rapid"
)

// snippetSample is one entry of testdata/snippet_samples.json.
type snippetSample struct {
	Code        string `json:"code"`
	Description string `json:"description"`
}

// loadSnippetSamples reads the fixed code samples used beside generated text.
func loadSnippetSamples(t *testing.T) []snippetSample {
	t.Helper()
	data, err := os.ReadFile(filepath.Join("testdata", "snippet_samples.json"))
	if err != nil {
		t.Fatalf("read snippet samples: %v", err)
	}
	var out []snippetSample
	if err := json.Unmarshal(data, &out); err != nil {
		t.Fatalf("parse snippet samples: %v", err)
	}
	if len(out) == 0 {
		t.Fatal("snippet samples are empty")
	}
	return out
}

// genText draws a non-blank text with letters, digits, punctuation, spaces and
// newlines. It never holds a NUL byte, which PostgreSQL text cannot store.
func genText(t *rapid.T, label string) string {
	body := rapid.StringOfN(
		rapid.RuneFrom([]rune{' ', '\n', '\t', '|', '"', '\\'}, unicode.Letter, unicode.Digit, unicode.Punct),
		0, 40, -1,
	).Draw(t, label+" body")
	head := rapid.StringOfN(rapid.RuneFrom(nil, unicode.Letter, unicode.Digit), 1, 1, -1).Draw(t, label+" head")
	return head + body
}

// drawSnippets draws a snippets.json content for one concept: a random subset
// of the generated languages, each with a sample or generated code and text.
func drawSnippets(t *rapid.T, samples []snippetSample) catalogue.Snippets {
	out := catalogue.Snippets{}
	for _, lang := range genLangs {
		if !rapid.Bool().Draw(t, "has snippet "+lang) {
			continue
		}
		s := catalogue.Snippet{Language: lang}
		if rapid.Bool().Draw(t, "use sample "+lang) {
			sm := rapid.SampledFrom(samples).Draw(t, "sample "+lang)
			s.Code, s.Description = sm.Code, sm.Description
		} else {
			s.Code, s.Description = genText(t, "code "+lang), genText(t, "description "+lang)
		}
		out[lang] = s
	}
	return out
}

// writeSnippets writes one snippets.json beside each concept.json of the
// catalogue under opts.Root. Concepts with no snippets get no file.
func writeSnippets(t propT, opts Options, c *genCatalogue, byConcept map[string]catalogue.Snippets) {
	t.Helper()
	for _, k := range c.Concepts {
		sn := byConcept[k.code()]
		if len(sn) == 0 {
			continue
		}
		data, err := json.MarshalIndent(sn, "", "  ")
		if err != nil {
			t.Fatalf("marshal snippets of %s: %v", k.code(), err)
		}
		path := filepath.Join(opts.Root, k.Level, k.Slug, catalogue.SnippetsFileName)
		if err := os.WriteFile(path, data, 0o644); err != nil {
			t.Fatalf("write %s: %v", path, err)
		}
	}
}

// expectedSnippetRows returns one quoted line per (concept, language) entry.
func expectedSnippetRows(byConcept map[string]catalogue.Snippets) []string {
	rows := []string{}
	for code, sn := range byConcept {
		for lang, s := range sn {
			rows = append(rows, snippetLine(code, lang, s.Code, s.Description))
		}
	}
	sort.Strings(rows)
	return rows
}

func snippetLine(concept, lang, code, description string) string {
	return strings.Join([]string{
		strconv.Quote(concept), strconv.Quote(lang), strconv.Quote(code), strconv.Quote(description),
	}, " ")
}

// storedSnippetRows reads concept_snippets joined back to concept codes.
func storedSnippetRows(t propT, pool *pgxpool.Pool) []string {
	t.Helper()
	rows, err := pool.Query(context.Background(), `
		SELECT c.code, s.language, s.code, s.description
		FROM concept_snippets s JOIN programming_concepts c ON c.id = s.concept_id`)
	if err != nil {
		t.Fatalf("query snippets: %v", err)
	}
	defer rows.Close()
	out := []string{}
	for rows.Next() {
		var concept, lang, code, description string
		if err := rows.Scan(&concept, &lang, &code, &description); err != nil {
			t.Fatalf("scan snippets: %v", err)
		}
		out = append(out, snippetLine(concept, lang, code, description))
	}
	if err := rows.Err(); err != nil {
		t.Fatalf("snippet rows: %v", err)
	}
	sort.Strings(out)
	return out
}

// Property 11: Snippet seeding is idempotent and complete.
//
// For any valid set of snippets.json files, after one seeding run the table
// holds exactly one row per concept and language entry with the file's code
// and description, and a second run changes nothing: no insert, update or
// delete is reported, and the table content, including ids and updated_at,
// stays identical.
//
// **Validates: Requirements 1.2, 1.3**
func TestPropSnippetSeedingIdempotentAndComplete(t *testing.T) {
	pool := newTestPool(t)
	samples := loadSnippetSamples(t)
	base := t.TempDir()
	iteration := 0

	rapid.Check(t, func(rt *rapid.T) {
		resetSeededTables(rt, pool)
		iteration++
		dir := filepath.Join(base, fmt.Sprintf("it%d", iteration))

		c := drawCatalogue(rt)
		opts := writeCatalogue(rt, dir, c)
		byConcept := make(map[string]catalogue.Snippets, len(c.Concepts))
		for _, k := range c.Concepts {
			byConcept[k.code()] = drawSnippets(rt, samples)
		}
		writeSnippets(rt, opts, c, byConcept)
		checkGenerated(rt, opts)

		want := expectedSnippetRows(byConcept)

		res, err := Run(context.Background(), pool, opts)
		if err != nil {
			rt.Fatalf("first run: %v", err)
		}
		if got := res.Tables[tableSnippets].Inserted; got != len(want) {
			rt.Fatalf("first run inserted %d snippets, want %d", got, len(want))
		}
		if got := storedSnippetRows(rt, pool); !reflect.DeepEqual(got, want) {
			rt.Fatalf("snippets after first run:\n got  %q\n want %q", got, want)
		}
		first := queryStrings(rt, pool, `SELECT x::text FROM concept_snippets x ORDER BY 1`)

		res, err = Run(context.Background(), pool, opts)
		if err != nil {
			rt.Fatalf("second run: %v", err)
		}
		if tr := res.Tables[tableSnippets]; tr != (TableResult{}) {
			rt.Fatalf("second run reported snippet changes: %+v", tr)
		}
		second := queryStrings(rt, pool, `SELECT x::text FROM concept_snippets x ORDER BY 1`)
		if !reflect.DeepEqual(first, second) {
			rt.Fatalf("concept_snippets changed on re-run:\n first  %q\n second %q", first, second)
		}
	})
}
