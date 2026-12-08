package services

import (
	"testing"

	"pgregory.net/rapid"

	"github.com/edwindijas/go-beyond-your-stack/apps/server/features/skill_gap/repositories"
)

var cfActions = []repositories.LearningAction{
	repositories.ActionIgnore,
	repositories.ActionAdapt,
	repositories.ActionAdaptAndFillGaps,
	repositories.ActionReview,
	repositories.ActionNew,
}

func cfExpected(a repositories.LearningAction) repositories.Status {
	switch a {
	case repositories.ActionIgnore:
		return repositories.StatusIgnore
	case repositories.ActionAdapt, repositories.ActionAdaptAndFillGaps:
		return repositories.StatusAdaptAndFillGaps
	default:
		return repositories.StatusNew
	}
}

func cfValidStatus(s repositories.Status) bool {
	n := 0
	for _, v := range []repositories.Status{
		repositories.StatusNew, repositories.StatusAdaptAndFillGaps, repositories.StatusIgnore,
	} {
		if s == v {
			n++
		}
	}
	return n == 1
}

// Property 4: Classification fold.
//
// **Validates: Requirements 6.1, 6.2, 6.3, 6.4, 6.5**
func TestProp_ClassificationFold(t *testing.T) {
	rapid.Check(t, func(t *rapid.T) {
		levels := []repositories.Level{
			repositories.LevelBasic, repositories.LevelIntermediate, repositories.LevelAdvanced,
		}
		row := repositories.ConceptRow{
			ID:    rapid.Int64Range(1, 1000).Draw(t, "id"),
			Name:  rapid.String().Draw(t, "name"),
			Level: rapid.SampledFrom(levels).Draw(t, "level"),
		}
		sources := map[int64]repositories.SourceLanguage{}

		// No candidate: always new.
		res := classify(row, nil, sources, 0, "Go")
		if res.LearningStatus != repositories.StatusNew {
			t.Fatalf("no candidate: got %q, want new", res.LearningStatus)
		}

		// With a candidate: the fold of its action.
		action := rapid.SampledFrom(cfActions).Draw(t, "action")
		if got, want := statusFor(action), cfExpected(action); got != want {
			t.Fatalf("statusFor(%q) = %q, want %q", action, got, want)
		}
		row.Candidate = &repositories.Candidate{
			SourceSkillID:   rapid.Int64Range(1, 1000).Draw(t, "src"),
			SourceLevel:     rapid.SampledFrom(levels).Draw(t, "srcLevel"),
			Similarity:      rapid.Float64Range(0, 1).Draw(t, "sim"),
			Action:          action,
			TargetConstruct: "t",
		}
		res = classify(row, nil, sources, 3, "Go")
		if res.LearningStatus != cfExpected(action) {
			t.Fatalf("classify action %q: got %q, want %q", action, res.LearningStatus, cfExpected(action))
		}
		if !cfValidStatus(res.LearningStatus) {
			t.Fatalf("status %q is not exactly one valid status", res.LearningStatus)
		}
	})
}
