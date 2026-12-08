package services

import (
	"reflect"
	"testing"

	"github.com/edwindijas/go-beyond-your-stack/apps/server/features/skill_gap/repositories"
)

func TestResolveSources(t *testing.T) {
	ss := func(id int64, name, slug string, l repositories.Level) repositories.SourceSkill {
		return repositories.SourceSkill{SkillID: id, SkillName: name, LanguageSlug: slug, Level: l}
	}
	sl := func(slug string, l repositories.Level, id int64, name string) repositories.SourceLanguage {
		return repositories.SourceLanguage{Slug: slug, Level: l, SkillID: id, SkillName: name}
	}
	const (
		basic = repositories.LevelBasic
		mid   = repositories.LevelIntermediate
		adv   = repositories.LevelAdvanced
	)

	tests := []struct {
		name string
		in   []repositories.SourceSkill
		want []repositories.SourceLanguage
	}{
		{"nil input", nil, []repositories.SourceLanguage{}},
		{"empty input", []repositories.SourceSkill{}, []repositories.SourceLanguage{}},
		{
			"highest level wins",
			[]repositories.SourceSkill{ss(5, "JS", "javascript", basic), ss(9, "Web", "javascript", adv)},
			[]repositories.SourceLanguage{sl("javascript", adv, 9, "Web")},
		},
		{
			"tie keeps lowest id",
			[]repositories.SourceSkill{ss(9, "B", "go", mid), ss(4, "A", "go", mid), ss(7, "C", "go", mid)},
			[]repositories.SourceLanguage{sl("go", mid, 4, "A")},
		},
		{
			"lower id with lower level loses",
			[]repositories.SourceSkill{ss(1, "A", "go", basic), ss(2, "B", "go", mid)},
			[]repositories.SourceLanguage{sl("go", mid, 2, "B")},
		},
		{
			"sorted by slug",
			[]repositories.SourceSkill{ss(1, "Py", "python", basic), ss(2, "Go", "go", adv), ss(3, "Java", "java", mid)},
			[]repositories.SourceLanguage{
				sl("go", adv, 2, "Go"),
				sl("java", mid, 3, "Java"),
				sl("python", basic, 1, "Py"),
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := resolveSources(tt.in)
			if !reflect.DeepEqual(got, tt.want) {
				t.Fatalf("resolveSources() = %+v, want %+v", got, tt.want)
			}
		})
	}
}

func TestStatusFor(t *testing.T) {
	tests := []struct {
		action repositories.LearningAction
		want   repositories.Status
	}{
		{repositories.ActionIgnore, repositories.StatusIgnore},
		{repositories.ActionAdapt, repositories.StatusAdaptAndFillGaps},
		{repositories.ActionAdaptAndFillGaps, repositories.StatusAdaptAndFillGaps},
		{repositories.ActionReview, repositories.StatusNew},
		{repositories.ActionNew, repositories.StatusNew},
		{"", repositories.StatusNew},
	}
	for _, tt := range tests {
		t.Run(string(tt.action), func(t *testing.T) {
			if got := statusFor(tt.action); got != tt.want {
				t.Fatalf("statusFor(%q) = %q, want %q", tt.action, got, tt.want)
			}
		})
	}
}
