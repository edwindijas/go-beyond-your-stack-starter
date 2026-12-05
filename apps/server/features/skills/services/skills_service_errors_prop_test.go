package services_test

import (
	"context"
	"errors"
	"fmt"
	"testing"

	"pgregory.net/rapid"

	apperrors "github.com/edwindijas/go-beyond-your-stack/apps/server/app/errors"
	"github.com/edwindijas/go-beyond-your-stack/apps/server/features/skills/internal/fakerepo"
	"github.com/edwindijas/go-beyond-your-stack/apps/server/features/skills/repositories"
	"github.com/edwindijas/go-beyond-your-stack/apps/server/features/skills/services"
)

// Feature: skills-routes, Property 17: Mapped sentinel errors remain matchable with errors.Is
// **Validates: Requirements 8.7**
func TestProperty17_MappedSentinelErrorsRemainMatchable(t *testing.T) {
	sentinels := []error{
		repositories.ErrNotFound,
		repositories.ErrDuplicateName,
		repositories.ErrHasChildren,
		repositories.ErrParentNotFound,
		repositories.ErrInvalidHierarchy,
	}
	methods := []string{
		fakerepo.MethodCreate,
		fakerepo.MethodGetByID,
		fakerepo.MethodListAll,
		fakerepo.MethodListRoots,
		fakerepo.MethodListChildren,
		fakerepo.MethodUpdate,
		fakerepo.MethodDelete,
	}

	rapid.Check(t, func(t *rapid.T) {
		sentinel := rapid.SampledFrom(sentinels).Draw(t, "sentinel")
		method := rapid.SampledFrom(methods).Draw(t, "method")
		wrapped := rapid.Bool().Draw(t, "wrapped")
		name := rapid.StringN(1, 20, -1).Draw(t, "name")
		id := rapid.Int64Range(1, 1000).Draw(t, "id")

		scripted := sentinel
		if wrapped {
			scripted = fmt.Errorf("repo context %q: %w", name, sentinel)
		}

		repo := fakerepo.New()
		if method == fakerepo.MethodListChildren {
			// ListChildren first checks the parent exists, so seed it.
			seeded, err := repo.Create(context.Background(), "parent", nil)
			if err != nil {
				t.Fatal(err)
			}
			id = seeded.ID
		}
		repo.SetError(method, scripted)
		svc := services.NewSkillsService(repo)
		ctx := context.Background()

		var err error
		switch method {
		case fakerepo.MethodCreate:
			_, err = svc.Create(ctx, name, nil)
		case fakerepo.MethodGetByID:
			_, err = svc.Get(ctx, id)
		case fakerepo.MethodListAll:
			_, err = svc.ListAll(ctx)
		case fakerepo.MethodListRoots:
			_, err = svc.ListRoots(ctx)
		case fakerepo.MethodListChildren:
			_, err = svc.ListChildren(ctx, id)
		case fakerepo.MethodUpdate:
			_, err = svc.Update(ctx, id, name, nil)
		case fakerepo.MethodDelete:
			err = svc.Delete(ctx, id)
		}

		if err == nil {
			t.Fatalf("%s: expected an error, got nil", method)
		}
		var appErr *apperrors.AppError
		if !errors.As(err, &appErr) {
			t.Fatalf("%s: expected *AppError, got %T", method, err)
		}
		if !errors.Is(err, sentinel) {
			t.Fatalf("%s: errors.Is(%v, %v) = false", method, err, sentinel)
		}
	})
}
