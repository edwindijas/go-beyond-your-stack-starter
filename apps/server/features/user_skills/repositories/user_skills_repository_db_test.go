package repositories_test

import (
	"context"
	"errors"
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

func f64(v float64) *float64 { return &v }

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

func TestDB_CreateGetListRoundTrip(t *testing.T) {
	e := newDBEnv(t)
	ctx := context.Background()
	u := e.insertUser(t, "a@example.com")
	goID := e.insertSkill(t, "Go")
	sqlID := e.insertSkill(t, "SQL")

	created, err := e.repo.Create(ctx, u, repositories.NewUserSkill{SkillID: sqlID, ProficiencyLevel: "beginner"})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := e.repo.Create(ctx, u, repositories.NewUserSkill{SkillID: goID, ProficiencyLevel: "expert", YearsOfExperience: f64(2.5)}); err != nil {
		t.Fatal(err)
	}
	if created.UserID != u || created.Skill.Name != "SQL" || created.YearsOfExperience != nil {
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

func TestDB_YearsNumericRoundTrip(t *testing.T) {
	e := newDBEnv(t)
	ctx := context.Background()
	u := e.insertUser(t, "years@example.com")
	for i, years := range []float64{0, 0.5, 12.5, 79.9, 80} {
		skill := e.insertSkill(t, "skill"+string(rune('a'+i)))
		created, err := e.repo.Create(ctx, u, repositories.NewUserSkill{SkillID: skill, ProficiencyLevel: "beginner", YearsOfExperience: f64(years)})
		if err != nil {
			t.Fatalf("create %v: %v", years, err)
		}
		got, err := e.repo.Get(ctx, u, created.ID)
		if err != nil || got.YearsOfExperience == nil || *got.YearsOfExperience != years {
			t.Fatalf("years %v round-tripped as %v (%v)", years, got.YearsOfExperience, err)
		}
	}
}

func TestDB_UpdateReplacesFieldsAndAdvancesUpdatedAt(t *testing.T) {
	e := newDBEnv(t)
	ctx := context.Background()
	u := e.insertUser(t, "u@example.com")
	skill := e.insertSkill(t, "Go")
	created, err := e.repo.Create(ctx, u, repositories.NewUserSkill{SkillID: skill, ProficiencyLevel: "beginner", YearsOfExperience: f64(3)})
	if err != nil {
		t.Fatal(err)
	}
	time.Sleep(10 * time.Millisecond)

	updated, err := e.repo.Update(ctx, u, created.ID, repositories.UpdateUserSkill{ProficiencyLevel: "expert", YearsOfExperience: f64(4.5)})
	if err != nil {
		t.Fatal(err)
	}
	if updated.ProficiencyLevel != "expert" || *updated.YearsOfExperience != 4.5 || updated.Skill.ID != skill || updated.UserID != u {
		t.Fatalf("unexpected update: %+v", updated)
	}
	if !updated.UpdatedAt.After(created.UpdatedAt) || !updated.CreatedAt.Equal(created.CreatedAt) {
		t.Errorf("timestamps: created %v/%v updated %v/%v", created.CreatedAt, created.UpdatedAt, updated.CreatedAt, updated.UpdatedAt)
	}

	// Omitted years (nil) replaces the stored value with NULL.
	cleared, err := e.repo.Update(ctx, u, created.ID, repositories.UpdateUserSkill{ProficiencyLevel: "expert"})
	if err != nil || cleared.YearsOfExperience != nil {
		t.Fatalf("clear years: %+v %v", cleared, err)
	}
	var isNull bool
	if err := e.pool.QueryRow(ctx, `SELECT years_of_experience IS NULL FROM user_skills WHERE id = $1`, created.ID).Scan(&isNull); err != nil || !isNull {
		t.Fatalf("years not NULL in database: %v %v", isNull, err)
	}
}

func TestDB_OwnershipFilters(t *testing.T) {
	e := newDBEnv(t)
	ctx := context.Background()
	owner := e.insertUser(t, "owner@example.com")
	other := e.insertUser(t, "other@example.com")
	skill := e.insertSkill(t, "Go")
	row, err := e.repo.Create(ctx, owner, repositories.NewUserSkill{SkillID: skill, ProficiencyLevel: "beginner", YearsOfExperience: f64(1)})
	if err != nil {
		t.Fatal(err)
	}

	if _, err := e.repo.Get(ctx, other, row.ID); !errors.Is(err, repositories.ErrNotFound) {
		t.Errorf("Get by other: %v", err)
	}
	if _, err := e.repo.Update(ctx, other, row.ID, repositories.UpdateUserSkill{ProficiencyLevel: "expert"}); !errors.Is(err, repositories.ErrNotFound) {
		t.Errorf("Update by other: %v", err)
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
	if err := e.repo.DeleteAll(ctx, other); err != nil {
		t.Errorf("DeleteAll for other: %v", err)
	}

	got, err := e.repo.Get(ctx, owner, row.ID)
	if err != nil || got.ProficiencyLevel != "beginner" || *got.YearsOfExperience != 1 || !got.UpdatedAt.Equal(row.UpdatedAt) {
		t.Fatalf("row changed by other user's calls: %+v %v", got, err)
	}

	// Malformed UUIDs never match.
	if _, err := e.repo.Get(ctx, owner, "nope"); !errors.Is(err, repositories.ErrNotFound) {
		t.Errorf("Get bad id: %v", err)
	}
	if err := e.repo.Delete(ctx, "nope", row.ID); !errors.Is(err, repositories.ErrNotFound) {
		t.Errorf("Delete bad user id: %v", err)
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

	first, err := e.repo.Create(ctx, a, repositories.NewUserSkill{SkillID: skill, ProficiencyLevel: "beginner"})
	if err != nil {
		t.Fatal(err)
	}
	_, err = e.repo.Create(ctx, a, repositories.NewUserSkill{SkillID: skill, ProficiencyLevel: "expert"})
	if !errors.Is(err, repositories.ErrDuplicate) {
		t.Fatalf("duplicate: %v", err)
	}
	// Another user may hold the same skill.
	if _, err := e.repo.Create(ctx, b, repositories.NewUserSkill{SkillID: skill, ProficiencyLevel: "beginner"}); err != nil {
		t.Fatalf("other user: %v", err)
	}
	got, err := e.repo.Get(ctx, a, first.ID)
	if err != nil || got.ProficiencyLevel != "beginner" {
		t.Fatalf("existing row changed: %+v %v", got, err)
	}

	// The raw constraint rejects it too.
	_, err = e.pool.Exec(ctx, `INSERT INTO user_skills (user_id, skill_id, proficiency_level) VALUES ($1, $2, 'beginner')`, a, skill)
	var pgErr *pgconn.PgError
	if !errors.As(err, &pgErr) || pgErr.Code != "23505" {
		t.Fatalf("raw duplicate insert: %v", err)
	}
}

func TestDB_ForeignKeyViolationIsSkillNotFound(t *testing.T) {
	e := newDBEnv(t)
	u := e.insertUser(t, "fk@example.com")
	_, err := e.repo.Create(context.Background(), u, repositories.NewUserSkill{SkillID: 424242, ProficiencyLevel: "beginner"})
	if !errors.Is(err, repositories.ErrSkillNotFound) {
		t.Fatalf("got %v, want ErrSkillNotFound", err)
	}
}

func TestDB_DeleteLeavesSkillRowUnchanged(t *testing.T) {
	e := newDBEnv(t)
	ctx := context.Background()
	u := e.insertUser(t, "del@example.com")
	skill := e.insertSkill(t, "Go")
	row, err := e.repo.Create(ctx, u, repositories.NewUserSkill{SkillID: skill, ProficiencyLevel: "beginner"})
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
	if _, err := e.repo.Create(ctx, u, repositories.NewUserSkill{SkillID: skill, ProficiencyLevel: "beginner"}); err != nil {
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
			_, err := e.repo.Create(ctx, u, repositories.NewUserSkill{SkillID: skill, ProficiencyLevel: "beginner"})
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
