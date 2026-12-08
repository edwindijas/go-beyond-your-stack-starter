package services

// Classifications of a concept for a learner. They fold the skill gap
// statuses: ignore is no_need, adapt_and_fill_gaps is adapt, anything else
// (new, review) is new. The skill gap analysis already weighs the similarity
// mapping against the learner's level and the concept's required level, so a
// mapping alone never gives no_need.
const (
	ClassAdapt  = "adapt"
	ClassNew    = "new"
	ClassNoNeed = "no_need"
)

// statusAdapt is the skill gap status of a concept that needs adapting.
const statusAdapt = "adapt_and_fill_gaps"

// classify maps a skill gap learning status to a classification.
func classify(status string) string {
	switch status {
	case statusIgnore:
		return ClassNoNeed
	case statusAdapt:
		return ClassAdapt
	default:
		return ClassNew
	}
}

// adjustedMinutes is the learner's duration for a task of the given original
// duration. A task of a concept to adapt takes half the time, rounded up to a
// whole minute. Any other classification keeps the original. The original is
// never modified, and the factor is applied once, here.
func adjustedMinutes(classification string, original int) int {
	if classification == ClassAdapt {
		return (original + 1) / 2
	}
	return original
}

// GapConceptSource is the existing skill a concept's status is based on.
type GapConceptSource struct {
	SkillName  string   `json:"skill_name"`
	SkillLevel string   `json:"skill_level"`
	Similarity *float64 `json:"similarity"`
}

// AnalysisItem is one concept of the skill analysis.
type AnalysisItem struct {
	ID             int64    `json:"id"`
	Name           string   `json:"name"`
	Description    string   `json:"description"`
	Category       string   `json:"category"`
	RequiredLevel  string   `json:"required_level"`
	Classification string   `json:"classification"`
	Explanation    string   `json:"explanation"`
	ExistingSkill  *string  `json:"existing_skill"`
	CurrentLevel   *string  `json:"current_level"`
	Similarity     *float64 `json:"similarity"`
	// Tasks and the minutes count only the tasks stored in the learner's
	// path. They are zero in a preview and for concepts without tasks.
	Tasks           int `json:"tasks"`
	OriginalMinutes int `json:"original_minutes"`
	AdjustedMinutes int `json:"adjusted_minutes"`
}

// AnalysisSummary counts concepts per classification.
type AnalysisSummary struct {
	Covered int `json:"covered"`
	Adapt   int `json:"adapt"`
	New     int `json:"new"`
	Total   int `json:"total"`
}

// SkillAnalysis is the learner's analysis for one target skill. Covered holds
// no_need concepts, which never get tasks.
type SkillAnalysis struct {
	Summary AnalysisSummary `json:"summary"`
	Covered []AnalysisItem  `json:"covered"`
	Adapt   []AnalysisItem  `json:"adapt"`
	New     []AnalysisItem  `json:"new"`
	// Complete is true when the analysis found concepts and every one of them
	// is covered, so nothing is left to learn.
	Complete bool `json:"complete"`
}

// conceptTotals sums the stored tasks of one concept.
type conceptTotals struct {
	tasks, original int
}

// totalsByConcept sums the task count and the original minutes per concept.
func totalsByConcept(tasks []TaskRow) map[int64]conceptTotals {
	out := make(map[int64]conceptTotals)
	for _, t := range tasks {
		c := out[t.ConceptID]
		c.tasks++
		if t.TaskID != nil && t.EstimatedMinutes != nil {
			c.original += int(*t.EstimatedMinutes)
		}
		out[t.ConceptID] = c
	}
	return out
}

// classOfConcepts maps a concept id to its classification.
func classOfConcepts(concepts []GapConcept) map[int64]string {
	out := make(map[int64]string, len(concepts))
	for _, c := range concepts {
		out[c.ID] = classify(c.LearningStatus)
	}
	return out
}

// buildAnalysis classifies every analysed concept and attaches the task count
// and durations of the stored tasks. The input order is kept inside each list.
func buildAnalysis(concepts []GapConcept, tasks []TaskRow) SkillAnalysis {
	totals := totalsByConcept(tasks)
	a := SkillAnalysis{Covered: []AnalysisItem{}, Adapt: []AnalysisItem{}, New: []AnalysisItem{}}
	seen := make(map[int64]bool, len(concepts))
	for _, c := range concepts {
		if seen[c.ID] {
			continue
		}
		seen[c.ID] = true
		class := classify(c.LearningStatus)
		item := AnalysisItem{
			ID: c.ID, Name: c.Name, Description: c.Description, Category: c.Category,
			RequiredLevel: c.Level, Classification: class, Explanation: c.Explanation,
		}
		if c.Source != nil {
			name, level := c.Source.SkillName, c.Source.SkillLevel
			item.ExistingSkill, item.CurrentLevel, item.Similarity = &name, &level, c.Source.Similarity
		}
		if t, ok := totals[c.ID]; ok {
			item.Tasks = t.tasks
			item.OriginalMinutes = t.original
			item.AdjustedMinutes = adjustedMinutes(class, t.original)
		}
		switch class {
		case ClassNoNeed:
			a.Covered = append(a.Covered, item)
		case ClassAdapt:
			a.Adapt = append(a.Adapt, item)
		default:
			a.New = append(a.New, item)
		}
	}
	a.Summary = AnalysisSummary{
		Covered: len(a.Covered), Adapt: len(a.Adapt), New: len(a.New), Total: len(seen),
	}
	a.Complete = a.Summary.Total > 0 && a.Summary.Adapt+a.Summary.New == 0
	return a
}

// personalisedMinutes sums the adjusted duration of the stored tasks. Each
// task uses the classification of its concept in the live analysis. A concept
// the analysis does not report counts as new, so its tasks keep their duration.
func personalisedMinutes(tasks []TaskRow, class map[int64]string) int {
	total := 0
	for _, t := range tasks {
		if t.TaskID == nil || t.EstimatedMinutes == nil {
			continue
		}
		c, ok := class[t.ConceptID]
		if !ok {
			c = ClassNew
		}
		total += adjustedMinutes(c, int(*t.EstimatedMinutes))
	}
	return total
}
