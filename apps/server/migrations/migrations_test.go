package migrations_test

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

// Validates: Requirements 1.1-1.3, 2.1, 2.3, 3.2-3.4, 4.3, 4.4

const scratchSchema = "migrations_test_scratch"

func dbURL(t *testing.T) string {
	t.Helper()
	url := os.Getenv("TEST_DATABASE_URL")
	if url == "" {
		url = os.Getenv("DATABASE_URL")
	}
	if url == "" {
		t.Skip("skipping integration test: neither TEST_DATABASE_URL nor DATABASE_URL is set")
	}
	return url
}

// scratchConn returns a connection whose search_path is a fresh, private
// schema, so the test never touches the developer's real tables.
func scratchConn(t *testing.T) (context.Context, *pgx.Conn) {
	t.Helper()
	url := dbURL(t)
	ctx := context.Background()

	admin, err := pgx.Connect(ctx, url)
	if err != nil {
		t.Fatalf("connect: %v", err)
	}
	drop := fmt.Sprintf("DROP SCHEMA IF EXISTS %s CASCADE", scratchSchema)
	if _, err := admin.Exec(ctx, drop); err != nil {
		admin.Close(ctx)
		t.Fatalf("drop scratch schema: %v", err)
	}
	if _, err := admin.Exec(ctx, "CREATE SCHEMA "+scratchSchema); err != nil {
		admin.Close(ctx)
		t.Fatalf("create scratch schema: %v", err)
	}
	t.Cleanup(func() {
		_, _ = admin.Exec(ctx, drop)
		admin.Close(ctx)
	})

	cfg, err := pgx.ParseConfig(url)
	if err != nil {
		t.Fatalf("parse url: %v", err)
	}
	cfg.RuntimeParams["search_path"] = scratchSchema
	conn, err := pgx.ConnectConfig(ctx, cfg)
	if err != nil {
		t.Fatalf("connect scratch: %v", err)
	}
	t.Cleanup(func() { conn.Close(ctx) })
	return ctx, conn
}

type migration struct {
	version int
	name    string
	up      string
	down    string
}

func loadMigrations(t *testing.T) []migration {
	t.Helper()
	ups, err := filepath.Glob("*.up.sql")
	if err != nil || len(ups) == 0 {
		t.Fatalf("no migrations found: %v", err)
	}
	sort.Strings(ups)
	var out []migration
	for _, f := range ups {
		var v int
		if _, err := fmt.Sscanf(f, "%d_", &v); err != nil {
			t.Fatalf("bad migration name %s: %v", f, err)
		}
		up, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		down, err := os.ReadFile(strings.TrimSuffix(f, ".up.sql") + ".down.sql")
		if err != nil {
			t.Fatal(err)
		}
		out = append(out, migration{v, f, string(up), string(down)})
	}
	return out
}

func apply(t *testing.T, ctx context.Context, c *pgx.Conn, ms []migration) {
	t.Helper()
	for _, m := range ms {
		if _, err := c.Exec(ctx, m.up); err != nil {
			t.Fatalf("up %s: %v", m.name, err)
		}
	}
}

// rollback runs the down files of ms in reverse order.
func rollback(t *testing.T, ctx context.Context, c *pgx.Conn, ms []migration) {
	t.Helper()
	for i := len(ms) - 1; i >= 0; i-- {
		if _, err := c.Exec(ctx, ms[i].down); err != nil {
			t.Fatalf("down %s: %v", ms[i].name, err)
		}
	}
}

func skillsSnapshot(t *testing.T, ctx context.Context, c *pgx.Conn) []string {
	t.Helper()
	rows, err := c.Query(ctx, "SELECT row_to_json(s)::text FROM skills s ORDER BY id")
	if err != nil {
		t.Fatalf("snapshot: %v", err)
	}
	defer rows.Close()
	var out []string
	for rows.Next() {
		var s string
		if err := rows.Scan(&s); err != nil {
			t.Fatal(err)
		}
		out = append(out, s)
	}
	if err := rows.Err(); err != nil {
		t.Fatal(err)
	}
	return out
}

func equalSnap(a, b []string) bool {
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

func tableExists(t *testing.T, ctx context.Context, c *pgx.Conn, name string) bool {
	t.Helper()
	var ok bool
	err := c.QueryRow(ctx,
		`SELECT EXISTS (SELECT 1 FROM information_schema.tables
		 WHERE table_schema = current_schema() AND table_name = $1)`, name).Scan(&ok)
	if err != nil {
		t.Fatal(err)
	}
	return ok
}

func typeExists(t *testing.T, ctx context.Context, c *pgx.Conn, name string) bool {
	t.Helper()
	var ok bool
	err := c.QueryRow(ctx,
		`SELECT EXISTS (SELECT 1 FROM pg_type ty JOIN pg_namespace n ON n.oid = ty.typnamespace
		 WHERE n.nspname = current_schema() AND ty.typname = $1)`, name).Scan(&ok)
	if err != nil {
		t.Fatal(err)
	}
	return ok
}

func TestMigrationsApplyRollbackReapply(t *testing.T) {
	ctx, c := scratchConn(t)
	all := loadMigrations(t)

	var old, added []migration
	for _, m := range all {
		if m.version >= 9 && m.version <= 11 {
			added = append(added, m)
		} else if m.version < 9 {
			old = append(old, m)
		}
	}
	if len(added) != 3 {
		t.Fatalf("expected migrations 9-11, got %d", len(added))
	}

	apply(t, ctx, c, old)

	seed, err := os.ReadFile(filepath.Join("testdata", "skills_seed.sql"))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := c.Exec(ctx, string(seed)); err != nil {
		t.Fatalf("seed skills: %v", err)
	}
	before := skillsSnapshot(t, ctx, c)
	if len(before) != 3 {
		t.Fatalf("expected 3 seeded skills, got %d", len(before))
	}

	apply(t, ctx, c, added)
	for _, tbl := range []string{"users", "refresh_tokens", "password_reset_tokens", "user_skills"} {
		if !tableExists(t, ctx, c, tbl) {
			t.Errorf("table %s missing after up", tbl)
		}
	}
	if !equalSnap(before, skillsSnapshot(t, ctx, c)) {
		t.Error("skills changed after applying new migrations")
	}

	// Put some dependent data in, so the rollback must cope with it.
	var uid string
	if err := c.QueryRow(ctx,
		`INSERT INTO users (first_name, last_name, email, password_hash)
		 VALUES ('A', 'B', 'a@example.com', 'h') RETURNING id::text`).Scan(&uid); err != nil {
		t.Fatal(err)
	}
	if _, err := c.Exec(ctx,
		`INSERT INTO user_skills (user_id, skill_id, proficiency_level)
		 SELECT $1::uuid, id, 'beginner' FROM skills WHERE name = 'Go'`, uid); err != nil {
		t.Fatal(err)
	}

	rollback(t, ctx, c, added)
	for _, tbl := range []string{"users", "refresh_tokens", "password_reset_tokens", "user_skills"} {
		if tableExists(t, ctx, c, tbl) {
			t.Errorf("table %s still present after down", tbl)
		}
	}
	if typeExists(t, ctx, c, "proficiency_level") {
		t.Error("type proficiency_level still present after down")
	}
	if !equalSnap(before, skillsSnapshot(t, ctx, c)) {
		t.Error("skills changed after rolling back new migrations")
	}

	apply(t, ctx, c, added)
	if !tableExists(t, ctx, c, "user_skills") {
		t.Error("user_skills missing after re-apply")
	}
	if !equalSnap(before, skillsSnapshot(t, ctx, c)) {
		t.Error("skills changed after re-applying new migrations")
	}
}

type col struct {
	dataType string
	nullable string
}

func columns(t *testing.T, ctx context.Context, c *pgx.Conn, table string) map[string]col {
	t.Helper()
	rows, err := c.Query(ctx,
		`SELECT column_name, data_type, is_nullable FROM information_schema.columns
		 WHERE table_schema = current_schema() AND table_name = $1`, table)
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	out := map[string]col{}
	for rows.Next() {
		var n string
		var cl col
		if err := rows.Scan(&n, &cl.dataType, &cl.nullable); err != nil {
			t.Fatal(err)
		}
		out[n] = cl
	}
	return out
}

func TestSchemaShape(t *testing.T) {
	ctx, c := scratchConn(t)
	apply(t, ctx, c, loadMigrations(t))

	wantCols := map[string]map[string]col{
		"users": {
			"id": {"uuid", "NO"}, "first_name": {"character varying", "NO"},
			"last_name": {"character varying", "NO"}, "username": {"character varying", "YES"},
			"email": {"character varying", "NO"}, "password_hash": {"text", "NO"},
			"is_active": {"boolean", "NO"}, "email_verified_at": {"timestamp with time zone", "YES"},
			"last_login_at": {"timestamp with time zone", "YES"},
			"created_at":    {"timestamp with time zone", "NO"}, "updated_at": {"timestamp with time zone", "NO"},
		},
		"refresh_tokens": {
			"id": {"uuid", "NO"}, "user_id": {"uuid", "NO"}, "family_id": {"uuid", "NO"},
			"token_hash": {"bytea", "NO"}, "expires_at": {"timestamp with time zone", "NO"},
			"revoked_at": {"timestamp with time zone", "YES"}, "replaced_by": {"uuid", "YES"},
			"created_at": {"timestamp with time zone", "NO"},
		},
		"password_reset_tokens": {
			"id": {"uuid", "NO"}, "user_id": {"uuid", "NO"}, "token_hash": {"bytea", "NO"},
			"expires_at": {"timestamp with time zone", "NO"}, "used_at": {"timestamp with time zone", "YES"},
			"created_at": {"timestamp with time zone", "NO"},
		},
		"user_skills": {
			"id": {"uuid", "NO"}, "user_id": {"uuid", "NO"}, "skill_id": {"bigint", "NO"},
			"proficiency_level": {"USER-DEFINED", "NO"}, "years_of_experience": {"numeric", "YES"},
			"created_at": {"timestamp with time zone", "NO"}, "updated_at": {"timestamp with time zone", "NO"},
		},
	}
	for table, want := range wantCols {
		got := columns(t, ctx, c, table)
		if len(got) != len(want) {
			t.Errorf("%s: got %d columns, want %d", table, len(got), len(want))
		}
		for name, w := range want {
			if g, ok := got[name]; !ok {
				t.Errorf("%s.%s missing", table, name)
			} else if g != w {
				t.Errorf("%s.%s = %+v, want %+v", table, name, g, w)
			}
		}
	}

	// Unique indexes.
	wantUnique := []string{
		"users_email_lower_uidx", "users_username_lower_uidx",
		"refresh_tokens_token_hash_uidx", "password_reset_tokens_token_hash_uidx",
		"user_skills_user_skill_uniq",
	}
	for _, idx := range wantUnique {
		var unique bool
		err := c.QueryRow(ctx,
			`SELECT i.indisunique FROM pg_class ic
			 JOIN pg_index i ON i.indexrelid = ic.oid
			 JOIN pg_namespace n ON n.oid = ic.relnamespace
			 WHERE n.nspname = current_schema() AND ic.relname = $1`, idx).Scan(&unique)
		if err != nil || !unique {
			t.Errorf("unique index %s: unique=%v err=%v", idx, unique, err)
		}
	}

	// Foreign keys and their delete actions (c = cascade, r = restrict, a = no action).
	wantFK := []struct {
		table, column, refTable, action string
	}{
		{"refresh_tokens", "user_id", "users", "c"},
		{"refresh_tokens", "replaced_by", "refresh_tokens", "a"},
		{"password_reset_tokens", "user_id", "users", "c"},
		{"user_skills", "user_id", "users", "c"},
		{"user_skills", "skill_id", "skills", "r"},
	}
	for _, w := range wantFK {
		var action string
		err := c.QueryRow(ctx,
			`SELECT con.confdeltype::text FROM pg_constraint con
			 JOIN pg_class r ON r.oid = con.conrelid
			 JOIN pg_class f ON f.oid = con.confrelid
			 JOIN pg_namespace n ON n.oid = r.relnamespace
			 JOIN pg_attribute a ON a.attrelid = r.oid AND a.attnum = ANY (con.conkey)
			 WHERE con.contype = 'f' AND n.nspname = current_schema()
			   AND r.relname = $1 AND a.attname = $2 AND f.relname = $3`,
			w.table, w.column, w.refTable).Scan(&action)
		if err != nil {
			t.Errorf("fk %s.%s -> %s: %v", w.table, w.column, w.refTable, err)
		} else if action != w.action {
			t.Errorf("fk %s.%s delete action = %s, want %s", w.table, w.column, action, w.action)
		}
	}

	// proficiency_level enum values.
	rows, err := c.Query(ctx,
		`SELECT e.enumlabel FROM pg_enum e JOIN pg_type ty ON ty.oid = e.enumtypid
		 JOIN pg_namespace n ON n.oid = ty.typnamespace
		 WHERE n.nspname = current_schema() AND ty.typname = 'proficiency_level'
		 ORDER BY e.enumsortorder`)
	if err != nil {
		t.Fatal(err)
	}
	var labels []string
	for rows.Next() {
		var l string
		if err := rows.Scan(&l); err != nil {
			t.Fatal(err)
		}
		labels = append(labels, l)
	}
	rows.Close()
	if got := strings.Join(labels, ","); got != "beginner,intermediate,advanced,expert" {
		t.Errorf("proficiency_level = %s", got)
	}
}

func sqlState(err error) string {
	var pe *pgconn.PgError
	if errors.As(err, &pe) {
		return pe.Code
	}
	return ""
}

func TestConstraintsByInsert(t *testing.T) {
	ctx, c := scratchConn(t)
	apply(t, ctx, c, loadMigrations(t))

	if _, err := c.Exec(ctx, `INSERT INTO skills (name) VALUES ('Go')`); err != nil {
		t.Fatal(err)
	}
	var uid string
	if err := c.QueryRow(ctx,
		`INSERT INTO users (first_name, last_name, username, email, password_hash)
		 VALUES ('Ada', 'L', 'Ada', 'Ada@Example.com', 'hash') RETURNING id::text`).Scan(&uid); err != nil {
		t.Fatal(err)
	}

	const (
		uniqueViolation = "23505"
		checkViolation  = "23514"
		fkViolation     = "23503"
	)
	insertUser := `INSERT INTO users (first_name, last_name, username, email, password_hash) VALUES ($1,$2,$3,$4,$5)`
	failing := []struct {
		name string
		sql  string
		args []any
		code string
	}{
		{"duplicate email, case-insensitive", insertUser, []any{"X", "Y", nil, "ada@example.COM", "h"}, uniqueViolation},
		{"duplicate username, case-insensitive", insertUser, []any{"X", "Y", "ADA", "other@example.com", "h"}, uniqueViolation},
		{"blank first name", insertUser, []any{"  ", "Y", nil, "b1@example.com", "h"}, checkViolation},
		{"blank last name", insertUser, []any{"X", "", nil, "b2@example.com", "h"}, checkViolation},
		{"blank email", insertUser, []any{"X", "Y", nil, " ", "h"}, checkViolation},
		{"blank password hash", insertUser, []any{"X", "Y", nil, "b3@example.com", " "}, checkViolation},
		{"blank username", insertUser, []any{"X", "Y", "  ", "b4@example.com", "h"}, checkViolation},
		{"refresh token unknown user",
			`INSERT INTO refresh_tokens (user_id, family_id, token_hash, expires_at)
			 VALUES (gen_random_uuid(), gen_random_uuid(), '\x01', now())`, nil, fkViolation},
		{"password reset unknown user",
			`INSERT INTO password_reset_tokens (user_id, token_hash, expires_at)
			 VALUES (gen_random_uuid(), '\x01', now())`, nil, fkViolation},
		{"user skill unknown skill",
			`INSERT INTO user_skills (user_id, skill_id, proficiency_level) VALUES ($1::uuid, 999999, 'beginner')`,
			[]any{uid}, fkViolation},
		{"years above range",
			`INSERT INTO user_skills (user_id, skill_id, proficiency_level, years_of_experience)
			 SELECT $1::uuid, id, 'beginner', 80.1 FROM skills`, []any{uid}, checkViolation},
		{"years below range",
			`INSERT INTO user_skills (user_id, skill_id, proficiency_level, years_of_experience)
			 SELECT $1::uuid, id, 'beginner', -0.1 FROM skills`, []any{uid}, checkViolation},
	}
	for _, f := range failing {
		_, err := c.Exec(ctx, f.sql, f.args...)
		if got := sqlState(err); got != f.code {
			t.Errorf("%s: SQLSTATE %q (err=%v), want %s", f.name, got, err, f.code)
		}
	}

	// Refresh token happy path, duplicate hash, and token_hash uniqueness.
	if _, err := c.Exec(ctx,
		`INSERT INTO refresh_tokens (user_id, family_id, token_hash, expires_at)
		 VALUES ($1::uuid, gen_random_uuid(), '\x01', now())`, uid); err != nil {
		t.Fatal(err)
	}
	_, err := c.Exec(ctx,
		`INSERT INTO refresh_tokens (user_id, family_id, token_hash, expires_at)
		 VALUES ($1::uuid, gen_random_uuid(), '\x01', now())`, uid)
	if sqlState(err) != uniqueViolation {
		t.Errorf("duplicate refresh token hash: %v", err)
	}
	if _, err := c.Exec(ctx,
		`INSERT INTO password_reset_tokens (user_id, token_hash, expires_at)
		 VALUES ($1::uuid, '\x02', now())`, uid); err != nil {
		t.Fatal(err)
	}

	// Boundary values and a valid row; then a duplicate (user, skill) pair.
	for _, y := range []string{"0", "80"} {
		if _, err := c.Exec(ctx, `DELETE FROM user_skills`); err != nil {
			t.Fatal(err)
		}
		if _, err := c.Exec(ctx,
			`INSERT INTO user_skills (user_id, skill_id, proficiency_level, years_of_experience)
			 SELECT $1::uuid, id, 'expert', `+y+` FROM skills`, uid); err != nil {
			t.Errorf("years %s should be accepted: %v", y, err)
		}
	}
	_, err = c.Exec(ctx,
		`INSERT INTO user_skills (user_id, skill_id, proficiency_level) SELECT $1::uuid, id, 'beginner' FROM skills`, uid)
	if sqlState(err) != uniqueViolation {
		t.Errorf("duplicate user skill: %v", err)
	}
	_, err = c.Exec(ctx,
		`INSERT INTO user_skills (user_id, skill_id, proficiency_level) SELECT $1::uuid, id, 'guru' FROM skills`, uid)
	if err == nil {
		t.Error("invalid proficiency_level accepted")
	}

	// Deleting a skill that a user holds is restricted.
	_, err = c.Exec(ctx, `DELETE FROM skills WHERE name = 'Go'`)
	if sqlState(err) != "23001" { // restrict_violation
		t.Errorf("delete referenced skill: %v", err)
	}

	// updated_at trigger on user_skills.
	var before, after time.Time
	if err := c.QueryRow(ctx, `SELECT updated_at FROM user_skills`).Scan(&before); err != nil {
		t.Fatal(err)
	}
	if _, err := c.Exec(ctx, `SELECT pg_sleep(0.01)`); err != nil {
		t.Fatal(err)
	}
	if _, err := c.Exec(ctx, `UPDATE user_skills SET proficiency_level = 'advanced'`); err != nil {
		t.Fatal(err)
	}
	if err := c.QueryRow(ctx, `SELECT updated_at FROM user_skills`).Scan(&after); err != nil {
		t.Fatal(err)
	}
	if !after.After(before) {
		t.Error("user_skills.updated_at not bumped by trigger")
	}

	// Deleting the user cascades to dependants.
	if _, err := c.Exec(ctx, `DELETE FROM users WHERE id = $1::uuid`, uid); err != nil {
		t.Fatal(err)
	}
	for _, tbl := range []string{"user_skills", "refresh_tokens", "password_reset_tokens"} {
		var n int
		if err := c.QueryRow(ctx, "SELECT count(*) FROM "+tbl).Scan(&n); err != nil || n != 0 {
			t.Errorf("%s rows after user delete = %d (err=%v)", tbl, n, err)
		}
	}
}
