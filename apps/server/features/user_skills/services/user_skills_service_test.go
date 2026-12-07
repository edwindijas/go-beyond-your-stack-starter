package services_test

import (
	"context"
	"errors"
	"math"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/edwindijas/go-beyond-your-stack/apps/server/app/middleware"
	"github.com/edwindijas/go-beyond-your-stack/apps/server/features/user_skills/internal/fakerepo"
	"github.com/edwindijas/go-beyond-your-stack/apps/server/features/user_skills/services"
)

const (
	userA = "11111111-1111-4111-8111-111111111111"
	userB = "22222222-2222-4222-8222-222222222222"
)

type verifier struct{}

func (verifier) VerifyAccessToken(token string) (string, error) { return token, nil }

// ctxFor returns a context carrying userID, built through the real
// Authenticate middleware.
func ctxFor(t *testing.T, userID string) context.Context {
	t.Helper()
	var got context.Context
	h := middleware.Authenticate(verifier{})(http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) {
		got = r.Context()
	}))
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	req.Header.Set("Authorization", "Bearer "+userID)
	h.ServeHTTP(httptest.NewRecorder(), req)
	if got == nil {
		t.Fatal("authenticate did not call next")
	}
	return got
}

func newService() (*services.Service, *fakerepo.Repo) {
	repo := fakerepo.New()
	repo.RegisterSkill(1, "Go")
	repo.RegisterSkill(2, "SQL")
	return services.New(repo), repo
}

func f(v float64) *float64 { return &v }

func TestMissingUserIDIsUnauthorized(t *testing.T) {
	svc, _ := newService()
	ctx := context.Background()
	if _, err := svc.List(ctx); !errors.Is(err, services.ErrUnauthorized) {
		t.Errorf("List: %v", err)
	}
	if _, err := svc.Get(ctx, userA); !errors.Is(err, services.ErrUnauthorized) {
		t.Errorf("Get: %v", err)
	}
	if _, err := svc.Add(ctx, services.AddInput{SkillID: 1, ProficiencyLevel: "beginner"}); !errors.Is(err, services.ErrUnauthorized) {
		t.Errorf("Add: %v", err)
	}
	if _, err := svc.Update(ctx, userA, services.UpdateInput{ProficiencyLevel: "beginner"}); !errors.Is(err, services.ErrUnauthorized) {
		t.Errorf("Update: %v", err)
	}
	if err := svc.Remove(ctx, userA); !errors.Is(err, services.ErrUnauthorized) {
		t.Errorf("Remove: %v", err)
	}
}

func TestAddValidation(t *testing.T) {
	svc, _ := newService()
	ctx := ctxFor(t, userA)
	cases := map[string]services.AddInput{
		"zero skill":     {SkillID: 0, ProficiencyLevel: "beginner"},
		"negative skill": {SkillID: -1, ProficiencyLevel: "beginner"},
		"bad level":      {SkillID: 1, ProficiencyLevel: "guru"},
		"empty level":    {SkillID: 1},
		"negative years": {SkillID: 1, ProficiencyLevel: "beginner", YearsOfExperience: f(-0.5)},
		"years too big":  {SkillID: 1, ProficiencyLevel: "beginner", YearsOfExperience: f(80.1)},
		"nan years":      {SkillID: 1, ProficiencyLevel: "beginner", YearsOfExperience: f(math.NaN())},
		"inf years":      {SkillID: 1, ProficiencyLevel: "beginner", YearsOfExperience: f(math.Inf(1))},
	}
	for name, in := range cases {
		if _, err := svc.Add(ctx, in); !errors.Is(err, services.ErrInvalidInput) {
			t.Errorf("%s: got %v, want ErrInvalidInput", name, err)
		}
	}
}

func TestAddListGetUpdateRemove(t *testing.T) {
	svc, _ := newService()
	ctx := ctxFor(t, userA)

	created, err := svc.Add(ctx, services.AddInput{SkillID: 1, ProficiencyLevel: "advanced", YearsOfExperience: f(80)})
	if err != nil {
		t.Fatalf("Add: %v", err)
	}
	if _, err := svc.Add(ctx, services.AddInput{SkillID: 1, ProficiencyLevel: "beginner"}); !errors.Is(err, services.ErrDuplicate) {
		t.Errorf("duplicate: %v", err)
	}
	if _, err := svc.Add(ctx, services.AddInput{SkillID: 99, ProficiencyLevel: "beginner"}); !errors.Is(err, services.ErrSkillNotFound) {
		t.Errorf("unknown skill: %v", err)
	}

	list, err := svc.List(ctx)
	if err != nil || len(list) != 1 {
		t.Fatalf("List: %v, %d rows", err, len(list))
	}
	got, err := svc.Get(ctx, created.ID)
	if err != nil || got.ID != created.ID {
		t.Fatalf("Get: %v", err)
	}

	updated, err := svc.Update(ctx, created.ID, services.UpdateInput{ProficiencyLevel: "expert"})
	if err != nil {
		t.Fatalf("Update: %v", err)
	}
	if updated.ProficiencyLevel != "expert" || updated.YearsOfExperience != nil || updated.Skill.ID != 1 {
		t.Errorf("unexpected update result: %+v", updated)
	}

	if err := svc.Remove(ctx, created.ID); err != nil {
		t.Fatalf("Remove: %v", err)
	}
	if _, err := svc.Get(ctx, created.ID); !errors.Is(err, services.ErrNotFound) {
		t.Errorf("Get after remove: %v", err)
	}
	if err := svc.Remove(ctx, created.ID); !errors.Is(err, services.ErrNotFound) {
		t.Errorf("second Remove: %v", err)
	}
}

func TestInvalidPathIDs(t *testing.T) {
	svc, _ := newService()
	ctx := ctxFor(t, userA)
	if _, err := svc.Get(ctx, "nope"); !errors.Is(err, services.ErrInvalidInput) {
		t.Errorf("Get: %v", err)
	}
	if _, err := svc.Update(ctx, "nope", services.UpdateInput{ProficiencyLevel: "beginner"}); !errors.Is(err, services.ErrInvalidInput) {
		t.Errorf("Update: %v", err)
	}
	if err := svc.Remove(ctx, "nope"); !errors.Is(err, services.ErrInvalidInput) {
		t.Errorf("Remove: %v", err)
	}
}

func TestOtherUsersRowIsNotFound(t *testing.T) {
	svc, _ := newService()
	created, err := svc.Add(ctxFor(t, userA), services.AddInput{SkillID: 1, ProficiencyLevel: "beginner"})
	if err != nil {
		t.Fatal(err)
	}
	ctxB := ctxFor(t, userB)
	if _, err := svc.Get(ctxB, created.ID); !errors.Is(err, services.ErrNotFound) {
		t.Errorf("Get: %v", err)
	}
	if err := svc.Remove(ctxB, created.ID); !errors.Is(err, services.ErrNotFound) {
		t.Errorf("Remove: %v", err)
	}
	list, err := svc.List(ctxB)
	if err != nil || len(list) != 0 {
		t.Errorf("List: %v, %d rows", err, len(list))
	}
}

func TestUnexpectedRepositoryErrorIsWrapped(t *testing.T) {
	svc, repo := newService()
	boom := errors.New("boom")
	repo.SetError(boom)
	_, err := svc.List(ctxFor(t, userA))
	if !errors.Is(err, boom) {
		t.Errorf("got %v, want wrapped boom", err)
	}
}
