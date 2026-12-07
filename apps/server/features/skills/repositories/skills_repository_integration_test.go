package repositories_test

// Integration tests for the skills repository. They run against a real
// Postgres database (TEST_DATABASE_URL or DATABASE_URL) and are skipped
// otherwise. Each test gets a freshly migrated schema, so these tests share
// one database and must not use t.Parallel.

import (
	"context"
	"errors"
	"testing"

	"github.com/edwindijas/go-beyond-your-stack/apps/server/features/skills/internal/testdb"
	"github.com/edwindijas/go-beyond-your-stack/apps/server/features/skills/repositories"
)

func newRepo(t *testing.T) repositories.SkillsRepository {
	t.Helper()
	return repositories.NewSkillsRepository(testdb.New(t))
}

func mustCreate(t *testing.T, r repositories.SkillsRepository, name string, parent *int64) repositories.Skill {
	t.Helper()
	s, err := r.Create(context.Background(), name, parent)
	if err != nil {
		t.Fatalf("create %q: %v", name, err)
	}
	return s
}

func names(skills []repositories.Skill) []string {
	out := make([]string, len(skills))
	for i, s := range skills {
		out[i] = s.Name
	}
	return out
}

func equalStrings(a, b []string) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

func TestSkillsRepository_CreateRootAndChild(t *testing.T) {
	r := newRepo(t)

	root := mustCreate(t, r, "Programming", nil)
	if root.ID == 0 || root.Name != "Programming" || root.ParentID != nil {
		t.Fatalf("unexpected root: %+v", root)
	}
	if root.CreatedAt.IsZero() || root.UpdatedAt.IsZero() {
		t.Fatalf("timestamps not set: %+v", root)
	}

	child := mustCreate(t, r, "Go", &root.ID)
	if child.ParentID == nil || *child.ParentID != root.ID {
		t.Fatalf("unexpected child parent: %+v", child)
	}
}

func TestSkillsRepository_GetByID(t *testing.T) {
	r := newRepo(t)
	created := mustCreate(t, r, "Programming", nil)

	got, err := r.GetByID(context.Background(), created.ID)
	if err != nil {
		t.Fatalf("get: %v", err)
	}
	if got.ID != created.ID || got.Name != created.Name || got.ParentID != nil {
		t.Fatalf("got %+v, want %+v", got, created)
	}
}

func TestSkillsRepository_ListRootsOrderedByName(t *testing.T) {
	r := newRepo(t)
	ctx := context.Background()

	zeta := mustCreate(t, r, "Zeta", nil)
	mustCreate(t, r, "Alpha", nil)
	mustCreate(t, r, "Mid", nil)
	mustCreate(t, r, "Nested", &zeta.ID) // must not appear among roots

	roots, err := r.ListRoots(ctx)
	if err != nil {
		t.Fatalf("list roots: %v", err)
	}
	if want := []string{"Alpha", "Mid", "Zeta"}; !equalStrings(names(roots), want) {
		t.Fatalf("roots = %v, want %v", names(roots), want)
	}
}

func TestSkillsRepository_ListChildrenOrderedByName(t *testing.T) {
	r := newRepo(t)
	ctx := context.Background()

	p := mustCreate(t, r, "Parent", nil)
	other := mustCreate(t, r, "Other", nil)
	mustCreate(t, r, "Charlie", &p.ID)
	mustCreate(t, r, "Alpha", &p.ID)
	mustCreate(t, r, "Bravo", &p.ID)
	mustCreate(t, r, "Elsewhere", &other.ID)

	children, err := r.ListChildren(ctx, p.ID)
	if err != nil {
		t.Fatalf("list children: %v", err)
	}
	if want := []string{"Alpha", "Bravo", "Charlie"}; !equalStrings(names(children), want) {
		t.Fatalf("children = %v, want %v", names(children), want)
	}

	empty, err := r.ListChildren(ctx, children[0].ID)
	if err != nil {
		t.Fatalf("list children of leaf: %v", err)
	}
	if len(empty) != 0 {
		t.Fatalf("expected no children, got %v", names(empty))
	}
}

func TestSkillsRepository_UpdateNameAndParent(t *testing.T) {
	r := newRepo(t)
	ctx := context.Background()

	a := mustCreate(t, r, "A", nil)
	b := mustCreate(t, r, "B", nil)
	c := mustCreate(t, r, "C", &a.ID)

	renamed, err := r.Update(ctx, c.ID, "C2", &a.ID)
	if err != nil {
		t.Fatalf("rename: %v", err)
	}
	if renamed.Name != "C2" || renamed.ParentID == nil || *renamed.ParentID != a.ID {
		t.Fatalf("unexpected after rename: %+v", renamed)
	}

	moved, err := r.Update(ctx, c.ID, "C2", &b.ID)
	if err != nil {
		t.Fatalf("move: %v", err)
	}
	if moved.ParentID == nil || *moved.ParentID != b.ID {
		t.Fatalf("unexpected after move: %+v", moved)
	}

	promoted, err := r.Update(ctx, c.ID, "C2", nil)
	if err != nil {
		t.Fatalf("promote to root: %v", err)
	}
	if promoted.ParentID != nil {
		t.Fatalf("expected root, got %+v", promoted)
	}

	got, err := r.GetByID(ctx, c.ID)
	if err != nil {
		t.Fatalf("get: %v", err)
	}
	if got.Name != "C2" || got.ParentID != nil {
		t.Fatalf("not persisted: %+v", got)
	}
	if got.UpdatedAt.Before(got.CreatedAt) {
		t.Fatalf("updated_at %v before created_at %v", got.UpdatedAt, got.CreatedAt)
	}
}

func TestSkillsRepository_Delete(t *testing.T) {
	r := newRepo(t)
	ctx := context.Background()

	s := mustCreate(t, r, "Temp", nil)
	if err := r.Delete(ctx, s.ID); err != nil {
		t.Fatalf("delete: %v", err)
	}
	if _, err := r.GetByID(ctx, s.ID); !errors.Is(err, repositories.ErrNotFound) {
		t.Fatalf("get after delete = %v, want ErrNotFound", err)
	}
}

func TestSkillsRepository_ErrNotFound(t *testing.T) {
	r := newRepo(t)
	ctx := context.Background()
	const missing int64 = 999999

	if _, err := r.GetByID(ctx, missing); !errors.Is(err, repositories.ErrNotFound) {
		t.Errorf("get = %v, want ErrNotFound", err)
	}
	if _, err := r.Update(ctx, missing, "X", nil); !errors.Is(err, repositories.ErrNotFound) {
		t.Errorf("update = %v, want ErrNotFound", err)
	}
	if err := r.Delete(ctx, missing); !errors.Is(err, repositories.ErrNotFound) {
		t.Errorf("delete = %v, want ErrNotFound", err)
	}
}

func TestSkillsRepository_ErrDuplicateName(t *testing.T) {
	r := newRepo(t)
	ctx := context.Background()

	p := mustCreate(t, r, "Parent", nil)
	mustCreate(t, r, "Dup", nil)

	if _, err := r.Create(ctx, "Dup", nil); !errors.Is(err, repositories.ErrDuplicateName) {
		t.Errorf("create duplicate root = %v, want ErrDuplicateName", err)
	}
	if _, err := r.Create(ctx, "Dup", &p.ID); !errors.Is(err, repositories.ErrDuplicateName) {
		t.Errorf("create duplicate under other parent = %v, want ErrDuplicateName", err)
	}

	child := mustCreate(t, r, "Child", &p.ID)
	if _, err := r.Update(ctx, child.ID, "Dup", &p.ID); !errors.Is(err, repositories.ErrDuplicateName) {
		t.Errorf("update to duplicate name = %v, want ErrDuplicateName", err)
	}
}

func TestSkillsRepository_GetByName(t *testing.T) {
	r := newRepo(t)
	ctx := context.Background()

	created := mustCreate(t, r, "Programming", nil)
	got, err := r.GetByName(ctx, "Programming")
	if err != nil {
		t.Fatalf("get by name: %v", err)
	}
	if got.ID != created.ID {
		t.Fatalf("got %+v, want %+v", got, created)
	}
	if _, err := r.GetByName(ctx, "Missing"); !errors.Is(err, repositories.ErrNotFound) {
		t.Fatalf("get missing = %v, want ErrNotFound", err)
	}
}

func TestSkillsRepository_CreateIfNotExists(t *testing.T) {
	r := newRepo(t)
	ctx := context.Background()

	first, created, err := r.CreateIfNotExists(ctx, "Go", nil)
	if err != nil || !created {
		t.Fatalf("first call = %+v, created=%v, err=%v; want created", first, created, err)
	}
	parent := mustCreate(t, r, "Other", nil)

	// Same name again (even with a different parent) is skipped and the
	// existing row is returned unchanged.
	second, created, err := r.CreateIfNotExists(ctx, "Go", &parent.ID)
	if err != nil || created {
		t.Fatalf("second call created=%v, err=%v; want skipped", created, err)
	}
	if second.ID != first.ID || second.ParentID != nil {
		t.Fatalf("second = %+v, want existing %+v", second, first)
	}

	all, err := r.ListAll(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if len(all) != 2 {
		t.Fatalf("rows = %v, want 2", names(all))
	}

	missing := int64(999999)
	if _, _, err := r.CreateIfNotExists(ctx, "Orphan", &missing); !errors.Is(err, repositories.ErrParentNotFound) {
		t.Fatalf("missing parent = %v, want ErrParentNotFound", err)
	}
}

func TestSkillsRepository_ErrParentNotFound(t *testing.T) {
	r := newRepo(t)
	ctx := context.Background()
	missing := int64(999999)

	if _, err := r.Create(ctx, "Orphan", &missing); !errors.Is(err, repositories.ErrParentNotFound) {
		t.Errorf("create = %v, want ErrParentNotFound", err)
	}
	s := mustCreate(t, r, "S", nil)
	if _, err := r.Update(ctx, s.ID, "S", &missing); !errors.Is(err, repositories.ErrParentNotFound) {
		t.Errorf("update = %v, want ErrParentNotFound", err)
	}
}

func TestSkillsRepository_ErrHasChildren(t *testing.T) {
	r := newRepo(t)
	ctx := context.Background()

	p := mustCreate(t, r, "Parent", nil)
	child := mustCreate(t, r, "Child", &p.ID)

	if err := r.Delete(ctx, p.ID); !errors.Is(err, repositories.ErrHasChildren) {
		t.Fatalf("delete parent = %v, want ErrHasChildren", err)
	}
	if _, err := r.GetByID(ctx, p.ID); err != nil {
		t.Fatalf("parent should still exist: %v", err)
	}

	if err := r.Delete(ctx, child.ID); err != nil {
		t.Fatalf("delete child: %v", err)
	}
	if err := r.Delete(ctx, p.ID); err != nil {
		t.Fatalf("delete parent after child removed: %v", err)
	}
}

func TestSkillsRepository_ErrInvalidHierarchy(t *testing.T) {
	r := newRepo(t)
	ctx := context.Background()

	s := mustCreate(t, r, "Self", nil)
	if _, err := r.Update(ctx, s.ID, "Self", &s.ID); !errors.Is(err, repositories.ErrInvalidHierarchy) {
		t.Fatalf("update self-parent = %v, want ErrInvalidHierarchy", err)
	}
}

func TestSkillsRepository_ListAllOrderedByName(t *testing.T) {
	r := newRepo(t)
	ctx := context.Background()

	zeta := mustCreate(t, r, "Zeta", nil)
	alpha := mustCreate(t, r, "Alpha", nil)
	mid := mustCreate(t, r, "Mid", &zeta.ID)
	leaf := mustCreate(t, r, "Leaf", &mid.ID)

	all, err := r.ListAll(ctx)
	if err != nil {
		t.Fatalf("list all: %v", err)
	}
	want := []int64{alpha.ID, leaf.ID, mid.ID, zeta.ID}
	if len(all) != len(want) {
		t.Fatalf("got %d skills %v, want %d", len(all), names(all), len(want))
	}
	for i, id := range want {
		if all[i].ID != id {
			t.Fatalf("position %d: got id %d (%s), want id %d; full result %v", i, all[i].ID, all[i].Name, id, names(all))
		}
	}
}

func TestSkillsRepository_ListAllEmpty(t *testing.T) {
	r := newRepo(t)

	all, err := r.ListAll(context.Background())
	if err != nil {
		t.Fatalf("list all: %v", err)
	}
	if all == nil {
		t.Fatalf("expected empty non-nil slice, got nil")
	}
	if len(all) != 0 {
		t.Fatalf("expected no skills, got %v", names(all))
	}
}

func TestSkillsRepository_DeleteInUseByUserSkill(t *testing.T) {
	pool := testdb.New(t)
	r := repositories.NewSkillsRepository(pool)
	ctx := context.Background()

	s := mustCreate(t, r, "Referenced", nil)
	var userID string
	err := pool.QueryRow(ctx,
		`INSERT INTO users (first_name, last_name, email, password_hash)
		 VALUES ('A', 'B', 'a@example.com', 'hash') RETURNING id`).Scan(&userID)
	if err != nil {
		t.Fatalf("insert user: %v", err)
	}
	if _, err := pool.Exec(ctx,
		`INSERT INTO user_skills (user_id, skill_id, proficiency_level) VALUES ($1, $2, 'beginner')`,
		userID, s.ID); err != nil {
		t.Fatalf("insert user_skill: %v", err)
	}

	if err := r.Delete(ctx, s.ID); !errors.Is(err, repositories.ErrInUse) {
		t.Fatalf("delete referenced skill = %v, want ErrInUse", err)
	}
	if _, err := r.GetByID(ctx, s.ID); err != nil {
		t.Fatalf("skill should still exist: %v", err)
	}
}
