package services_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"sort"
	"testing"

	"pgregory.net/rapid"

	"github.com/edwindijas/go-beyond-your-stack/apps/server/app/middleware"
	"github.com/edwindijas/go-beyond-your-stack/apps/server/features/profile/internal/fakerepo"
	"github.com/edwindijas/go-beyond-your-stack/apps/server/features/profile/repositories"
	"github.com/edwindijas/go-beyond-your-stack/apps/server/features/profile/services"
)

type ordVerifier struct{}

func (ordVerifier) VerifyAccessToken(token string) (string, error) { return token, nil }

// ordCtx returns a context carrying userID, built through the real
// Authenticate middleware.
func ordCtx(t *rapid.T, userID string) context.Context {
	var got context.Context
	h := middleware.Authenticate(ordVerifier{})(http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) {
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

var ordLevels = []string{"basic", "intermediate", "advanced"}

// Feature: profile-and-skills-management, Property 9: Profile skills ordering
//
// **Validates: Requirements 2.2, 2.3**
func TestProfileSkillsOrderingProperty(t *testing.T) {
	rapid.Check(t, func(t *rapid.T) {
		repo := fakerepo.New()
		svc := services.New(repo)
		uid := repo.AddUser("Ada", "L", nil, "ada@example.com")
		other := repo.AddUser("Bob", "M", nil, "bob@example.com")

		// Distinct catalogue skills; names are drawn from a small alphabet so
		// that equal names (and the id tie-break) occur often.
		n := rapid.IntRange(0, 12).Draw(t, "count")
		catalogue := map[int64]repositories.SkillRef{}
		entryToSkill := map[string]int64{}
		for i := 0; i < n; i++ {
			ref := repositories.SkillRef{
				ID:   int64(i + 1),
				Name: rapid.StringMatching(`[A-Ca-c]{1,2}`).Draw(t, "name"),
				Type: "language",
			}
			catalogue[ref.ID] = ref
			level := rapid.SampledFrom(ordLevels).Draw(t, "level")
			locked := rapid.Bool().Draw(t, "locked")
			entryToSkill[repo.AddSkill(uid, ref, level, locked)] = ref.ID
		}
		// Another user's skills must never appear.
		repo.AddSkill(other, repositories.SkillRef{ID: 999, Name: "Other", Type: "tool"}, "basic", false)

		p, err := svc.Get(ordCtx(t, uid))
		if err != nil {
			t.Fatalf("Get: %v", err)
		}
		if p.Skills == nil {
			t.Fatal("Skills is nil")
		}
		if len(p.Skills) != n {
			t.Fatalf("got %d skills, want %d", len(p.Skills), n)
		}

		seen := map[string]bool{}
		for _, s := range p.Skills {
			skillID, ok := entryToSkill[s.ID]
			if !ok {
				t.Fatalf("unexpected entry %q", s.ID)
			}
			if seen[s.ID] {
				t.Fatalf("duplicate entry %q", s.ID)
			}
			seen[s.ID] = true
			if s.Skill != catalogue[skillID] {
				t.Fatalf("entry %q skill = %+v, want %+v", s.ID, s.Skill, catalogue[skillID])
			}
		}

		sorted := sort.SliceIsSorted(p.Skills, func(i, j int) bool {
			a, b := p.Skills[i], p.Skills[j]
			if a.Skill.Name != b.Skill.Name {
				return a.Skill.Name < b.Skill.Name
			}
			return a.ID < b.ID
		})
		if !sorted {
			t.Fatalf("skills not ordered by name then id: %+v", p.Skills)
		}
	})
}
