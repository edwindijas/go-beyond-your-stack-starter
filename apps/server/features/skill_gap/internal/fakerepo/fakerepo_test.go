package fakerepo_test

import (
	"context"
	"errors"
	"testing"

	"github.com/edwindijas/go-beyond-your-stack/apps/server/features/skill_gap/internal/fakerepo"
	"github.com/edwindijas/go-beyond-your-stack/apps/server/features/skill_gap/repositories"
)

func ptr[T any](v T) *T { return &v }

func TestSelectCandidates_TieBreaks(t *testing.T) {
	concepts := []repositories.ConceptRow{{ID: 1, Name: "a", Level: repositories.LevelBasic, Category: "c"}}
	mappings := []fakerepo.Mapping{
		{ConceptID: 1, SourceLanguage: "go", TargetLanguage: "py", Similarity: .5, Action: repositories.ActionAdapt, TargetConstruct: ptr("py.a")},
		{ConceptID: 1, SourceLanguage: "java", TargetLanguage: "py", Similarity: .5, Action: repositories.ActionNew, TargetConstruct: ptr("py.a")},
		{ConceptID: 1, SourceLanguage: "c", TargetLanguage: "py", Similarity: .5, Action: repositories.ActionNew, TargetConstruct: ptr("py.a")},
		{ConceptID: 1, SourceLanguage: "rust", TargetLanguage: "py", Similarity: .9, Action: repositories.ActionIgnore}, // no target construct
	}
	in := repositories.CandidateInput{TargetLanguage: "py", IncludeAll: true, Sources: []repositories.SourceLanguage{
		{Slug: "go", Level: repositories.LevelIntermediate, SkillID: 5},
		{Slug: "java", Level: repositories.LevelAdvanced, SkillID: 9},
		{Slug: "c", Level: repositories.LevelAdvanced, SkillID: 7},
		{Slug: "rust", Level: repositories.LevelAdvanced, SkillID: 1},
	}}
	got := fakerepo.SelectCandidates(concepts, mappings, in)
	if len(got) != 1 || got[0].Candidate == nil {
		t.Fatalf("got %+v", got)
	}
	// Same similarity: higher level beats go; between java and c the lower skill id (7) wins.
	if got[0].Candidate.SourceSkillID != 7 {
		t.Fatalf("want skill 7, got %+v", got[0].Candidate)
	}
}

func TestRepo_ListSourceSkillsAndErrors(t *testing.T) {
	r := &fakerepo.Repo{
		Skills: []fakerepo.Skill{
			{ID: 1, Name: "Web"},
			{ID: 2, Name: "JS", ParentID: ptr(int64(1)), LanguageSlug: ptr("javascript")},
		},
		UserSkills: []fakerepo.UserSkill{
			{UserID: "u1", SkillID: 2, Level: repositories.LevelBasic, Locked: true},
			{UserID: "u2", SkillID: 2, Level: repositories.LevelAdvanced},
		},
	}
	got, err := r.ListSourceSkills(context.Background(), "u1")
	if err != nil || len(got) != 1 || got[0].Level != repositories.LevelBasic {
		t.Fatalf("got %+v, %v", got, err)
	}
	if _, err := r.GetSkill(context.Background(), 42); !errors.Is(err, repositories.ErrSkillNotFound) {
		t.Fatalf("want ErrSkillNotFound, got %v", err)
	}
	r.Err = errors.New("boom")
	if _, err := r.GetSkill(context.Background(), 1); err == nil {
		t.Fatal("want injected error")
	}
}
