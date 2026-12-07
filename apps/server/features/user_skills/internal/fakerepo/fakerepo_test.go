package fakerepo_test

import (
	"context"
	"errors"
	"testing"

	"github.com/edwindijas/go-beyond-your-stack/apps/server/features/user_skills/internal/fakerepo"
	"github.com/edwindijas/go-beyond-your-stack/apps/server/features/user_skills/repositories"
)

const (
	userA = "11111111-1111-4111-8111-111111111111"
	userB = "22222222-2222-4222-8222-222222222222"
)

func TestLockedRowsAreProtected(t *testing.T) {
	ctx := context.Background()
	r := fakerepo.New()
	r.RegisterSkill(1, "Go")
	row, err := r.SeedLocked(userA, 1, "basic")
	if err != nil || !row.Locked {
		t.Fatalf("SeedLocked = %+v, %v", row, err)
	}
	if _, err := r.UpdateLevel(ctx, userA, row.ID, "advanced"); !errors.Is(err, repositories.ErrLocked) {
		t.Fatalf("UpdateLevel err = %v, want ErrLocked", err)
	}
	if err := r.Delete(ctx, userA, row.ID); !errors.Is(err, repositories.ErrLocked) {
		t.Fatalf("Delete err = %v, want ErrLocked", err)
	}
	// Another user sees not found, not locked.
	if err := r.Delete(ctx, userB, row.ID); !errors.Is(err, repositories.ErrNotFound) {
		t.Fatalf("Delete by other user err = %v, want ErrNotFound", err)
	}
}

func TestCreateUpdateDeleteAndAvailable(t *testing.T) {
	ctx := context.Background()
	r := fakerepo.New()
	r.RegisterSkillWithType(1, "Go", "language")
	r.RegisterSkillWithType(2, "SQL", "concept")

	row, err := r.Create(ctx, userA, repositories.NewUserSkill{SkillID: 1, SkillLevel: "basic"})
	if err != nil || row.Locked || row.Skill.Type != "language" {
		t.Fatalf("Create = %+v, %v", row, err)
	}
	if _, err := r.Create(ctx, userA, repositories.NewUserSkill{SkillID: 1, SkillLevel: "basic"}); !errors.Is(err, repositories.ErrDuplicate) {
		t.Fatalf("duplicate err = %v", err)
	}
	avail, _ := r.ListAvailable(ctx, userA)
	if len(avail) != 1 || avail[0].ID != 2 || avail[0].Type != "concept" {
		t.Fatalf("available = %+v", avail)
	}
	if got, _ := r.ListAvailable(ctx, userB); len(got) != 2 {
		t.Fatalf("user B available = %+v", got)
	}
	upd, err := r.UpdateLevel(ctx, userA, row.ID, "advanced")
	if err != nil || upd.SkillLevel != "advanced" {
		t.Fatalf("UpdateLevel = %+v, %v", upd, err)
	}
	if err := r.Delete(ctx, userA, row.ID); err != nil {
		t.Fatalf("Delete: %v", err)
	}
	if got, _ := r.ListAvailable(ctx, userA); len(got) != 2 {
		t.Fatalf("available after delete = %+v", got)
	}
}
