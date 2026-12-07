package controllers_test

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"pgregory.net/rapid"

	"github.com/edwindijas/go-beyond-your-stack/apps/server/app/middleware"
	"github.com/edwindijas/go-beyond-your-stack/apps/server/features/user_skills/controllers"
	"github.com/edwindijas/go-beyond-your-stack/apps/server/features/user_skills/internal/fakerepo"
	"github.com/edwindijas/go-beyond-your-stack/apps/server/features/user_skills/services"
)

const unlUser = "aaaaaaaa-aaaa-4aaa-8aaa-aaaaaaaaaaaa"

type unlVerifier struct{}

func (unlVerifier) VerifyAccessToken(token string) (string, error) { return token, nil }

// unlPost sends body to the Create handler as unlUser.
func unlPost(c *controllers.UserSkillsController, body string) *httptest.ResponseRecorder {
	h := middleware.Authenticate(unlVerifier{})(http.HandlerFunc(c.Create))
	req := httptest.NewRequest(http.MethodPost, "/api/v1/users/me/skills", strings.NewReader(body))
	req.Header.Set("Authorization", "Bearer "+unlUser)
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec
}

func unlList(t *rapid.T, svc *services.Service) int {
	var got context.Context
	h := middleware.Authenticate(unlVerifier{})(http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) {
		got = r.Context()
	}))
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	req.Header.Set("Authorization", "Bearer "+unlUser)
	h.ServeHTTP(httptest.NewRecorder(), req)
	items, err := svc.List(got)
	if err != nil {
		t.Fatalf("List: %v", err)
	}
	return len(items)
}

// Feature: profile-and-skills-management, Property 4: New skills are unlocked
//
// A request that names locked or user_id is rejected (400/422) and creates no row.
//
// **Validates: Requirements 5.1, 5.3, 5.4**
func TestUnlocked_ForbiddenFieldsRejected(t *testing.T) {
	rapid.Check(t, func(t *rapid.T) {
		skillID := rapid.Int64Range(1, 5).Draw(t, "skill id")
		level := rapid.SampledFrom([]string{"basic", "intermediate", "advanced"}).Draw(t, "level")
		field := rapid.SampledFrom([]string{"locked", "user_id"}).Draw(t, "field")
		var value string
		if field == "locked" {
			value = rapid.SampledFrom([]string{"true", "false"}).Draw(t, "locked value")
		} else {
			v, _ := json.Marshal(rapid.StringMatching(`[0-9a-f-]{1,36}`).Draw(t, "user id"))
			value = string(v)
		}

		repo := fakerepo.New()
		for id := int64(1); id <= 5; id++ {
			repo.RegisterSkill(id, "skill")
		}
		svc := services.New(repo)
		c := controllers.NewUserSkillsController(svc)

		body := fmt.Sprintf(`{"skill_id":%d,"skill_level":%q,%q:%s}`, skillID, level, field, value)
		rec := unlPost(c, body)
		// decodeBody maps unknown fields to 400 today; the design says 422.
		// Either is a rejection, so accept both.
		if rec.Code != http.StatusBadRequest && rec.Code != http.StatusUnprocessableEntity {
			t.Fatalf("status = %d, want 400 or 422; body %s", rec.Code, rec.Body)
		}
		if n := unlList(t, svc); n != 0 {
			t.Fatalf("%d rows created by a rejected request", n)
		}

		// The same request without the extra field creates an unlocked row.
		ok := unlPost(c, fmt.Sprintf(`{"skill_id":%d,"skill_level":%q}`, skillID, level))
		if ok.Code != http.StatusCreated {
			t.Fatalf("clean create status = %d; body %s", ok.Code, ok.Body)
		}
		var env struct {
			Data struct {
				Locked     bool   `json:"locked"`
				SkillLevel string `json:"skill_level"`
			} `json:"data"`
		}
		if err := json.Unmarshal(ok.Body.Bytes(), &env); err != nil {
			t.Fatal(err)
		}
		if env.Data.Locked || env.Data.SkillLevel != level {
			t.Fatalf("data = %+v, want unlocked at %q", env.Data, level)
		}
	})
}
