package catalogue

import "math"

// ComparisonFileName is the name of the per-concept comparison file.
const ComparisonFileName = "comparison.json"

// Relationship values.
const (
	RelEquivalent = "equivalent"
	RelSimilar    = "similar"
	RelPartial    = "partial"
	RelDifferent  = "different"
	RelNone       = "none"
)

// Learning action values.
const (
	ActionIgnore       = "ignore"
	ActionAdapt        = "adapt"
	ActionAdaptAndFill = "adapt_and_fill_gaps"
	ActionNew          = "new"
	ActionReview       = "review"
)

// Scores holds the seven Dimension_Scores of a Mapping, in schema order.
type Scores struct {
	Purpose    float64 `json:"purpose"`
	Syntax     float64 `json:"syntax"`
	Semantics  float64 `json:"semantics"`
	Behaviour  float64 `json:"behaviour"`
	Memory     float64 `json:"memory"`
	TypeSystem float64 `json:"type_system"`
	Runtime    float64 `json:"runtime"`
}

// Mapping is one source-to-target construct comparison. A nil Target is an
// Empty_Mapping (JSON null).
type Mapping struct {
	Source           string  `json:"source"`
	Target           *string `json:"target"`
	Scores           Scores  `json:"scores"`
	Overall          float64 `json:"overall_similarity"`
	Relationship     string  `json:"relationship"`
	LearningAction   string  `json:"learning_action"`
	RelationshipNote string  `json:"relationship_note,omitempty"`
}

// Comparison is source_language -> target_language -> mappings.
type Comparison map[string]map[string][]Mapping

// Overall returns the Weighting_Formula result: the mean of the seven
// dimension scores, rounded to two decimal places.
func Overall(s Scores) float64 {
	sum := s.Purpose + s.Syntax + s.Semantics + s.Behaviour + s.Memory + s.TypeSystem + s.Runtime
	return math.Round(sum/7*100) / 100
}

// SuggestedRelationship returns the Relationship suggested for an overall
// similarity score.
func SuggestedRelationship(overall float64) string {
	const eps = 1e-9
	switch {
	case overall >= 0.90-eps:
		return RelEquivalent
	case overall >= 0.70-eps:
		return RelSimilar
	case overall >= 0.40-eps:
		return RelPartial
	case overall >= 0.10-eps:
		return RelDifferent
	default:
		return RelNone
	}
}
