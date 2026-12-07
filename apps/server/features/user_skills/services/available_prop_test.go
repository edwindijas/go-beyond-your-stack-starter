package services_test

import (
	"context"
	"sort"
	"testing"

	"pgregory.net/rapid"

	"github.com/edwindijas/go-beyond-your-stack/apps/server/features/user_skills/internal/fakerepo"
	"github.com/edwindijas/go-beyond-your-stack/apps/server/features/user_skills/repositories"
	"github.com/edwindijas/go-beyond-your-stack/apps/server/features/user_skills/services"
)

// avlExpected returns the catalogue entries whose id is not in held, ordered
// by name then id.
func avlExpected(catalogue []repositories.SkillRef, held map[int64]bool) []repositories.SkillRef {
	out := []repositories.SkillRef{}
	for _, s := range catalogue {
		if !held[s.ID] {
			out = append(out, s)
		}
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].Name != out[j].Name {
			return out[i].Name < out[j].Name
		}
		return out[i].ID < out[j].ID
	})
	return out
}

func avlCheck(t *rapid.T, svc *services.Service, ctx context.Context, catalogue []repositories.SkillRef, held map[int64]bool, when string) {
	got, err := svc.ListAvailable(ctx)
	if err != nil {
		t.Fatalf("%s: ListAvailable: %v", when, err)
	}
	want := avlExpected(catalogue, held)
	if len(got) != len(want) {
		t.Fatalf("%s: got %v, want %v", when, got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("%s: index %d got %v, want %v", when, i, got[i], want[i])
		}
	}
}

// Feature: profile-and-skills-management, Property 8: Available skills are the catalogue minus holdings
//
// **Validates: Requirements 4.1, 4.2, 4.3**
func TestPropertyAvailableSkillsAreCatalogueMinusHoldings(t *testing.T) {
	ctx := ctxFor(t, userA)
	rapid.Check(t, func(t *rapid.T) {
		n := rapid.IntRange(0, 15).Draw(t, "catalogueSize")
		repo := fakerepo.New()
		catalogue := make([]repositories.SkillRef, 0, n)
		for i := 0; i < n; i++ {
			// A small name alphabet forces duplicate names, which exercises the id tiebreak.
			s := repositories.SkillRef{
				ID:   int64(i + 1),
				Name: rapid.StringMatching(`[A-C][a-c]?`).Draw(t, "name"),
				Type: rapid.SampledFrom([]string{"language", "concept", "tool"}).Draw(t, "type"),
			}
			repo.RegisterSkillWithType(s.ID, s.Name, s.Type)
			catalogue = append(catalogue, s)
		}
		svc := services.New(repo)

		held := map[int64]bool{}
		entryIDs := map[int64]string{}
		for _, s := range catalogue {
			if rapid.Bool().Draw(t, "hold") {
				us, err := svc.Add(ctx, services.AddInput{SkillID: s.ID})
				if err != nil {
					t.Fatalf("Add %d: %v", s.ID, err)
				}
				held[s.ID] = true
				entryIDs[s.ID] = us.ID
			}
		}
		avlCheck(t, svc, ctx, catalogue, held, "initial")

		if n == 0 {
			return
		}
		pick := catalogue[rapid.IntRange(0, n-1).Draw(t, "pick")]
		if held[pick.ID] {
			if err := svc.Remove(ctx, entryIDs[pick.ID]); err != nil {
				t.Fatalf("Remove: %v", err)
			}
			delete(held, pick.ID)
			avlCheck(t, svc, ctx, catalogue, held, "after remove")
			if _, err := svc.Add(ctx, services.AddInput{SkillID: pick.ID}); err != nil {
				t.Fatalf("re-Add: %v", err)
			}
			held[pick.ID] = true
			avlCheck(t, svc, ctx, catalogue, held, "after re-add")
		} else {
			us, err := svc.Add(ctx, services.AddInput{SkillID: pick.ID})
			if err != nil {
				t.Fatalf("Add: %v", err)
			}
			held[pick.ID] = true
			avlCheck(t, svc, ctx, catalogue, held, "after add")
			if err := svc.Remove(ctx, us.ID); err != nil {
				t.Fatalf("Remove: %v", err)
			}
			delete(held, pick.ID)
			avlCheck(t, svc, ctx, catalogue, held, "after remove")
		}
	})
}
