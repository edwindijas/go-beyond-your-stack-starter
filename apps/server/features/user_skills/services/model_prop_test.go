package services_test

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"testing"

	"pgregory.net/rapid"

	"github.com/edwindijas/go-beyond-your-stack/apps/server/features/user_skills/internal/fakerepo"
	"github.com/edwindijas/go-beyond-your-stack/apps/server/features/user_skills/repositories"
)

const (
	mdlUser    = "11111111-1111-4111-8111-111111111111"
	mdlProbe   = "22222222-2222-4222-8222-222222222222"
	mdlSkills  = 6
	mdlUnknown = int64(999)
)

var mdlLevels = []string{"basic", "intermediate", "advanced"}

// mdlEntry is the reference model of one stored user skill.
type mdlEntry struct {
	id     string
	level  string
	locked bool
}

// mdlCheck compares the repository state with the model. Skill names sort in
// skill id order, so the expected list order is by skill id.
func mdlCheck(t *rapid.T, repo repositories.Repository, model map[int64]mdlEntry) {
	got, err := repo.List(context.Background(), mdlUser)
	if err != nil {
		t.Fatalf("List: %v", err)
	}
	ids := make([]int64, 0, len(model))
	for id := range model {
		ids = append(ids, id)
	}
	slices.Sort(ids)
	if len(got) != len(ids) {
		t.Fatalf("stored %d rows, model has %d", len(got), len(ids))
	}
	for i, sid := range ids {
		want, row := model[sid], got[i]
		if row.Skill.ID != sid || row.ID != want.id || row.SkillLevel != want.level || row.Locked != want.locked {
			t.Fatalf("row %d = %+v, model = %+v (skill %d)", i, row, want, sid)
		}
	}
}

// mdlCatalogue returns the skills a user with no rows sees as available.
func mdlCatalogue(t *rapid.T, repo repositories.Repository) []repositories.SkillRef {
	got, err := repo.ListAvailable(context.Background(), mdlProbe)
	if err != nil {
		t.Fatalf("ListAvailable: %v", err)
	}
	return got
}

// Feature: profile-and-skills-management, Property 6: Locked skills are protected and the store matches a reference model
//
// **Validates: Requirements 5.8, 6.1, 6.2, 7.1, 7.2, 7.5**
func TestModel_LockedSkillsProtectedAndStoreMatchesModel(t *testing.T) {
	rapid.Check(t, func(t *rapid.T) {
		ctx := context.Background()
		repo := fakerepo.New()
		for id := int64(1); id <= mdlSkills; id++ {
			repo.RegisterSkill(id, fmt.Sprintf("skill-%d", id))
		}
		before := mdlCatalogue(t, repo)
		model := map[int64]mdlEntry{}

		skillGen := rapid.Int64Range(1, mdlSkills)
		levelGen := rapid.SampledFrom(mdlLevels)

		t.Repeat(map[string]func(*rapid.T){
			"add": func(t *rapid.T) {
				sid, level := skillGen.Draw(t, "skill"), levelGen.Draw(t, "level")
				row, err := repo.Create(ctx, mdlUser, repositories.NewUserSkill{SkillID: sid, SkillLevel: level})
				if _, held := model[sid]; held {
					if !errors.Is(err, repositories.ErrDuplicate) {
						t.Fatalf("duplicate add err = %v", err)
					}
					return
				}
				if err != nil {
					t.Fatalf("add: %v", err)
				}
				model[sid] = mdlEntry{id: row.ID, level: level}
			},
			"seed locked": func(t *rapid.T) {
				sid, level := skillGen.Draw(t, "skill"), levelGen.Draw(t, "level")
				row, err := repo.SeedLocked(mdlUser, sid, level)
				if _, held := model[sid]; held {
					if !errors.Is(err, repositories.ErrDuplicate) {
						t.Fatalf("duplicate seed err = %v", err)
					}
					return
				}
				if err != nil {
					t.Fatalf("seed: %v", err)
				}
				model[sid] = mdlEntry{id: row.ID, level: level, locked: true}
			},
			"update": func(t *rapid.T) {
				sid, level := skillGen.Draw(t, "skill"), levelGen.Draw(t, "level")
				entry, held := model[sid]
				if !held {
					_, err := repo.UpdateLevel(ctx, mdlUser, "33333333-3333-4333-8333-333333333333", level)
					if !errors.Is(err, repositories.ErrNotFound) {
						t.Fatalf("update unknown err = %v", err)
					}
					return
				}
				got, err := repo.UpdateLevel(ctx, mdlUser, entry.id, level)
				if entry.locked {
					if !errors.Is(err, repositories.ErrLocked) {
						t.Fatalf("update locked err = %v", err)
					}
					return
				}
				if err != nil {
					t.Fatalf("update: %v", err)
				}
				if got.SkillLevel != level {
					t.Fatalf("level = %q, want %q", got.SkillLevel, level)
				}
				entry.level = level
				model[sid] = entry
			},
			"remove": func(t *rapid.T) {
				sid := skillGen.Draw(t, "skill")
				entry, held := model[sid]
				if !held {
					err := repo.Delete(ctx, mdlUser, "33333333-3333-4333-8333-333333333333")
					if !errors.Is(err, repositories.ErrNotFound) {
						t.Fatalf("remove unknown err = %v", err)
					}
					return
				}
				err := repo.Delete(ctx, mdlUser, entry.id)
				if entry.locked {
					if !errors.Is(err, repositories.ErrLocked) {
						t.Fatalf("remove locked err = %v", err)
					}
					return
				}
				if err != nil {
					t.Fatalf("remove: %v", err)
				}
				delete(model, sid)
			},
			"": func(t *rapid.T) {
				mdlCheck(t, repo, model)
				if _, err := repo.Create(ctx, mdlUser, repositories.NewUserSkill{SkillID: mdlUnknown, SkillLevel: "basic"}); !errors.Is(err, repositories.ErrSkillNotFound) {
					t.Fatalf("unknown skill err = %v", err)
				}
			},
		})

		mdlCheck(t, repo, model)
		if after := mdlCatalogue(t, repo); !slices.Equal(before, after) {
			t.Fatalf("catalogue changed: before %v, after %v", before, after)
		}
	})
}
