package seeds

import (
	"errors"
	"math/rand"
	"reflect"
	"strings"
	"testing"

	"github.com/edwindijas/go-beyond-your-stack/apps/server/catalogue"
)

func strPtr(s string) *string { return &s }

func planEntry(id string, mod func(*catalogue.Concept)) catalogue.Entry {
	c := catalogue.Concept{
		ID: id, Name: id, Slug: id[strings.LastIndex(id, ".")+1:],
		Level: "basic", Category: "core",
	}
	if mod != nil {
		mod(&c)
	}
	return catalogue.Entry{Path: id, Concept: c}
}

func planSource(entries ...catalogue.Entry) *source {
	return &source{
		entries: entries,
		registry: catalogue.Registry{
			"go":     {{ID: "go.a", Name: "A"}, {ID: "go.b", Name: "B"}},
			"python": {{ID: "py.a", Name: "PA"}},
		},
		comparisons: map[string]catalogue.Comparison{},
	}
}

func TestBuildPlanUnresolved(t *testing.T) {
	cmp := func(m catalogue.Mapping) map[string]catalogue.Comparison {
		return map[string]catalogue.Comparison{
			"prog.x": {"go": {"python": {m}}},
		}
	}
	tests := []struct {
		name string
		src  *source
		code string
	}{
		{
			name: "parent",
			src: planSource(planEntry("prog.x", func(c *catalogue.Concept) {
				c.ParentID = strPtr("prog.missing-parent")
			})),
			code: "prog.missing-parent",
		},
		{
			name: "prerequisite",
			src: planSource(planEntry("prog.x", func(c *catalogue.Concept) {
				c.Prerequisites = []string{"prog.missing-prereq"}
			})),
			code: "prog.missing-prereq",
		},
		{
			name: "related",
			src: planSource(planEntry("prog.x", func(c *catalogue.Concept) {
				c.RelatedConcepts = []string{"prog.missing-related"}
			})),
			code: "prog.missing-related",
		},
		{
			name: "source construct",
			src: func() *source {
				s := planSource(planEntry("prog.x", nil))
				s.comparisons = cmp(catalogue.Mapping{Source: "go.nope", Target: strPtr("py.a")})
				return s
			}(),
			code: "go.nope",
		},
		{
			name: "target construct",
			src: func() *source {
				s := planSource(planEntry("prog.x", nil))
				s.comparisons = cmp(catalogue.Mapping{Source: "go.a", Target: strPtr("py.nope")})
				return s
			}(),
			code: "py.nope",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			p, err := buildPlan(tt.src)
			if !errors.Is(err, ErrUnresolved) {
				t.Fatalf("err = %v, want ErrUnresolved", err)
			}
			if p != nil {
				t.Errorf("plan = %v, want nil", p)
			}
			msg := err.Error()
			if !strings.Contains(msg, "prog.x") || !strings.Contains(msg, tt.code) {
				t.Errorf("error %q should name concept prog.x and code %q", msg, tt.code)
			}
		})
	}
}

func TestBuildPlanEmptyMapping(t *testing.T) {
	s := planSource(planEntry("prog.x", nil))
	s.comparisons["prog.x"] = catalogue.Comparison{"go": {"python": {{
		Source:         "go.a",
		Target:         nil,
		Scores:         catalogue.Scores{Purpose: 0.9, Syntax: 0.5},
		Overall:        0.7,
		Relationship:   catalogue.RelSimilar,
		LearningAction: catalogue.ActionAdapt,
	}}}}

	p, err := buildPlan(s)
	if err != nil {
		t.Fatal(err)
	}
	if len(p.mappings) != 1 {
		t.Fatalf("mappings = %d, want 1", len(p.mappings))
	}
	m := p.mappings[0]
	if m.tgtCode != nil {
		t.Errorf("tgtCode = %q, want nil", *m.tgtCode)
	}
	if m.relationship != catalogue.RelNone || m.action != catalogue.ActionNew {
		t.Errorf("relationship/action = %q/%q, want none/new", m.relationship, m.action)
	}
	if m.scores != (catalogue.Scores{}) || m.overall != 0 {
		t.Errorf("scores = %+v overall = %v, want zero", m.scores, m.overall)
	}
	if m.srcCode == nil || *m.srcCode != "go.a" {
		t.Errorf("srcCode = %v, want go.a", m.srcCode)
	}
}

func TestBuildPlanNullSource(t *testing.T) {
	s := planSource(planEntry("prog.x", nil))
	s.comparisons["prog.x"] = catalogue.Comparison{"go": {"python": {{
		Source:         "",
		Target:         strPtr("py.a"),
		Relationship:   catalogue.RelPartial,
		LearningAction: catalogue.ActionAdaptAndFill,
		Overall:        0.4,
	}}}}

	p, err := buildPlan(s)
	if err != nil {
		t.Fatal(err)
	}
	if len(p.mappings) != 1 {
		t.Fatalf("mappings = %d, want 1", len(p.mappings))
	}
	m := p.mappings[0]
	if m.srcCode != nil {
		t.Errorf("srcCode = %q, want nil", *m.srcCode)
	}
	if m.tgtCode == nil || *m.tgtCode != "py.a" {
		t.Errorf("tgtCode = %v, want py.a", m.tgtCode)
	}
	if m.relationship != catalogue.RelPartial || m.overall != 0.4 {
		t.Errorf("mapping values changed: %+v", m)
	}
}

func TestBuildPlanDeterministicOrder(t *testing.T) {
	entries := []catalogue.Entry{
		planEntry("prog.a", func(c *catalogue.Concept) {
			c.Tags = []string{"zeta", "alpha", "zeta"}
			c.Prerequisites = []string{"prog.c", "prog.b"}
			c.RelatedConcepts = []string{"prog.e", "prog.d"}
			c.LearningObjectives = []string{"one", "two"}
		}),
		planEntry("prog.b", func(c *catalogue.Concept) { c.ParentID = strPtr("prog.a") }),
		planEntry("prog.c", func(c *catalogue.Concept) { c.Tags = []string{"mid"} }),
		planEntry("prog.d", nil),
		planEntry("prog.e", nil),
	}
	comparisons := map[string]catalogue.Comparison{
		"prog.a": {
			"python": {"go": {
				{Source: "py.a", Target: strPtr("go.b"), Relationship: catalogue.RelSimilar, LearningAction: catalogue.ActionAdapt},
				{Source: "py.a", Target: strPtr("go.a"), Relationship: catalogue.RelSimilar, LearningAction: catalogue.ActionAdapt},
				{Source: "", Target: strPtr("go.a"), Relationship: catalogue.RelPartial, LearningAction: catalogue.ActionAdaptAndFill},
			}},
			"go": {"python": {
				{Source: "go.b", Target: nil},
				{Source: "go.a", Target: strPtr("py.a"), Relationship: catalogue.RelEquivalent, LearningAction: catalogue.ActionIgnore},
			}},
		},
	}
	build := func(es []catalogue.Entry) *plan {
		s := planSource(es...)
		s.comparisons = comparisons
		p, err := buildPlan(s)
		if err != nil {
			t.Fatal(err)
		}
		return p
	}

	want := build(entries)
	rng := rand.New(rand.NewSource(1))
	for i := 0; i < 20; i++ {
		shuffled := append([]catalogue.Entry(nil), entries...)
		rng.Shuffle(len(shuffled), func(a, b int) { shuffled[a], shuffled[b] = shuffled[b], shuffled[a] })
		if got := build(shuffled); !reflect.DeepEqual(got, want) {
			t.Fatalf("plan differs for shuffled input %d", i)
		}
	}

	if got := want.tags; !reflect.DeepEqual(got, []string{"alpha", "mid", "zeta"}) {
		t.Errorf("tags = %v, want sorted and distinct", got)
	}
	for i := 1; i < len(want.concepts); i++ {
		if want.concepts[i-1].code >= want.concepts[i].code {
			t.Errorf("concepts not sorted: %v", want.concepts)
		}
	}
}
