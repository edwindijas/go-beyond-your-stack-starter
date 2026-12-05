package services_test

import (
	"context"
	"testing"

	"pgregory.net/rapid"

	"github.com/edwindijas/go-beyond-your-stack/apps/server/features/skills/internal/fakerepo"
	"github.com/edwindijas/go-beyond-your-stack/apps/server/features/skills/services"
)

// Feature: skills-routes, Property 1: Name is stored trimmed on create and update
// **Validates: Requirements 1.3, 5.3**
func TestPropNameIsStoredTrimmedOnCreateAndUpdate(t *testing.T) {
	// Core names start and end with a non-space character; interior spaces are allowed.
	coreGen := rapid.StringMatching(`[a-zA-Z0-9]([a-zA-Z0-9 _-]{0,40}[a-zA-Z0-9])?`)
	padGen := rapid.StringMatching(`[ \t\n\r\x{00A0}\x{2003}]{0,6}`)

	rapid.Check(t, func(t *rapid.T) {
		ctx := context.Background()
		core := coreGen.Draw(t, "core")
		lead := padGen.Draw(t, "leading")
		trail := padGen.Draw(t, "trailing")
		padded := lead + core + trail

		repo := fakerepo.New()
		svc := services.NewSkillsService(repo)

		// Create: returned view and stored name are trimmed.
		created, err := svc.Create(ctx, padded, nil)
		if err != nil {
			t.Fatalf("Create(%q): %v", padded, err)
		}
		if created.Name != core {
			t.Fatalf("Create(%q) returned name %q, want %q", padded, created.Name, core)
		}
		stored, err := repo.GetByID(ctx, created.ID)
		if err != nil {
			t.Fatalf("GetByID: %v", err)
		}
		if stored.Name != core {
			t.Fatalf("Create(%q) stored name %q, want %q", padded, stored.Name, core)
		}

		// Update: a different existing skill is renamed to the padded name.
		target, err := svc.Create(ctx, "target", nil)
		if err != nil {
			t.Fatalf("Create target: %v", err)
		}
		// Rename the first skill out of the way so the trimmed name is free under the root.
		if _, err := svc.Update(ctx, created.ID, "moved-"+core, nil); err != nil {
			t.Fatalf("Update move: %v", err)
		}
		updated, err := svc.Update(ctx, target.ID, padded, nil)
		if err != nil {
			t.Fatalf("Update(%q): %v", padded, err)
		}
		if updated.Name != core {
			t.Fatalf("Update(%q) returned name %q, want %q", padded, updated.Name, core)
		}
		stored, err = repo.GetByID(ctx, target.ID)
		if err != nil {
			t.Fatalf("GetByID: %v", err)
		}
		if stored.Name != core {
			t.Fatalf("Update(%q) stored name %q, want %q", padded, stored.Name, core)
		}
	})
}
