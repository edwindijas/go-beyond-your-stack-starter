package catalogue

import (
	"bytes"
	"encoding/json"
	"strings"
	"testing"
)

// Requirements: 1.6, 7.4, 8.1, 8.4

// normMessy is a deliberately badly formatted document with unrounded scores,
// a drifted overall_similarity, an Empty_Mapping with stale values, a null
// source, and keys out of order.
const normMessy = `{"typescript":{"python":[
{"relationship":"similar","target":"py.list","source":"ts.array","overall_similarity":0.11,
 "learning_action":"adapt","relationship_note":"authored note",
 "scores":{"runtime":0.5,"type_system":0.504,"memory":0.8,"behaviour":0.9,"semantics":0.8,"syntax":0.7,"purpose":0.9}},
{"source":"ts.symbol","target":null,"scores":{"purpose":0.3,"syntax":0.2,"semantics":0.1,"behaviour":0.1,"memory":0.1,"type_system":0.1,"runtime":0.1},
 "overall_similarity":0.5,"relationship":"partial","learning_action":"adapt"},
{"source":null,"target":"py.decorator","scores":{"purpose":0.4,"syntax":0.4,"semantics":0.4,"behaviour":0.4,"memory":0.4,"type_system":0.4,"runtime":0.4},
 "overall_similarity":0.4,"relationship":"partial","learning_action":"review"}
]},"go":{"python":[]}}`

func TestNormaliseComparisonRewritesDriftedFile(t *testing.T) {
	in := []byte(normMessy)
	orig := append([]byte(nil), in...)

	out, err := NormaliseComparison(in)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if bytes.Equal(in, out) {
		t.Fatal("expected drifted input to be rewritten")
	}
	if !bytes.Equal(in, orig) {
		t.Fatal("input slice was modified")
	}
	if !bytes.HasSuffix(out, []byte("}\n")) || bytes.HasSuffix(out, []byte("\n\n")) {
		t.Fatalf("want exactly one trailing newline, got %q", out[len(out)-3:])
	}

	s := string(out)
	// Sorted language keys: "go" before "typescript".
	if strings.Index(s, `"go"`) > strings.Index(s, `"typescript"`) {
		t.Error("language keys not sorted")
	}
	// Two-space indentation.
	if !strings.Contains(s, "\n  \"go\": {") {
		t.Errorf("expected two-space indentation, got:\n%s", s)
	}
	// Schema field order within a mapping.
	order := []string{`"source"`, `"target"`, `"scores"`, `"overall_similarity"`, `"relationship"`, `"learning_action"`, `"relationship_note"`}
	last := strings.Index(s, `"source": "ts.array"`)
	for _, k := range order {
		i := strings.Index(s[last:], k)
		if i < 0 {
			t.Fatalf("field %s missing after position %d", k, last)
		}
		last += i
	}
	// Score field order.
	scoreOrder := []string{`"purpose"`, `"syntax"`, `"semantics"`, `"behaviour"`, `"memory"`, `"type_system"`, `"runtime"`}
	last = strings.Index(s, `"scores"`)
	for _, k := range scoreOrder {
		i := strings.Index(s[last:], k)
		if i < 0 {
			t.Fatalf("score field %s out of order", k)
		}
		last += i
	}

	got := decodeNorm(t, out)
	m := got["typescript"]["python"]
	if len(m) != 3 {
		t.Fatalf("want 3 mappings, got %d", len(m))
	}

	// Scores rounded, overall recomputed, authored fields kept.
	if m[0].Scores.TypeSystem != 0.5 {
		t.Errorf("type_system = %v, want 0.5", m[0].Scores.TypeSystem)
	}
	if want := Overall(m[0].Scores); m[0].Overall != want || want == 0.11 {
		t.Errorf("overall = %v, want recomputed %v", m[0].Overall, want)
	}
	if m[0].Relationship != RelSimilar || m[0].LearningAction != ActionAdapt || m[0].RelationshipNote != "authored note" {
		t.Errorf("authored fields changed: %+v", m[0])
	}

	// Empty_Mapping forced to fixed values.
	if m[1].Target != nil || m[1].Scores != (Scores{}) || m[1].Overall != 0 ||
		m[1].Relationship != RelNone || m[1].LearningAction != ActionNew {
		t.Errorf("empty mapping not forced: %+v", m[1])
	}

	// Null source preserved.
	if !strings.Contains(s, `"source": null`) {
		t.Errorf("null source not preserved:\n%s", s)
	}
	if m[2].Target == nil || *m[2].Target != "py.decorator" {
		t.Errorf("third mapping target changed: %+v", m[2])
	}
}

func TestNormaliseComparisonIdempotent(t *testing.T) {
	once, err := NormaliseComparison([]byte(normMessy))
	if err != nil {
		t.Fatal(err)
	}
	twice, err := NormaliseComparison(once)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(once, twice) {
		t.Errorf("not idempotent:\n--- once\n%s\n--- twice\n%s", once, twice)
	}
}

func TestNormaliseComparisonNormalisedFileUnchanged(t *testing.T) {
	norm, err := NormaliseComparison([]byte(normMessy))
	if err != nil {
		t.Fatal(err)
	}
	again, err := NormaliseComparison(append([]byte(nil), norm...))
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(norm, again) {
		t.Error("already-normalised file was not returned byte-identical")
	}
}

func TestNormaliseComparisonEmptyObject(t *testing.T) {
	out, err := NormaliseComparison([]byte("{}"))
	if err != nil {
		t.Fatal(err)
	}
	if string(out) != "{}\n" {
		t.Errorf("got %q", out)
	}
}

func TestNormaliseComparisonRejectsBadInput(t *testing.T) {
	valid := `{"a":{"b":[]}}`
	mapping := func(extra string) string {
		return `{"a":{"b":[{"source":"x","target":"y","scores":{"purpose":1,"syntax":1,"semantics":1,"behaviour":1,"memory":1,"type_system":1,"runtime":1},"overall_similarity":1,"relationship":"equivalent","learning_action":"ignore"` + extra + `}]}}`
	}
	cases := map[string]string{
		"empty":            ``,
		"truncated":        `{"a":`,
		"not json":         `hello`,
		"trailing garbage": valid + ` x`,
		"trailing value":   valid + ` {}`,
		"array top level":  `[]`,
		"string top level": `"x"`,
		"null top level":   `null`,
		"unknown field":    mapping(`,"bogus":1`),
		"wrong score type": strings.Replace(mapping(``), `"purpose":1`, `"purpose":"high"`, 1),
	}
	for name, in := range cases {
		t.Run(name, func(t *testing.T) {
			orig := []byte(in)
			cp := append([]byte(nil), orig...)
			out, err := NormaliseComparison(cp)
			if err == nil {
				t.Fatalf("expected error, got output %q", out)
			}
			if out != nil {
				t.Errorf("expected nil output on error, got %q", out)
			}
			if !bytes.Equal(cp, orig) {
				t.Error("input modified")
			}
		})
	}
	if _, err := NormaliseComparison([]byte(mapping(``))); err != nil {
		t.Fatalf("control document rejected: %v", err)
	}
}

// decodeNorm decodes normalised output into the public Comparison type. A
// null source decodes to the empty string, which is fine for these checks.
func decodeNorm(t *testing.T, b []byte) Comparison {
	t.Helper()
	var c Comparison
	if err := json.Unmarshal(b, &c); err != nil {
		t.Fatalf("output is not valid comparison JSON: %v", err)
	}
	return c
}
