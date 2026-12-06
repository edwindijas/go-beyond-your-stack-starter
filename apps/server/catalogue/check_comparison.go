package catalogue

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math"
	"sort"
	"strings"
)

// overallTolerance is the allowed difference between a stated
// overall_similarity and the Weighting_Formula result.
const overallTolerance = 0.005

// CheckComparison checks one concept's decoded comparison.json against the
// tutor language list and the construct registry. Every problem found is
// returned; the check never stops at the first. conceptID names the owning
// concept in messages.
func CheckComparison(path, conceptID string, raw Comparison, langs []Language, reg Registry) []Issue {
	var issues []Issue
	add := func(sev Severity, format string, args ...any) {
		msg := fmt.Sprintf(format, args...)
		if conceptID != "" {
			msg = conceptID + ": " + msg
		}
		issues = append(issues, Issue{Path: path, Message: msg, Severity: sev})
	}

	known := make(map[string]bool, len(langs))
	for _, l := range langs {
		known[l.Key] = true
	}

	// Source keys: no unknown keys, every tutor language present.
	for _, src := range sortedKeys(raw) {
		if !known[src] {
			add(SeverityError, "source language %q is not a tutor language", src)
		}
	}
	for _, l := range langs {
		targets, ok := raw[l.Key]
		if !ok {
			add(SeverityError, "missing source language %q", l.Key)
			continue
		}
		for _, tgt := range sortedKeys(targets) {
			switch {
			case tgt == l.Key:
				add(SeverityError, "source %q maps to itself", l.Key)
			case !known[tgt]:
				add(SeverityError, "%s: target language %q is not a tutor language", l.Key, tgt)
			}
		}
		for _, o := range langs {
			if o.Key == l.Key {
				continue
			}
			if _, ok := targets[o.Key]; !ok {
				add(SeverityError, "%s: missing target language %q", l.Key, o.Key)
			}
		}
	}

	// Mappings. Unknown source keys are walked too so their mappings are checked.
	for _, src := range sortedKeys(raw) {
		for _, tgt := range sortedKeys(raw[src]) {
			ms := raw[src][tgt]
			where := src + " -> " + tgt
			if len(ms) == 0 {
				add(SeverityError, "%s: target array is empty", where)
				continue
			}
			checkMappings(where, src, tgt, ms, reg, add)
		}
	}
	return issues
}

func checkMappings(where, src, tgt string, ms []Mapping, reg Registry, add func(Severity, string, ...any)) {
	type pair struct {
		source, target string
		null           bool
	}
	seen := map[pair]bool{}
	empties, others := 0, 0
	for i, m := range ms {
		loc := fmt.Sprintf("%s[%d]", where, i)
		if m.Target == nil {
			empties++
		} else {
			others++
		}
		p := pair{source: m.Source, null: m.Target == nil}
		if m.Target != nil {
			p.target = *m.Target
		}
		if seen[p] {
			add(SeverityError, "%s: duplicate mapping (source %q, target %s)", loc, m.Source, targetText(m.Target))
		}
		seen[p] = true

		// Construct identifiers.
		if m.Source != "" {
			checkConstructID(loc, "source", m.Source, src, reg, add)
		}
		if m.Target != nil {
			checkConstructID(loc, "target", *m.Target, tgt, reg, add)
		}

		// Scores.
		scoresOK := true
		for _, d := range scoreDims(m.Scores) {
			if math.IsNaN(d.v) || math.IsInf(d.v, 0) || d.v < 0 || d.v > 1 {
				scoresOK = false
				add(SeverityError, "%s: score %q is %v, want a number from 0.0 to 1.0", loc, d.name, d.v)
			}
		}

		// Overall similarity.
		overallOK := !math.IsNaN(m.Overall) && !math.IsInf(m.Overall, 0) && m.Overall >= 0 && m.Overall <= 1
		if !overallOK {
			add(SeverityError, "%s: overall_similarity is %v, want a number from 0.0 to 1.0", loc, m.Overall)
		}
		if scoresOK && overallOK && math.Abs(Overall(m.Scores)-m.Overall) > overallTolerance+1e-9 {
			add(SeverityError, "%s: overall_similarity %v differs from the mean of the scores %v by more than %v",
				loc, m.Overall, Overall(m.Scores), overallTolerance)
		}

		// Relationship and learning action.
		relOK := validRelationship(m.Relationship)
		if !relOK {
			add(SeverityError, "%s: relationship %q is not one of equivalent, similar, partial, different, none", loc, m.Relationship)
		}
		actOK := validAction(m.LearningAction)
		if !actOK {
			add(SeverityError, "%s: learning_action %q is not one of ignore, adapt, adapt_and_fill_gaps, new, review", loc, m.LearningAction)
		}
		if relOK && actOK && !actionFollows(m.Relationship, m.LearningAction) {
			add(SeverityError, "%s: learning_action %q does not follow from relationship %q", loc, m.LearningAction, m.Relationship)
		}
		if relOK {
			isNone := m.Relationship == RelNone
			if isNone && m.Target != nil {
				add(SeverityError, "%s: relationship is none but target is %q, want null", loc, *m.Target)
			}
			if !isNone && m.Target == nil {
				add(SeverityError, "%s: target is null but relationship is %q, want none", loc, m.Relationship)
			}
			if isNone {
				if actOK && m.LearningAction != ActionNew {
					add(SeverityError, "%s: relationship is none but learning_action is %q, want new", loc, m.LearningAction)
				}
				if m.Overall != 0 {
					add(SeverityError, "%s: relationship is none but overall_similarity is %v, want 0.0", loc, m.Overall)
				}
			}
			if overallOK && strings.TrimSpace(m.RelationshipNote) == "" && m.Relationship != SuggestedRelationship(m.Overall) {
				add(SeverityWarning, "%s: relationship %q is outside the suggested range for overall_similarity %v and has no relationship_note",
					loc, m.Relationship, m.Overall)
			}
		}
	}
	if empties > 0 && others > 0 {
		add(SeverityError, "%s: an Empty_Mapping (null target) is mixed with other mappings", where)
	}
}

func checkConstructID(loc, field, id, lang string, reg Registry, add func(Severity, string, ...any)) {
	if !strings.HasPrefix(id, lang+".") {
		add(SeverityError, "%s: %s %q does not have the prefix %q", loc, field, id, lang+".")
	}
	if !reg.Has(id) {
		add(SeverityError, "%s: %s %q is not in the construct registry", loc, field, id)
	}
}

type scoreDim struct {
	name string
	v    float64
}

func scoreDims(s Scores) []scoreDim {
	return []scoreDim{
		{"purpose", s.Purpose}, {"syntax", s.Syntax}, {"semantics", s.Semantics},
		{"behaviour", s.Behaviour}, {"memory", s.Memory}, {"type_system", s.TypeSystem},
		{"runtime", s.Runtime},
	}
}

func validRelationship(r string) bool {
	switch r {
	case RelEquivalent, RelSimilar, RelPartial, RelDifferent, RelNone:
		return true
	}
	return false
}

func validAction(a string) bool {
	switch a {
	case ActionIgnore, ActionAdapt, ActionAdaptAndFill, ActionNew, ActionReview:
		return true
	}
	return false
}

// actionFollows applies requirements 9.6 and 9.7. A "different" mapping may
// be review or new, since shared purpose cannot be checked mechanically.
func actionFollows(rel, act string) bool {
	switch rel {
	case RelEquivalent:
		return act == ActionIgnore
	case RelSimilar:
		return act == ActionAdapt
	case RelPartial:
		return act == ActionAdaptAndFill
	case RelDifferent:
		return act == ActionReview || act == ActionNew
	case RelNone:
		return act == ActionNew
	}
	return false
}

func targetText(t *string) string {
	if t == nil {
		return "null"
	}
	return fmt.Sprintf("%q", *t)
}

func sortedKeys[V any](m map[string]V) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return keys
}

// CheckComparisonBytes decodes comparison.json content (rejecting unknown
// fields), reports decode problems as Issues, and otherwise delegates to
// CheckComparison.
func CheckComparisonBytes(path, conceptID string, data []byte, langs []Language, reg Registry) []Issue {
	var cmp Comparison
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&cmp); err != nil {
		return []Issue{{Path: path, Message: decodeMessage(err), Severity: SeverityError}}
	}
	if _, err := dec.Token(); !errors.Is(err, io.EOF) {
		return []Issue{{Path: path, Message: "invalid JSON: unexpected content after the top-level value", Severity: SeverityError}}
	}
	return CheckComparison(path, conceptID, cmp, langs, reg)
}

func decodeMessage(err error) string {
	var te *json.UnmarshalTypeError
	if errors.As(err, &te) && strings.Contains(te.Field, "scores.") {
		name := te.Field[strings.LastIndex(te.Field, ".")+1:]
		return fmt.Sprintf("score %q is a JSON %s, want a number from 0.0 to 1.0", name, te.Value)
	}
	return fmt.Sprintf("invalid JSON: %v", err)
}
