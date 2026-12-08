package services

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/edwindijas/go-beyond-your-stack/apps/server/app/middleware"
	"github.com/edwindijas/go-beyond-your-stack/apps/server/features/skill_gap/internal/fakerepo"
	"github.com/edwindijas/go-beyond-your-stack/apps/server/features/skill_gap/repositories"
)

const (
	basic = repositories.LevelBasic
	mid   = repositories.LevelIntermediate
	adv   = repositories.LevelAdvanced
)

type okVerifier struct{}

func (okVerifier) VerifyAccessToken(string) (string, error) { return "user-1", nil }

// authedContext returns a context carrying a user id, built through the real
// Authenticate middleware.
func authedContext(t *testing.T) context.Context {
	t.Helper()
	var got context.Context
	h := middleware.Authenticate(okVerifier{})(http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) {
		got = r.Context()
	}))
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	req.Header.Set("Authorization", "Bearer token")
	h.ServeHTTP(httptest.NewRecorder(), req)
	if got == nil {
		t.Fatal("authenticate did not call the handler")
	}
	return got
}

func strp(s string) *string { return &s }

func TestExplanationTemplates(t *testing.T) {
	cand := func(a repositories.LearningAction, sim float64) *repositories.Candidate {
		return &repositories.Candidate{SourceLevel: adv, Similarity: sim, Action: a}
	}
	tests := []struct {
		name string
		got  string
		want string
	}{
		{"ignore", explainCandidate(cand(repositories.ActionIgnore, 0.9), "JavaScript", "Python"),
			"You know JavaScript at advanced level. It is 90% similar to Python for this concept, so you can skip it."},
		{"adapt", explainCandidate(cand(repositories.ActionAdapt, 0.755), "JavaScript", "Python"),
			"You know JavaScript at advanced level, which is 76% similar to Python for this concept. You still need to learn how Python does it."},
		{"adapt and fill gaps", explainCandidate(cand(repositories.ActionAdaptAndFillGaps, 0.5), "JavaScript", "Python"),
			"You know JavaScript at advanced level, which is 50% similar to Python for this concept. You still need to learn how Python does it."},
		{"review", explainCandidate(cand(repositories.ActionReview, 0.6), "JavaScript", "Python"),
			"You know JavaScript at advanced level, which looks similar (60%), but the concept differs enough in Python that you should learn it again."},
		{"new", explainCandidate(cand(repositories.ActionNew, 0.1), "JavaScript", "Python"),
			"You know JavaScript at advanced level, but it is only 10% similar to Python for this concept, so treat it as new."},
		{"own", explainOwn("Python", mid),
			"You already know Python at intermediate level, which covers this concept."},
		{"cap excluded", explainNone(adv, true),
			"Your skills do not cover advanced concepts yet, so this is new."},
		{"no candidate", explainNone(adv, false),
			"No applicable knowledge was found, so this is new."},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if tt.got != tt.want {
				t.Fatalf("got %q, want %q", tt.got, tt.want)
			}
		})
	}
}

func TestSummarise(t *testing.T) {
	mk := func(l repositories.Level, s repositories.Status) ConceptResult {
		return ConceptResult{Level: l, LearningStatus: s}
	}
	concepts := []ConceptResult{
		mk(basic, repositories.StatusIgnore),
		mk(basic, repositories.StatusNew),
		mk(mid, repositories.StatusAdaptAndFillGaps),
		mk(mid, repositories.StatusAdaptAndFillGaps),
		mk(adv, repositories.StatusNew),
	}
	total, levels := summarise(concepts)
	if want := (Counts{Total: 5, New: 2, AdaptAndFillGaps: 2, Ignore: 1}); total != want {
		t.Fatalf("total = %+v, want %+v", total, want)
	}
	if want := (Counts{Total: 2, New: 1, Ignore: 1}); levels.Basic != want {
		t.Fatalf("basic = %+v, want %+v", levels.Basic, want)
	}
	if want := (Counts{Total: 2, AdaptAndFillGaps: 2}); levels.Intermediate != want {
		t.Fatalf("intermediate = %+v, want %+v", levels.Intermediate, want)
	}
	if want := (Counts{Total: 1, New: 1}); levels.Advanced != want {
		t.Fatalf("advanced = %+v, want %+v", levels.Advanced, want)
	}
}

func fixture() *fakerepo.Repo {
	concept := func(id int64, name string, l repositories.Level) repositories.ConceptRow {
		return repositories.ConceptRow{ID: id, Name: name, Description: "d", Level: l, Category: "core"}
	}
	return &fakerepo.Repo{
		Skills: []fakerepo.Skill{
			{ID: 1, Name: "JavaScript", LanguageSlug: strp("javascript")},
			{ID: 2, Name: "Python", LanguageSlug: strp("python")},
			{ID: 3, Name: "Plain", LanguageSlug: nil},
		},
		Concepts: []repositories.ConceptRow{
			concept(10, "Variables", basic),
			concept(11, "Closures", mid),
			concept(12, "Metaclasses", adv),
		},
		Mappings: []fakerepo.Mapping{
			{ConceptID: 10, SourceLanguage: "javascript", TargetLanguage: "python", Similarity: 0.75,
				Action: repositories.ActionAdaptAndFillGaps, SourceConstruct: strp("javascript.variables"), TargetConstruct: strp("python.variables")},
			{ConceptID: 11, SourceLanguage: "javascript", TargetLanguage: "python", Similarity: 0.4,
				Action: repositories.ActionReview, TargetConstruct: strp("python.closures")},
		},
	}
}

func TestAnalyzeErrors(t *testing.T) {
	ctx := authedContext(t)
	if _, err := New(fixture()).Analyze(context.Background(), 2); !errors.Is(err, ErrUnauthorized) {
		t.Fatalf("no user: err = %v, want ErrUnauthorized", err)
	}
	if _, err := New(fixture()).Analyze(ctx, 99); !errors.Is(err, repositories.ErrSkillNotFound) {
		t.Fatalf("missing skill: err = %v, want ErrSkillNotFound", err)
	}
	if _, err := New(fixture()).Analyze(ctx, 3); !errors.Is(err, ErrTargetNoLanguage) {
		t.Fatalf("no language: err = %v, want ErrTargetNoLanguage", err)
	}
	repoErr := errors.New("boom")
	f := fixture()
	f.Err = repoErr
	if _, err := New(f).Analyze(ctx, 2); !errors.Is(err, repoErr) {
		t.Fatalf("repo error not wrapped: %v", err)
	}
}

func TestAnalyzeNoSkillsAllNew(t *testing.T) {
	got, err := New(fixture()).Analyze(authedContext(t), 2)
	if err != nil {
		t.Fatal(err)
	}
	if got.Summary != (Counts{Total: 3, New: 3}) {
		t.Fatalf("summary = %+v", got.Summary)
	}
	for _, c := range got.Concepts {
		if c.LearningStatus != repositories.StatusNew || c.Source != nil {
			t.Fatalf("concept %+v should be new without source", c)
		}
		if !strings.HasPrefix(c.Explanation, "No applicable knowledge") {
			t.Fatalf("explanation = %q", c.Explanation)
		}
	}
	if got.TargetSkill != (TargetSkill{ID: 2, Name: "Python", Language: "python"}) {
		t.Fatalf("target = %+v", got.TargetSkill)
	}
}

func TestAnalyzeMappingAndCap(t *testing.T) {
	f := fixture()
	f.UserSkills = []fakerepo.UserSkill{{UserID: "user-1", SkillID: 1, Level: mid}}
	got, err := New(f).Analyze(authedContext(t), 2)
	if err != nil {
		t.Fatal(err)
	}
	byName := map[string]ConceptResult{}
	for _, c := range got.Concepts {
		byName[c.Name] = c
	}
	v := byName["Variables"]
	if v.LearningStatus != repositories.StatusAdaptAndFillGaps || v.Source == nil ||
		v.Source.Skill.Name != "JavaScript" || *v.Source.Similarity != 0.75 ||
		*v.Source.SourceConstruct != "javascript.variables" || *v.Source.TargetConstruct != "python.variables" {
		t.Fatalf("Variables = %+v", v)
	}
	if c := byName["Closures"]; c.LearningStatus != repositories.StatusNew || c.Source == nil || c.Source.SourceConstruct != nil {
		t.Fatalf("Closures = %+v", c)
	}
	m := byName["Metaclasses"]
	if m.LearningStatus != repositories.StatusNew || m.Source != nil ||
		m.Explanation != "Your skills do not cover advanced concepts yet, so this is new." {
		t.Fatalf("Metaclasses = %+v", m)
	}
	if got.Summary != (Counts{Total: 3, New: 2, AdaptAndFillGaps: 1}) {
		t.Fatalf("summary = %+v", got.Summary)
	}
}

func TestAnalyzeOwnSkillPrecedence(t *testing.T) {
	f := fixture()
	f.UserSkills = []fakerepo.UserSkill{
		{UserID: "user-1", SkillID: 1, Level: adv},
		{UserID: "user-1", SkillID: 2, Level: mid},
	}
	got, err := New(f).Analyze(authedContext(t), 2)
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range got.Concepts {
		switch c.Name {
		case "Variables", "Closures":
			if c.LearningStatus != repositories.StatusIgnore || c.Source == nil ||
				c.Source.Skill.ID != 2 || c.Source.Skill.Level != mid || c.Source.Similarity != nil {
				t.Fatalf("%s = %+v", c.Name, c)
			}
			if c.Explanation != "You already know Python at intermediate level, which covers this concept." {
				t.Fatalf("explanation = %q", c.Explanation)
			}
		case "Metaclasses":
			if c.LearningStatus != repositories.StatusNew {
				t.Fatalf("Metaclasses = %+v", c)
			}
			if !strings.HasPrefix(c.Explanation, "No applicable knowledge") {
				t.Fatalf("explanation = %q", c.Explanation)
			}
		}
	}
}
