package fakerepo_test

import (
	"context"
	"errors"
	"testing"

	"github.com/edwindijas/go-beyond-your-stack/apps/server/features/skills/internal/fakerepo"
	"github.com/edwindijas/go-beyond-your-stack/apps/server/features/skills/repositories"
)

func TestFakeRepoRules(t *testing.T) {
	ctx := context.Background()
	r := fakerepo.New()

	b, _ := r.Create(ctx, "b", nil)
	a, _ := r.Create(ctx, "a", nil)
	child, err := r.Create(ctx, "c", &b.ID)
	if err != nil {
		t.Fatal(err)
	}

	if _, err := r.Create(ctx, "a", nil); !errors.Is(err, repositories.ErrDuplicateName) {
		t.Fatalf("want duplicate, got %v", err)
	}
	missing := int64(999)
	if _, err := r.Create(ctx, "x", &missing); !errors.Is(err, repositories.ErrParentNotFound) {
		t.Fatalf("want parent not found, got %v", err)
	}
	if _, err := r.Update(ctx, a.ID, "a", &a.ID); !errors.Is(err, repositories.ErrInvalidHierarchy) {
		t.Fatalf("want invalid hierarchy, got %v", err)
	}
	if _, err := r.Update(ctx, missing, "a", nil); !errors.Is(err, repositories.ErrNotFound) {
		t.Fatalf("want not found, got %v", err)
	}
	if err := r.Delete(ctx, b.ID); !errors.Is(err, repositories.ErrHasChildren) {
		t.Fatalf("want has children, got %v", err)
	}

	all, _ := r.ListAll(ctx)
	if len(all) != 3 || all[0].ID != a.ID || all[1].ID != b.ID || all[2].ID != child.ID {
		t.Fatalf("unexpected order: %+v", all)
	}
	if empty, _ := fakerepo.New().ListAll(ctx); empty == nil {
		t.Fatal("ListAll on empty repo must be non-nil")
	}

	if err := r.Delete(ctx, child.ID); err != nil {
		t.Fatal(err)
	}
	if err := r.Delete(ctx, b.ID); err != nil {
		t.Fatal(err)
	}
}

func TestFakeRepoScriptedErrorAndCalls(t *testing.T) {
	ctx := context.Background()
	r := fakerepo.New()
	boom := errors.New("boom")
	r.SetError(fakerepo.MethodCreate, boom)

	if _, err := r.Create(ctx, "a", nil); !errors.Is(err, boom) {
		t.Fatalf("want scripted error, got %v", err)
	}
	if all, _ := r.ListAll(ctx); len(all) != 0 {
		t.Fatal("scripted failure must not change state")
	}
	if r.CallCount(fakerepo.MethodCreate) != 1 || len(r.Calls()) != 2 {
		t.Fatalf("unexpected calls: %+v", r.Calls())
	}
}
