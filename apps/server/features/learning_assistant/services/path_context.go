package services

import "fmt"

// maxPromptConcepts is the most concepts listed per classification in the
// prompt. The counts always cover all of them.
const maxPromptConcepts = 25

// PathSkill is a skill of the learner that the analysis used.
type PathSkill struct {
	Name  string
	Level string
}

// PathConcept is one analysed concept, as the prompt lists it.
type PathConcept struct {
	Name            string
	RequiredLevel   string
	ExistingSkill   string
	CurrentLevel    string
	SimilarityPct   int // -1 when there is none
	Tasks           int
	AdjustedMinutes int
}

// PathContext is the authoritative description of a learning path for one
// learner: the analysis and the progress. The server builds it from the
// learning path data, and it is the data of the path prompts.
type PathContext struct {
	SkillName  string
	Language   string
	Difficulty string
	Started    bool

	ExistingSkills []PathSkill

	Covered, Adapt, New, Total int
	CoveredConcepts            []PathConcept
	AdaptConcepts              []PathConcept
	NewConcepts                []PathConcept

	Tasks, CompletedTasks, RemainingTasks int
	ProgressPercent                       int
	EstimatedMinutes, OriginalMinutes     int
	Stage                                 string
}

// pathView is PathContext prepared for the templates.
type pathView struct {
	PathContext
	Analysed                            bool
	Complete                            bool
	CoveredItems, AdaptItems, NewItems  []string
	CoveredMore, AdaptMore, NewMore     int
	EstimatedDuration, OriginalDuration string
}

func (c PathContext) view() pathView {
	v := pathView{
		PathContext:       c,
		Analysed:          c.Total > 0,
		Complete:          c.Total > 0 && c.Adapt+c.New == 0,
		EstimatedDuration: formatMinutes(c.EstimatedMinutes),
		OriginalDuration:  formatMinutes(c.OriginalMinutes),
	}
	v.SkillName = orUnknown(c.SkillName)
	v.Language = orUnknown(c.Language)
	v.Difficulty = orUnknown(c.Difficulty)
	v.Stage = orUnknown(c.Stage)
	v.CoveredItems, v.CoveredMore = describe(c.CoveredConcepts, c.Covered, false)
	v.AdaptItems, v.AdaptMore = describe(c.AdaptConcepts, c.Adapt, true)
	v.NewItems, v.NewMore = describe(c.NewConcepts, c.New, true)
	return v
}

func orUnknown(s string) string {
	if s == "" {
		return unknown
	}
	return s
}

// describe renders at most maxPromptConcepts concepts and returns how many of
// the total are left out.
func describe(list []PathConcept, total int, withTasks bool) ([]string, int) {
	n := len(list)
	if n > maxPromptConcepts {
		n = maxPromptConcepts
	}
	out := make([]string, 0, n)
	for _, c := range list[:n] {
		s := fmt.Sprintf("%s (requires %s", c.Name, c.RequiredLevel)
		if c.ExistingSkill != "" {
			s += fmt.Sprintf("; learner knows %s at %s", c.ExistingSkill, c.CurrentLevel)
			if c.SimilarityPct >= 0 {
				s += fmt.Sprintf(", %d%% similar", c.SimilarityPct)
			}
		}
		if withTasks && c.Tasks > 0 {
			s += fmt.Sprintf("; %d tasks, %s", c.Tasks, formatMinutes(c.AdjustedMinutes))
		}
		out = append(out, s+")")
	}
	more := total - n
	if more < 0 {
		more = 0
	}
	return out, more
}

// formatMinutes writes a duration as "2h 30m", "45m" or "0m".
func formatMinutes(m int) string {
	switch {
	case m <= 0:
		return "0m"
	case m < 60:
		return fmt.Sprintf("%dm", m)
	case m%60 == 0:
		return fmt.Sprintf("%dh", m/60)
	}
	return fmt.Sprintf("%dh %dm", m/60, m%60)
}
