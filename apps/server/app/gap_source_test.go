package app

import (
	"context"
	"errors"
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
