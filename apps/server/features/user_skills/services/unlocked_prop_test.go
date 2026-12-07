package services_test

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"pgregory.net/rapid"

	"github.com/edwindijas/go-beyond-your-stack/apps/server/app/middleware"
	"github.com/edwindijas/go-beyond-your-stack/apps/server/features/user_skills/internal/fakerepo"
	"github.com/edwindijas/go-beyond-your-stack/apps/server/features/user_skills/services"
)

type unlVerifier struct{}

func (unlVerifier) VerifyAccessToken(token string) (string, error) { return token, nil }

func unlCtx(t *rapid.T, userID string) context.Context {
	var got context.Context
	h := middleware.Authenticate(unlVerifier{})(http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) {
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

func unlUserID() *rapid.Generator[string] {
	return rapid.Custom(func(t *rapid.T) string {
		b := rapid.SliceOfN(rapid.Byte(), 16, 16).Draw(t, "uuid bytes")
		b[6] = b[6]&0x0f | 0x40
		b[8] = b[8]&0x3f | 0x80
		return fmt.Sprintf("%x-%x-%x-%x-%x", b[0:4], b[4:6], b[6:8], b[8:10], b[10:16])
	})
}

// Feature: profile-and-skills-management, Property 4: New skills are unlocked
//
// **Validates: Requirements 5.1, 5.3, 5.4**
func TestUnlocked_NewSkillIsUnlockedWithRequestedLevel(t *testing.T) {
	rapid.Check(t, func(t *rapid.T) {
		user := unlUserID().Draw(t, "user")
		skillID := rapid.Int64Range(1, 50).Draw(t, "skill id")
		level := rapid.SampledFrom([]string{"basic", "intermediate", "advanced"}).Draw(t, "level")

		repo := fakerepo.New()
		for id := int64(1); id <= 50; id++ {
			repo.RegisterSkill(id, fmt.Sprintf("skill-%d", id))
		}
		svc := services.New(repo)
		ctx := unlCtx(t, user)

		got, err := svc.Add(ctx, services.AddInput{SkillID: skillID, SkillLevel: level})
		if err != nil {
			t.Fatalf("Add: %v", err)
		}
		if got.Locked {
			t.Fatalf("new skill is locked: %+v", got)
		}
		if got.SkillLevel != level {
			t.Fatalf("level = %q, want %q", got.SkillLevel, level)
		}
		stored, err := svc.Get(ctx, got.ID)
		if err != nil {
			t.Fatalf("Get: %v", err)
		}
		if stored.Locked || stored.SkillLevel != level {
			t.Fatalf("stored = %+v, want unlocked at %q", stored, level)
		}
	})
}
