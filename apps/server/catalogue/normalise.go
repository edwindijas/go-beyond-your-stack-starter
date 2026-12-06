package catalogue

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math"
)

// normMapping mirrors Mapping but keeps Source nullable so a null source
// (Requirement 5.2) survives a round trip.
type normMapping struct {
	Source           *string `json:"source"`
	Target           *string `json:"target"`
	Scores           Scores  `json:"scores"`
	Overall          float64 `json:"overall_similarity"`
	Relationship     string  `json:"relationship"`
	LearningAction   string  `json:"learning_action"`
	RelationshipNote string  `json:"relationship_note,omitempty"`
}

func round2(v float64) float64 { return math.Round(v*100) / 100 }

// NormaliseComparison parses a comparison.json document and returns its
// canonical form: scores rounded to two decimals, overall_similarity
// recomputed with Overall, Empty_Mapping fields forced to their fixed
// values, and output as two-space-indented JSON with a trailing newline.
// Map keys are emitted sorted and struct fields in schema order.
// relationship, learning_action and relationship_note are left as authored.
// It returns an error for invalid JSON or fields outside the schema; the
// input is never modified.
func NormaliseComparison(in []byte) ([]byte, error) {
	dec := json.NewDecoder(bytes.NewReader(in))
	dec.DisallowUnknownFields()
	var doc map[string]map[string][]normMapping
	if err := dec.Decode(&doc); err != nil {
		return nil, fmt.Errorf("invalid comparison JSON: %w", err)
	}
	if _, err := dec.Token(); !errors.Is(err, io.EOF) {
		return nil, errors.New("invalid comparison JSON: unexpected data after top-level value")
	}
	if doc == nil {
		return nil, errors.New("invalid comparison JSON: top-level value must be an object")
	}

	for _, targets := range doc {
		for _, ms := range targets {
			for i := range ms {
				m := &ms[i]
				if m.Target == nil {
					m.Scores = Scores{}
					m.Overall = 0
					m.Relationship = RelNone
					m.LearningAction = ActionNew
					continue
				}
				s := &m.Scores
				s.Purpose = round2(s.Purpose)
				s.Syntax = round2(s.Syntax)
				s.Semantics = round2(s.Semantics)
				s.Behaviour = round2(s.Behaviour)
				s.Memory = round2(s.Memory)
				s.TypeSystem = round2(s.TypeSystem)
				s.Runtime = round2(s.Runtime)
				m.Overall = Overall(*s)
			}
		}
	}

	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)
	enc.SetIndent("", "  ")
	if err := enc.Encode(doc); err != nil {
		return nil, fmt.Errorf("encode comparison: %w", err)
	}
	return buf.Bytes(), nil
}
