package repositories_test

import (
	"context"
	"errors"
	"slices"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/edwindijas/go-beyond-your-stack/apps/server/features/user_skills/internal/testdb"
	"github.com/edwindijas/go-beyond-your-stack/apps/server/features/user_skills/repositories"
)

// Integration tests against the real repository and Postgres. They are skipped
// when neither TEST_DATABASE_URL nor DATABASE_URL is set.

type dbEnv struct {
	pool *pgxpool.Pool
	repo repositories.Repository
}

func newDBEnv(t *testing.T) *dbEnv {
	t.Helper()
	pool := testdb.New(t)
	return &dbEnv{pool: pool, repo: repositories.New(pool)}
}

// insertUser inserts a users row directly with SQL and returns its id.
func (e *dbEnv) insertUser(t *testing.T, email string) string {
	t.Helper()
	var id string
	err := e.pool.QueryRow(context.Background(),
		`INSERT INTO users (first_name, last_name, email, password_hash)
		 VALUES ('Test', 'User', $1, 'x') RETURNING id::text`, email).Scan(&id)
	if err != nil {
		t.Fatalf("insert user: %v", err)
	}
	return id
}

func (e *dbEnv) insertSkill(t *testing.T, name string) int64 {
	t.Helper()
	var id int64
	if err := e.pool.QueryRow(context.Background(),
		`INSERT INTO skills (name) VALUES ($1) RETURNING id`, name).Scan(&id); err != nil {
		t.Fatalf("insert skill: %v", err)
	}
	return id
}

// lock marks a user skill as locked with SQL, because the repository has no
// way to lock rows (assessments are out of scope).
func (e *dbEnv) lock(t *testing.T, id string) {
	t.Helper()
	if _, err := e.pool.Exec(context.Background(), `UPDATE user_skills SET locked = TRUE WHERE id = $1`, id); err != nil {
		t.Fatalf("lock user skill: %v", err)
	}
}

func TestDB_CreateGetListRoundTrip(t *testing.T) {
	e := newDBEnv(t)
	ctx := context.Background()
	u := e.insertUser(t, "a@example.com")
	goID := e.insertSkill(t, "Go")
	sqlID := e.insertSkill(t, "SQL")

	created, err := e.repo.Create(ctx, u, repositories.NewUserSkill{SkillID: sqlID, SkillLevel: "basic"})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := e.repo.Create(ctx, u, repositories.NewUserSkill{SkillID: goID, SkillLevel: "advanced"}); err != nil {
		t.Fatal(err)
	}
	if created.UserID != u || created.Skill.Name != "SQL" || created.Skill.Type != "language" || created.SkillLevel != "basic" || created.Locked {
		t.Fatalf("unexpected created row: %+v", created)
	}

	got, err := e.repo.Get(ctx, u, created.ID)
	if err != nil || got.ID != created.ID || got.Skill.ID != sqlID {
		t.Fatalf("get: %+v %v", got, err)
	}
	list, err := e.repo.List(ctx, u)
	if err != nil || len(list) != 2 || list[0].Skill.Name != "Go" || list[1].Skill.Name != "SQL" {
		t.Fatalf("list ordering: %+v %v", list, err)
	}
	ok, err := e.repo.Exists(ctx, u, goID)
	if err != nil || !ok {
		t.Fatalf("exists: %v %v", ok, err)
	}
}

func TestDB_UpdateLevelAdvancesUpdatedAt(t *testing.T) {
	e := newDBEnv(t)
	ctx := context.Background()
	u := e.insertUser(t, "u@example.com")
	skill := e.insertSkill(t, "Go")
	created, err := e.repo.Create(ctx, u, repositories.NewUserSkill{SkillID: skill, SkillLevel: "basic"})
	if err != nil {
		t.Fatal(err)
	}
	time.Sleep(10 * time.Millisecond)

	updated, err := e.repo.UpdateLevel(ctx, u, created.ID, "advanced")
	if err != nil {
		t.Fatal(err)
	}
	if updated.SkillLevel != "advanced" || updated.Locked || updated.Skill.ID != skill || updated.UserID != u {
		t.Fatalf("unexpected update: %+v", updated)
	}
	if !updated.UpdatedAt.After(created.UpdatedAt) || !updated.CreatedAt.Equal(created.CreatedAt) {
		t.Errorf("timestamps: created %v/%v updated %v/%v", created.CreatedAt, created.UpdatedAt, updated.CreatedAt, updated.UpdatedAt)
	}
}

func TestDB_LockedRowsAreProtected(t *testing.T) {
	e := newDBEnv(t)
	ctx := context.Background()
	u := e.insertUser(t, "locked@example.com")
	skill := e.insertSkill(t, "Go")
	row, err := e.repo.Create(ctx, u, repositories.NewUserSkill{SkillID: skill, SkillLevel: "basic"})
	if err != nil {
		t.Fatal(err)
	}
	e.lock(t, row.ID)

	if _, err := e.repo.UpdateLevel(ctx, u, row.ID, "advanced"); !errors.Is(err, repositories.ErrLocked) {
		t.Errorf("UpdateLevel on locked: %v", err)
	}
	if err := e.repo.Delete(ctx, u, row.ID); !errors.Is(err, repositories.ErrLocked) {
		t.Errorf("Delete on locked: %v", err)
	}
	got, err := e.repo.Get(ctx, u, row.ID)
	if err != nil || got.SkillLevel != "basic" || !got.Locked {
		t.Fatalf("locked row changed: %+v %v", got, err)
	}

	// Unlocking through SQL makes the same operations succeed.
	if _, err := e.pool.Exec(ctx, `UPDATE user_skills SET locked = FALSE WHERE id = $1`, row.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := e.repo.UpdateLevel(ctx, u, row.ID, "intermediate"); err != nil {
		t.Fatalf("UpdateLevel after unlock: %v", err)
	}
	if err := e.repo.Delete(ctx, u, row.ID); err != nil {
		t.Fatalf("Delete after unlock: %v", err)
	}
}

func TestDB_ListAvailableExcludesHeldSkills(t *testing.T) {
	e := newDBEnv(t)
	ctx := context.Background()
	a := e.insertUser(t, "avail-a@example.com")
	b := e.insertUser(t, "avail-b@example.com")
	goID := e.insertSkill(t, "Go")
	sqlID := e.insertSkill(t, "SQL")
	rustID := e.insertSkill(t, "Rust")

	if _, err := e.repo.Create(ctx, a, repositories.NewUserSkill{SkillID: sqlID, SkillLevel: "basic"}); err != nil {
		t.Fatal(err)
	}
	ids := func(user string) []int64 {
		t.Helper()
		list, err := e.repo.ListAvailable(ctx, user)
		if err != nil {
			t.Fatal(err)
		}
		out := make([]int64, 0, len(list))
		for _, s := range list {
			out = append(out, s.ID)
		}
		return out
	}
	if got := ids(a); !slices.Equal(got, []int64{goID, rustID}) {
		t.Errorf("available for a = %v, want [%d %d] ordered by name", got, goID, rustID)
	}
	if got := ids(b); !slices.Equal(got, []int64{goID, rustID, sqlID}) {
		t.Errorf("available for b = %v, want all three ordered by name", got)
	}
	if got, err := e.repo.ListAvailable(ctx, a); err != nil || got[0].Type != "language" {
		t.Errorf("type missing: %+v %v", got, err)
	}
}

func TestDB_OwnershipFilters(t *testing.T) {
	e := newDBEnv(t)
	ctx := context.Background()
	owner := e.insertUser(t, "owner@example.com")
	other := e.insertUser(t, "other@example.com")
	skill := e.insertSkill(t, "Go")
	row, err := e.repo.Create(ctx, owner, repositories.NewUserSkill{SkillID: skill, SkillLevel: "basic"})
	if err != nil {
		t.Fatal(err)
	}

	if _, err := e.repo.Get(ctx, other, row.ID); !errors.Is(err, repositories.ErrNotFound) {
		t.Errorf("Get by other: %v", err)
	}
	if _, err := e.repo.UpdateLevel(ctx, other, row.ID, "advanced"); !errors.Is(err, repositories.ErrNotFound) {
		t.Errorf("UpdateLevel by other: %v", err)
	}
	if err := e.repo.Delete(ctx, other, row.ID); !errors.Is(err, repositories.ErrNotFound) {
		t.Errorf("Delete by other: %v", err)
	}
	if list, err := e.repo.List(ctx, other); err != nil || len(list) != 0 {
		t.Errorf("List by other: %+v %v", list, err)
	}
	if ok, err := e.repo.Exists(ctx, other, skill); err != nil || ok {
		t.Errorf("Exists for other: %v %v", ok, err)
	}
	if list, err := e.repo.ListAvailable(ctx, other); err != nil || len(list) != 1 {
		t.Errorf("ListAvailable for other must not see owner's holdings: %+v %v", list, err)
	}
	if err := e.repo.DeleteAll(ctx, other); err != nil {
		t.Errorf("DeleteAll for other: %v", err)
	}

	got, err := e.repo.Get(ctx, owner, row.ID)
	if err != nil || got.SkillLevel != "basic" || !got.UpdatedAt.Equal(row.UpdatedAt) {
		t.Fatalf("row changed by other user's calls: %+v %v", got, err)
	}

	// Malformed UUIDs never match.
	if _, err := e.repo.Get(ctx, owner, "nope"); !errors.Is(err, repositories.ErrNotFound) {
		t.Errorf("Get bad id: %v", err)
	}
	if err := e.repo.Delete(ctx, "nope", row.ID); !errors.Is(err, repositories.ErrNotFound) {
		t.Errorf("Delete bad user id: %v", err)
	}
	if _, err := e.repo.UpdateLevel(ctx, owner, "nope", "basic"); !errors.Is(err, repositories.ErrNotFound) {
		t.Errorf("UpdateLevel bad id: %v", err)
	}

	if err := e.repo.DeleteAll(ctx, owner); err != nil {
		t.Fatal(err)
	}
	if list, _ := e.repo.List(ctx, owner); len(list) != 0 {
		t.Errorf("DeleteAll left rows: %+v", list)
	}
}

func TestDB_UniqueUserSkillConstraint(t *testing.T) {
	e := newDBEnv(t)
	ctx := context.Background()
	a := e.insertUser(t, "a@example.com")
	b := e.insertUser(t, "b@example.com")
	skill := e.insertSkill(t, "Go")

	first, err := e.repo.Create(ctx, a, repositories.NewUserSkill{SkillID: skill, SkillLevel: "basic"})
	if err != nil {
		t.Fatal(err)
	}
	_, err = e.repo.Create(ctx, a, repositories.NewUserSkill{SkillID: skill, SkillLevel: "advanced"})
	if !errors.Is(err, repositories.ErrDuplicate) {
		t.Fatalf("duplicate: %v", err)
	}
	// Another user may hold the same skill.
	if _, err := e.repo.Create(ctx, b, repositories.NewUserSkill{SkillID: skill, SkillLevel: "basic"}); err != nil {
		t.Fatalf("other user: %v", err)
	}
	got, err := e.repo.Get(ctx, a, first.ID)
	if err != nil || got.SkillLevel != "basic" {
		t.Fatalf("existing row changed: %+v %v", got, err)
	}

	// The raw constraint rejects it too.
	_, err = e.pool.Exec(ctx, `INSERT INTO user_skills (user_id, skill_id, skill_level) VALUES ($1, $2, 'basic')`, a, skill)
	var pgErr *pgconn.PgError
	if !errors.As(err, &pgErr) || pgErr.Code != "23505" {
		t.Fatalf("raw duplicate insert: %v", err)
	}
}

func TestDB_ForeignKeyViolationIsSkillNotFound(t *testing.T) {
	e := newDBEnv(t)
	u := e.insertUser(t, "fk@example.com")
	_, err := e.repo.Create(context.Background(), u, repositories.NewUserSkill{SkillID: 424242, SkillLevel: "basic"})
	if !errors.Is(err, repositories.ErrSkillNotFound) {
		t.Fatalf("got %v, want ErrSkillNotFound", err)
	}
}

func TestDB_DeleteLeavesSkillRowUnchanged(t *testing.T) {
	e := newDBEnv(t)
	ctx := context.Background()
	u := e.insertUser(t, "del@example.com")
	skill := e.insertSkill(t, "Go")
	row, err := e.repo.Create(ctx, u, repositories.NewUserSkill{SkillID: skill, SkillLevel: "basic"})
	if err != nil {
		t.Fatal(err)
	}

	type skillRow struct {
		name               string
		parent             *int64
		createdAt, updated time.Time
	}
	read := func() skillRow {
		var s skillRow
		if err := e.pool.QueryRow(ctx, `SELECT name, parent_id, created_at, updated_at FROM skills WHERE id = $1`, skill).
			Scan(&s.name, &s.parent, &s.createdAt, &s.updated); err != nil {
			t.Fatalf("read skill: %v", err)
		}
		return s
	}
	before := read()

	if err := e.repo.Delete(ctx, u, row.ID); err != nil {
		t.Fatal(err)
	}
	after := read()
	if before.name != after.name || before.parent != after.parent || !before.createdAt.Equal(after.createdAt) || !before.updated.Equal(after.updated) {
		t.Fatalf("skill row changed: %+v -> %+v", before, after)
	}
	if err := e.repo.Delete(ctx, u, row.ID); !errors.Is(err, repositories.ErrNotFound) {
		t.Errorf("second delete: %v", err)
	}
}

func TestDB_OnDeleteRestrictPreventsDeletingHeldSkill(t *testing.T) {
	e := newDBEnv(t)
	ctx := context.Background()
	u := e.insertUser(t, "restrict@example.com")
	skill := e.insertSkill(t, "Go")
	if _, err := e.repo.Create(ctx, u, repositories.NewUserSkill{SkillID: skill, SkillLevel: "basic"}); err != nil {
		t.Fatal(err)
	}

	_, err := e.pool.Exec(ctx, `DELETE FROM skills WHERE id = $1`, skill)
	var pgErr *pgconn.PgError
	if !errors.As(err, &pgErr) || pgErr.Code != "23001" {
		t.Fatalf("got %v, want SQLSTATE 23001", err)
	}
	var n int
	if err := e.pool.QueryRow(ctx, `SELECT count(*) FROM skills WHERE id = $1`, skill).Scan(&n); err != nil || n != 1 {
		t.Fatalf("skill row missing after restricted delete: %d %v", n, err)
	}
}

func TestDB_ConcurrentDuplicateAdd(t *testing.T) {
	e := newDBEnv(t)
	ctx := context.Background()
	u := e.insertUser(t, "race@example.com")
	skill := e.insertSkill(t, "Go")

	const workers = 8
	var (
		wg        sync.WaitGroup
		start     = make(chan struct{})
		successes atomic.Int32
		dups      atomic.Int32
		other     = make(chan error, workers)
	)
	for range workers {
		wg.Add(1)
		go func() {
			defer wg.Done()
			<-start
			_, err := e.repo.Create(ctx, u, repositories.NewUserSkill{SkillID: skill, SkillLevel: "basic"})
			switch {
			case err == nil:
				successes.Add(1)
			case errors.Is(err, repositories.ErrDuplicate):
				dups.Add(1)
			default:
				other <- err
			}
		}()
	}
	close(start)
	wg.Wait()
	close(other)
	for err := range other {
		t.Errorf("unexpected error: %v", err)
	}
	if successes.Load() != 1 || dups.Load() != workers-1 {
		t.Fatalf("successes=%d duplicates=%d, want 1 and %d", successes.Load(), dups.Load(), workers-1)
	}
	list, err := e.repo.List(ctx, u)
	if err != nil || len(list) != 1 {
		t.Fatalf("rows after race: %d %v", len(list), err)
	}
}
