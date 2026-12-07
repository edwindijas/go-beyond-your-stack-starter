package services_test

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"testing"

	apperrors "github.com/edwindijas/go-beyond-your-stack/apps/server/app/errors"
	"github.com/edwindijas/go-beyond-your-stack/apps/server/features/skills/internal/fakerepo"
	"github.com/edwindijas/go-beyond-your-stack/apps/server/features/skills/repositories"
	"github.com/edwindijas/go-beyond-your-stack/apps/server/features/skills/services"
)

// serviceCalls invokes every service method once, keyed by the fake repo method it uses.
func serviceCalls(s *services.SkillsService) map[string]func() error {
	ctx := context.Background()
	parent := int64(1)
	return map[string]func() error{
		fakerepo.MethodCreate:       func() error { _, err := s.Create(ctx, "n", &parent); return err },
		fakerepo.MethodGetByID:      func() error { _, err := s.Get(ctx, 1); return err },
		fakerepo.MethodListRoots:    func() error { _, err := s.ListRoots(ctx); return err },
		fakerepo.MethodListAll:      func() error { _, err := s.ListAll(ctx); return err },
		fakerepo.MethodListChildren: func() error { _, err := s.ListChildren(ctx, 1); return err },
		fakerepo.MethodUpdate:       func() error { _, err := s.Update(ctx, 1, "n", &parent); return err },
		fakerepo.MethodDelete:       func() error { return s.Delete(ctx, 1) },
	}
}

// Validates: Requirements 8.1, 8.2, 8.3, 8.4, 8.5, 8.6
func TestServiceMapsRepositoryErrors(t *testing.T) {
	tests := []struct {
		name     string
		err      error
		status   int
		message  string
		sentinel error
	}{
		{"not found", repositories.ErrNotFound, http.StatusNotFound, "Skill not found", repositories.ErrNotFound},
		{"duplicate name", repositories.ErrDuplicateName, http.StatusConflict, "A skill with this name already exists", repositories.ErrDuplicateName},
		{"has children", repositories.ErrHasChildren, http.StatusConflict, "Skill has child skills", repositories.ErrHasChildren},
		{"parent not found", repositories.ErrParentNotFound, http.StatusUnprocessableEntity, "Parent skill not found", repositories.ErrParentNotFound},
		{"invalid hierarchy", repositories.ErrInvalidHierarchy, http.StatusUnprocessableEntity, "A skill cannot be its own parent", repositories.ErrInvalidHierarchy},
		{"wrapped sentinel", fmt.Errorf("ctx: %w", repositories.ErrNotFound), http.StatusNotFound, "Skill not found", repositories.ErrNotFound},
		{"in use", repositories.ErrInUse, http.StatusConflict, "Skill is in use", repositories.ErrInUse},
		{"unmapped error", errors.New("pq: connection refused secret"), http.StatusInternalServerError, "Internal server error", nil},
	}

	for _, tc := range tests {
		for method := range serviceCalls(services.NewSkillsService(fakerepo.New())) {
			t.Run(tc.name+"/"+method, func(t *testing.T) {
				repo := fakerepo.New()
				if method == fakerepo.MethodListChildren {
					// ListChildren first checks the parent exists (id 1).
					if _, err := repo.Create(context.Background(), "parent", nil); err != nil {
						t.Fatal(err)
					}
				}
				repo.SetError(method, tc.err)
				err := serviceCalls(services.NewSkillsService(repo))[method]()

				var appErr *apperrors.AppError
				if !errors.As(err, &appErr) {
					t.Fatalf("want *AppError, got %T (%v)", err, err)
				}
				if appErr.StatusCode != tc.status {
					t.Errorf("status = %d, want %d", appErr.StatusCode, tc.status)
				}
				if appErr.Message != tc.message {
					t.Errorf("message = %q, want %q", appErr.Message, tc.message)
				}
				if strings.Contains(appErr.Message, "secret") {
					t.Errorf("message leaks internal error text: %q", appErr.Message)
				}
				if !errors.Is(err, tc.err) {
					t.Errorf("errors.Is(err, original) = false; cause not preserved")
				}
				if tc.sentinel != nil && !errors.Is(err, tc.sentinel) {
					t.Errorf("errors.Is(err, sentinel) = false")
				}
			})
		}
	}
}

// Validates: Requirements 8.1-8.6 (success path returns no error)
func TestServiceSuccessReturnsNoError(t *testing.T) {
	ctx := context.Background()
	s := services.NewSkillsService(fakerepo.New())
	created, err := s.Create(ctx, "  go  ", nil)
	if err != nil {
		t.Fatal(err)
	}
	if created.Name != "go" {
		t.Fatalf("name = %q, want trimmed", created.Name)
	}
	got, err := s.Get(ctx, created.ID)
	if err != nil || got.ID != created.ID {
		t.Fatalf("Get = %+v, %v", got, err)
	}
}

func TestServiceListsReturnEmptyNonNilSlices(t *testing.T) {
	ctx := context.Background()
	repo := fakerepo.New()
	s := services.NewSkillsService(repo)

	roots, err := s.ListRoots(ctx)
	if err != nil || roots == nil || len(roots) != 0 {
		t.Errorf("ListRoots = %#v, %v; want empty non-nil", roots, err)
	}
	all, err := s.ListAll(ctx)
	if err != nil || all == nil || len(all) != 0 {
		t.Errorf("ListAll = %#v, %v; want empty non-nil", all, err)
	}
	parent, err := repo.Create(ctx, "parent", nil)
	if err != nil {
		t.Fatal(err)
	}
	children, err := s.ListChildren(ctx, parent.ID)
	if err != nil || children == nil || len(children) != 0 {
		t.Errorf("ListChildren = %#v, %v; want empty non-nil", children, err)
	}
}
