package repositories_test

import (
	"context"
	"errors"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/edwindijas/go-beyond-your-stack/apps/server/features/profile/internal/testdb"
	"github.com/edwindijas/go-beyond-your-stack/apps/server/features/profile/repositories"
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

func (e *dbEnv) insertUser(t *testing.T, email string, username *string) string {
	t.Helper()
	var id string
	err := e.pool.QueryRow(context.Background(),
		`INSERT INTO users (first_name, last_name, username, email, password_hash)
		 VALUES ('Test', 'User', $1, $2, 'x') RETURNING id::text`, username, email).Scan(&id)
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

func (e *dbEnv) addUserSkill(t *testing.T, userID string, skillID int64, level string, locked bool) {
	t.Helper()
	if _, err := e.pool.Exec(context.Background(),
		`INSERT INTO user_skills (user_id, skill_id, skill_level, locked) VALUES ($1, $2, $3, $4)`,
		userID, skillID, level, locked); err != nil {
		t.Fatalf("insert user skill: %v", err)
	}
}

func strPtr(s string) *string { return &s }

func TestDB_GetEmptySkillsIsNonNil(t *testing.T) {
	e := newDBEnv(t)
	u := e.insertUser(t, "a@example.com", nil)

	p, err := e.repo.Get(context.Background(), u)
	if err != nil {
		t.Fatal(err)
	}
	if p.Skills == nil || len(p.Skills) != 0 {
		t.Fatalf("Skills = %#v, want empty non-nil slice", p.Skills)
	}
	if p.Username != nil || p.Email != "a@example.com" || p.FirstName != "Test" || p.LastName != "User" {
		t.Fatalf("unexpected profile %+v", p)
	}
}

func TestDB_GetSkillsJoinedAndOrdered(t *testing.T) {
	e := newDBEnv(t)
	ctx := context.Background()
	u := e.insertUser(t, "a@example.com", strPtr("alice"))
	other := e.insertUser(t, "b@example.com", nil)
	sqlID := e.insertSkill(t, "SQL")
	goID := e.insertSkill(t, "Go")
	e.addUserSkill(t, u, sqlID, "advanced", true)
	e.addUserSkill(t, u, goID, "basic", false)
	e.addUserSkill(t, other, goID, "intermediate", false)

	p, err := e.repo.Get(ctx, u)
	if err != nil {
		t.Fatal(err)
	}
	if p.Username == nil || *p.Username != "alice" {
		t.Fatalf("Username = %v", p.Username)
	}
	if len(p.Skills) != 2 {
		t.Fatalf("got %d skills, want 2 (only the user's own)", len(p.Skills))
	}
	first, second := p.Skills[0], p.Skills[1]
	if first.Skill.Name != "Go" || first.Skill.ID != goID || first.SkillLevel != "basic" || first.Locked || first.ID == "" {
		t.Fatalf("first = %+v", first)
	}
	if second.Skill.Name != "SQL" || second.SkillLevel != "advanced" || !second.Locked || second.Skill.Type == "" {
		t.Fatalf("second = %+v", second)
	}
}

func TestDB_GetNotFound(t *testing.T) {
	e := newDBEnv(t)
	ctx := context.Background()

	for _, id := range []string{"00000000-0000-4000-8000-000000000000", "not-a-uuid", ""} {
		if _, err := e.repo.Get(ctx, id); !errors.Is(err, repositories.ErrNotFound) {
			t.Errorf("Get(%q) error = %v, want ErrNotFound", id, err)
		}
	}

	u := e.insertUser(t, "a@example.com", nil)
	if _, err := e.pool.Exec(ctx, `UPDATE users SET is_active = FALSE WHERE id = $1`, u); err != nil {
		t.Fatal(err)
	}
	if _, err := e.repo.Get(ctx, u); !errors.Is(err, repositories.ErrNotFound) {
		t.Errorf("Get(inactive) error = %v, want ErrNotFound", err)
	}
}

func TestDB_UpdateSavesFieldsAndKeepsSkills(t *testing.T) {
	e := newDBEnv(t)
	ctx := context.Background()
	u := e.insertUser(t, "a@example.com", nil)
	e.addUserSkill(t, u, e.insertSkill(t, "Go"), "basic", false)

	p, err := e.repo.Update(ctx, u, repositories.UpdateInput{FirstName: "Ada", LastName: "Lovelace", Username: strPtr("ada")})
	if err != nil {
		t.Fatal(err)
	}
	if p.FirstName != "Ada" || p.LastName != "Lovelace" || p.Username == nil || *p.Username != "ada" || p.Email != "a@example.com" {
		t.Fatalf("updated profile = %+v", p)
	}
	if len(p.Skills) != 1 {
		t.Fatalf("Skills = %+v, want 1", p.Skills)
	}

	got, err := e.repo.Get(ctx, u)
	if err != nil {
		t.Fatal(err)
	}
	if got.FirstName != "Ada" || got.Username == nil || *got.Username != "ada" {
		t.Fatalf("stored profile = %+v", got)
	}

	cleared, err := e.repo.Update(ctx, u, repositories.UpdateInput{FirstName: "Ada", LastName: "Lovelace"})
	if err != nil {
		t.Fatal(err)
	}
	if cleared.Username != nil {
		t.Fatalf("Username = %v, want nil", *cleared.Username)
	}
}

func TestDB_UpdateEmptySkillsIsNonNil(t *testing.T) {
	e := newDBEnv(t)
	u := e.insertUser(t, "a@example.com", nil)

	p, err := e.repo.Update(context.Background(), u, repositories.UpdateInput{FirstName: "A", LastName: "B"})
	if err != nil {
		t.Fatal(err)
	}
	if p.Skills == nil {
		t.Fatal("Skills is nil, want empty slice")
	}
}

func TestDB_UpdateUsernameTakenIgnoringCase(t *testing.T) {
	e := newDBEnv(t)
	ctx := context.Background()
	e.insertUser(t, "a@example.com", strPtr("Taken"))
	u := e.insertUser(t, "b@example.com", strPtr("mine"))

	_, err := e.repo.Update(ctx, u, repositories.UpdateInput{FirstName: "New", LastName: "Name", Username: strPtr("tAKEN")})
	if !errors.Is(err, repositories.ErrUsernameTaken) {
		t.Fatalf("error = %v, want ErrUsernameTaken", err)
	}

	got, err := e.repo.Get(ctx, u)
	if err != nil {
		t.Fatal(err)
	}
	if got.FirstName != "Test" || got.Username == nil || *got.Username != "mine" {
		t.Fatalf("profile changed after failed update: %+v", got)
	}

	// Keeping one's own username, even with a different case, is allowed.
	if _, err := e.repo.Update(ctx, u, repositories.UpdateInput{FirstName: "New", LastName: "Name", Username: strPtr("MINE")}); err != nil {
		t.Fatalf("own username with new case: %v", err)
	}
}

func TestDB_UpdateNotFound(t *testing.T) {
	e := newDBEnv(t)
	ctx := context.Background()
	in := repositories.UpdateInput{FirstName: "A", LastName: "B"}

	for _, id := range []string{"00000000-0000-4000-8000-000000000000", "not-a-uuid"} {
		if _, err := e.repo.Update(ctx, id, in); !errors.Is(err, repositories.ErrNotFound) {
			t.Errorf("Update(%q) error = %v, want ErrNotFound", id, err)
		}
	}
}
