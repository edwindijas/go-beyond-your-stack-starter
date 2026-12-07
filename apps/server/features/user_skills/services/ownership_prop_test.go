package services_test

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"reflect"
	"testing"

	"pgregory.net/rapid"

	"github.com/edwindijas/go-beyond-your-stack/apps/server/app/middleware"
	"github.com/edwindijas/go-beyond-your-stack/apps/server/features/user_skills/internal/fakerepo"
	"github.com/edwindijas/go-beyond-your-stack/apps/server/features/user_skills/repositories"
	"github.com/edwindijas/go-beyond-your-stack/apps/server/features/user_skills/services"
)

type ownIDVerifier struct{}

func (ownIDVerifier) VerifyAccessToken(token string) (string, error) { return token, nil }

// ownCtx returns a context carrying userID, built through the real
// Authenticate middleware.
func ownCtx(t *rapid.T, userID string) context.Context {
	var got context.Context
	h := middleware.Authenticate(ownIDVerifier{})(http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) {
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

var (
	ownLevels = []string{"beginner", "intermediate", "advanced", "expert"}
	ownKinds  = []string{"add", "update", "remove", "get", "list", "crossGet", "crossUpdate", "crossRemove"}
)

// Feature: user-auth-and-skills, Property 19: User skill ownership isolation
//
// **Validates: Requirements 5.5, 16.5, 16.6, 18.4, 19.2**
func TestProp_UserSkillOwnershipIsolation(t *testing.T) {
	rapid.Check(t, func(t *rapid.T) {
		repo := fakerepo.New()
		const skillCount = 4
		for i := int64(1); i <= skillCount; i++ {
			repo.RegisterSkill(i, "skill"+string(rune('A'+i)))
		}
		svc := services.New(repo)
		users := [2]string{userA, userB}
		ctxs := [2]context.Context{ownCtx(t, users[0]), ownCtx(t, users[1])}
		// ids ever created by each user (including ones since removed).
		var ids [2][]string

		list := func(u int) []repositories.UserSkill {
			rows, err := svc.List(ctxs[u])
			if err != nil {
				t.Fatalf("List: %v", err)
			}
			return rows
		}

		steps := rapid.IntRange(1, 40).Draw(t, "steps")
		for i := 0; i < steps; i++ {
			a := rapid.IntRange(0, 1).Draw(t, "actor")
			o := 1 - a
			kind := rapid.SampledFrom(ownKinds).Draw(t, "kind")
			level := rapid.SampledFrom(ownLevels).Draw(t, "level")
			var years *float64
			if rapid.Bool().Draw(t, "hasYears") {
				y := rapid.Float64Range(0, 80).Draw(t, "years")
				years = &y
			}
			before := list(o)

			switch kind {
			case "add":
				skill := rapid.Int64Range(1, skillCount).Draw(t, "skill")
				row, err := svc.Add(ctxs[a], services.AddInput{SkillID: skill, ProficiencyLevel: level, YearsOfExperience: years})
				if err == nil {
					if row.UserID != users[a] {
						t.Fatalf("added row owned by %s, want %s", row.UserID, users[a])
					}
					ids[a] = append(ids[a], row.ID)
				} else if !errors.Is(err, services.ErrDuplicate) {
					t.Fatalf("Add: %v", err)
				}
			case "update", "remove", "get":
				if len(ids[a]) == 0 {
					continue
				}
				id := rapid.SampledFrom(ids[a]).Draw(t, "ownID")
				mine := ownHas(list(a), id)
				var err error
				switch kind {
				case "update":
					_, err = svc.Update(ctxs[a], id, services.UpdateInput{ProficiencyLevel: level, YearsOfExperience: years})
				case "remove":
					err = svc.Remove(ctxs[a], id)
				default:
					_, err = svc.Get(ctxs[a], id)
				}
				if mine && err != nil {
					t.Fatalf("own %s: %v", kind, err)
				}
				if !mine && !errors.Is(err, services.ErrNotFound) {
					t.Fatalf("own removed id %s: got %v, want ErrNotFound", kind, err)
				}
			case "list":
				for _, row := range list(a) {
					if row.UserID != users[a] {
						t.Fatalf("List for %s returned row of %s", users[a], row.UserID)
					}
				}
			default: // cross-user access to the other user's ids
				if len(ids[o]) == 0 {
					continue
				}
				id := rapid.SampledFrom(ids[o]).Draw(t, "foreignID")
				var err error
				switch kind {
				case "crossGet":
					_, err = svc.Get(ctxs[a], id)
				case "crossUpdate":
					_, err = svc.Update(ctxs[a], id, services.UpdateInput{ProficiencyLevel: level, YearsOfExperience: years})
				default:
					err = svc.Remove(ctxs[a], id)
				}
				if !errors.Is(err, services.ErrNotFound) {
					t.Fatalf("%s of other user's id: got %v, want ErrNotFound", kind, err)
				}
			}

			if after := list(o); !reflect.DeepEqual(before, after) {
				t.Fatalf("%s by user %d changed user %d's rows:\nbefore %+v\nafter  %+v", kind, a, o, before, after)
			}
		}

		// Each list holds only its owner's rows and none of the other's ids.
		for u := 0; u < 2; u++ {
			for _, row := range list(u) {
				if row.UserID != users[u] {
					t.Fatalf("List for user %d returned row of %s", u, row.UserID)
				}
				if ownContains(ids[1-u], row.ID) {
					t.Fatalf("List for user %d returned other user's row %s", u, row.ID)
				}
			}
		}
	})
}

func ownHas(rows []repositories.UserSkill, id string) bool {
	for _, r := range rows {
		if r.ID == id {
			return true
		}
	}
	return false
}

func ownContains(ids []string, id string) bool {
	for _, x := range ids {
		if x == id {
			return true
		}
	}
	return false
}
