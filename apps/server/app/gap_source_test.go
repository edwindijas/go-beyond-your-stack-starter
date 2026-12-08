package app

import (
	"context"
	"errors"
	"fmt"
	"testing"

	lpservices "github.com/edwindijas/go-beyond-your-stack/apps/server/features/learning_paths/services"
	sgrepositories "github.com/edwindijas/go-beyond-your-stack/apps/server/features/skill_gap/repositories"
	sgservices "github.com/edwindijas/go-beyond-your-stack/apps/server/features/skill_gap/services"
)

type stubAnalyzer struct {
	analysis sgservices.Analysis
	err      error
}

func (s stubAnalyzer) Analyze(context.Context, int64) (sgservices.Analysis, error) {
	return s.analysis, s.err
}

func TestGapSourceSkipsIgnoredConcepts(t *testing.T) {
	g := gapSource{analyzer: stubAnalyzer{analysis: sgservices.Analysis{Concepts: []sgservices.ConceptResult{
		{ID: 1, LearningStatus: sgrepositories.StatusNew},
		{ID: 2, LearningStatus: sgrepositories.StatusIgnore},
		{ID: 3, LearningStatus: sgrepositories.StatusAdaptAndFillGaps},
	}}}}
	ids, err := g.MissingConceptIDs(context.Background(), 1)
	if err != nil || len(ids) != 2 || ids[0] != 1 || ids[1] != 3 {
		t.Fatalf("ids = %v, err %v, want [1 3]", ids, err)
	}
}

func TestGapSourceMapsErrors(t *testing.T) {
	cases := []struct{ in, want error }{
		{sgrepositories.ErrSkillNotFound, lpservices.ErrSkillNotFound},
		{sgservices.ErrTargetNoLanguage, lpservices.ErrTargetNoLanguage},
		{sgservices.ErrUnauthorized, lpservices.ErrUnauthorized},
	}
	for _, c := range cases {
		_, err := gapSource{analyzer: stubAnalyzer{err: c.in}}.MissingConceptIDs(context.Background(), 1)
		if !errors.Is(err, c.want) {
			t.Errorf("%v: got %v, want %v", c.in, err, c.want)
		}
	}
	other := errors.New("boom")
	if _, err := (gapSource{analyzer: stubAnalyzer{err: other}}).MissingConceptIDs(context.Background(), 1); !errors.Is(err, other) {
		t.Errorf("unknown error not passed through: %v", err)
	}
}

func TestGapSourceAnalyzeMapsErrors(t *testing.T) {
	cases := []struct{ in, want error }{
		{sgrepositories.ErrSkillNotFound, lpservices.ErrSkillNotFound},
		{sgservices.ErrTargetNoLanguage, lpservices.ErrTargetNoLanguage},
		{sgservices.ErrUnauthorized, lpservices.ErrUnauthorized},
	}
	for _, c := range cases {
		_, err := gapSource{analyzer: stubAnalyzer{err: fmt.Errorf("wrapped: %w", c.in)}}.Analyze(context.Background(), 1)
		if !errors.Is(err, c.want) {
			t.Errorf("%v: got %v, want %v", c.in, err, c.want)
		}
	}
	other := errors.New("boom")
	if _, err := (gapSource{analyzer: stubAnalyzer{err: other}}).Analyze(context.Background(), 1); !errors.Is(err, other) {
		t.Errorf("unknown error not passed through: %v", err)
	}
}

func TestGapSourceAnalyzeDerivesLevels(t *testing.T) {
	sim := 0.8
	own := &sgservices.Source{Skill: sgservices.SourceSkillInfo{ID: 1, Name: "Go", Level: sgrepositories.LevelIntermediate}}
	other := &sgservices.Source{Skill: sgservices.SourceSkillInfo{ID: 2, Name: "Java", Level: sgrepositories.LevelBasic}, Similarity: &sim}
	other2 := &sgservices.Source{Skill: sgservices.SourceSkillInfo{ID: 2, Name: "Java", Level: sgrepositories.LevelAdvanced}, Similarity: &sim}
	g := gapSource{analyzer: stubAnalyzer{analysis: sgservices.Analysis{
		TargetSkill: sgservices.TargetSkill{ID: 1, Name: "Go", Language: "go"},
		Concepts: []sgservices.ConceptResult{
			{ID: 1, Level: sgrepositories.LevelBasic, LearningStatus: sgrepositories.StatusIgnore, Source: own},
			{ID: 2, Level: sgrepositories.LevelIntermediate, LearningStatus: sgrepositories.StatusAdaptAndFillGaps, Source: other},
			{ID: 3, Level: sgrepositories.LevelAdvanced, LearningStatus: sgrepositories.StatusIgnore, Source: other2},
			{ID: 4, Level: sgrepositories.LevelIntermediate, LearningStatus: sgrepositories.StatusNew},
		},
	}}}
	a, err := g.Analyze(context.Background(), 1)
	if err != nil {
		t.Fatal(err)
	}
	if a.TargetLevel != "intermediate" || a.CurrentLevel != "intermediate" {
		t.Errorf("levels = target %q current %q", a.TargetLevel, a.CurrentLevel)
	}
	if len(a.Concepts) != 4 || a.Concepts[0].ID != 1 || a.Concepts[1].LearningStatus != "adapt_and_fill_gaps" {
		t.Errorf("concepts = %+v", a.Concepts)
	}
	if len(a.Sources) != 2 || a.Sources[1].Name != "Java" || a.Sources[1].Level != "advanced" {
		t.Errorf("sources = %+v", a.Sources)
	}
	if a.TargetSkill.Language != "go" {
		t.Errorf("target skill = %+v", a.TargetSkill)
	}
}

func TestGapSourceAnalyzeNoLevels(t *testing.T) {
	g := gapSource{analyzer: stubAnalyzer{analysis: sgservices.Analysis{Concepts: []sgservices.ConceptResult{
		{ID: 1, Level: sgrepositories.LevelBasic, LearningStatus: sgrepositories.StatusIgnore},
	}}}}
	a, err := g.Analyze(context.Background(), 1)
	if err != nil || a.TargetLevel != "" || a.CurrentLevel != "" {
		t.Fatalf("got %+v, err %v; want empty levels", a, err)
	}
}
