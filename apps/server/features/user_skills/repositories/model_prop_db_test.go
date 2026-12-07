package repositories_test

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"slices"
	"testing"

	"pgregory.net/rapid"

	"github.com/edwindijas/go-beyond-your-stack/apps/server/features/user_skills/repositories"
)

// mdlDBChecks is the reduced iteration count for the Postgres run.
const mdlDBChecks = "15"

var mdlDBLevels = []string{"basic", "intermediate", "advanced"}

type mdlDBEntry struct {
	id     string
	level  string
	locked bool
}

// Feature: profile-and-skills-management, Property 6: Locked skills are protected and the store matches a reference model
//
// **Validates: Requirements 5.8, 6.1, 6.2, 7.1, 7.2, 7.5**
//
// Skipped when neither TEST_DATABASE_URL nor DATABASE_URL is set.
func TestDB_ModelLockedSkillsProtectedAndStoreMatchesModel(t *testing.T) {
	e := newDBEnv(t)
	ctx := context.Background()
	user := e.insertUser(t, "model@example.com")
	probe := e.insertUser(t, "probe@example.com")
	skillIDs := make([]int64, 0, 5)
	for i := 1; i <= 5; i++ {
		skillIDs = append(skillIDs, e.insertSkill(t, fmt.Sprintf("model-skill-%d", i)))
	}

	// Reduce iterations: each one talks to Postgres.
	if f := flag.Lookup("rapid.checks"); f != nil {
		old := f.Value.String()
		if old == f.DefValue {
			if err := flag.Set("rapid.checks", mdlDBChecks); err != nil {
				t.Fatal(err)
			}
			t.Cleanup(func() { _ = flag.Set("rapid.checks", old) })
		}
	}

	catalogue := func(t *rapid.T) []repositories.SkillRef {
		got, err := e.repo.ListAvailable(ctx, probe)
		if err != nil {
			t.Fatalf("ListAvailable: %v", err)
		}
		return got
	}
	before := mdlCatalogue(t, e, probe)

	rapid.Check(t, func(t *rapid.T) {
		if _, err := e.pool.Exec(ctx, `DELETE FROM user_skills WHERE user_id = $1`, user); err != nil {
			t.Fatalf("reset: %v", err)
		}
		model := map[int64]mdlDBEntry{}
		skillGen := rapid.SampledFrom(skillIDs)
		levelGen := rapid.SampledFrom(mdlDBLevels)

		check := func(t *rapid.T) {
			got, err := e.repo.List(ctx, user)
			if err != nil {
				t.Fatalf("List: %v", err)
			}
			if len(got) != len(model) {
				t.Fatalf("stored %d rows, model has %d", len(got), len(model))
			}
			for _, row := range got {
				want, ok := model[row.Skill.ID]
				if !ok || row.ID != want.id || row.SkillLevel != want.level || row.Locked != want.locked {
					t.Fatalf("row %+v does not match model %+v", row, want)
				}
			}
		}

		t.Repeat(map[string]func(*rapid.T){
			"add": func(t *rapid.T) {
				sid, level := skillGen.Draw(t, "skill"), levelGen.Draw(t, "level")
				row, err := e.repo.Create(ctx, user, repositories.NewUserSkill{SkillID: sid, SkillLevel: level})
				if _, held := model[sid]; held {
					if !errors.Is(err, repositories.ErrDuplicate) {
						t.Fatalf("duplicate add err = %v", err)
					}
					return
				}
				if err != nil {
					t.Fatalf("add: %v", err)
				}
				model[sid] = mdlDBEntry{id: row.ID, level: level}
			},
			"lock": func(t *rapid.T) {
				sid := skillGen.Draw(t, "skill")
				entry, held := model[sid]
				if !held {
					return
				}
				if _, err := e.pool.Exec(ctx, `UPDATE user_skills SET locked = TRUE WHERE id = $1`, entry.id); err != nil {
					t.Fatalf("lock: %v", err)
				}
				entry.locked = true
				model[sid] = entry
			},
			"update": func(t *rapid.T) {
				sid, level := skillGen.Draw(t, "skill"), levelGen.Draw(t, "level")
				entry, held := model[sid]
				if !held {
					return
				}
				got, err := e.repo.UpdateLevel(ctx, user, entry.id, level)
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
					return
				}
				err := e.repo.Delete(ctx, user, entry.id)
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
			"": check,
		})
		check(t)
		if after := catalogue(t); !slices.Equal(before, after) {
			t.Fatalf("catalogue changed: before %v, after %v", before, after)
		}
	})
}

// mdlCatalogue reads the available skills for a user without rows, outside rapid.
func mdlCatalogue(t *testing.T, e *dbEnv, userID string) []repositories.SkillRef {
	t.Helper()
	got, err := e.repo.ListAvailable(context.Background(), userID)
	if err != nil {
		t.Fatalf("ListAvailable: %v", err)
	}
	return got
}
