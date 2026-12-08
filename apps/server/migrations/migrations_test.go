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
			"skill_level": {"character varying", "NO"}, "locked": {"boolean", "NO"},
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

	if typeExists(t, ctx, c, "proficiency_level") {
		t.Error("type proficiency_level still present after migration 12")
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
			`INSERT INTO user_skills (user_id, skill_id) VALUES ($1::uuid, 999999)`,
			[]any{uid}, fkViolation},
		{"user skill unknown user",
			`INSERT INTO user_skills (user_id, skill_id) SELECT gen_random_uuid(), id FROM skills`,
			nil, fkViolation},
		{"invalid skill level",
			`INSERT INTO user_skills (user_id, skill_id, skill_level) SELECT $1::uuid, id, 'expert' FROM skills`,
			[]any{uid}, checkViolation},
		{"null skill level",
			`INSERT INTO user_skills (user_id, skill_id, skill_level) SELECT $1::uuid, id, NULL FROM skills`,
			[]any{uid}, "23502"},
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

	// Defaults on a valid row; then a duplicate (user, skill) pair.
	if _, err := c.Exec(ctx,
		`INSERT INTO user_skills (user_id, skill_id) SELECT $1::uuid, id FROM skills`, uid); err != nil {
		t.Fatal(err)
	}
	var level string
	var locked bool
	if err := c.QueryRow(ctx, `SELECT skill_level, locked FROM user_skills`).Scan(&level, &locked); err != nil {
		t.Fatal(err)
	}
	if level != "basic" || locked {
		t.Errorf("defaults = (%s, %v), want (basic, false)", level, locked)
	}
	_, err = c.Exec(ctx,
		`INSERT INTO user_skills (user_id, skill_id) SELECT $1::uuid, id FROM skills`, uid)
	if sqlState(err) != uniqueViolation {
		t.Errorf("duplicate user skill: %v", err)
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
	if _, err := c.Exec(ctx, `UPDATE user_skills SET skill_level = 'advanced'`); err != nil {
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

// Validates: Requirements 1.2, 1.3, 1.5-1.11
func TestMigration12LevelAndLock(t *testing.T) {
	ctx, c := scratchConn(t)
	all := loadMigrations(t)

	var upTo11 []migration
	var m12 migration
	for _, m := range all {
		switch {
		case m.version <= 11:
			upTo11 = append(upTo11, m)
		case m.version == 12:
			m12 = m
		}
	}
	if m12.name == "" {
		t.Fatal("migration 12 not found")
	}
	apply(t, ctx, c, upTo11)

	// One skill and one user per legacy level.
	legacy := []struct{ skill, level, wantUp string }{
		{"S-beginner", "beginner", "basic"},
		{"S-intermediate", "intermediate", "intermediate"},
		{"S-advanced", "advanced", "advanced"},
		{"S-expert", "expert", "advanced"},
	}
	var uid string
	if err := c.QueryRow(ctx,
		`INSERT INTO users (first_name, last_name, email, password_hash)
		 VALUES ('A', 'B', 'a@example.com', 'h') RETURNING id::text`).Scan(&uid); err != nil {
		t.Fatal(err)
	}
	for _, l := range legacy {
		if _, err := c.Exec(ctx, `INSERT INTO skills (name) VALUES ($1)`, l.skill); err != nil {
			t.Fatal(err)
		}
		if _, err := c.Exec(ctx,
			`INSERT INTO user_skills (user_id, skill_id, proficiency_level, years_of_experience)
			 SELECT $1::uuid, id, $3::proficiency_level, 3 FROM skills WHERE name = $2`,
			uid, l.skill, l.level); err != nil {
			t.Fatal(err)
		}
	}

	if _, err := c.Exec(ctx, m12.up); err != nil {
		t.Fatalf("up 12: %v", err)
	}

	levelOf := func(skill string) (string, bool) {
		var lvl string
		var locked bool
		err := c.QueryRow(ctx,
			`SELECT us.skill_level, us.locked FROM user_skills us JOIN skills s ON s.id = us.skill_id
			 WHERE s.name = $1`, skill).Scan(&lvl, &locked)
		if err != nil {
			t.Fatalf("read %s: %v", skill, err)
		}
		return lvl, locked
	}
	for _, l := range legacy {
		lvl, locked := levelOf(l.skill)
		if lvl != l.wantUp {
			t.Errorf("%s: skill_level = %s, want %s", l.level, lvl, l.wantUp)
		}
		if locked {
			t.Errorf("%s: locked = true after up, want false", l.level)
		}
	}

	cols := columns(t, ctx, c, "user_skills")
	for _, gone := range []string{"proficiency_level", "years_of_experience"} {
		if _, ok := cols[gone]; ok {
			t.Errorf("column %s still present after up", gone)
		}
	}
	if got := cols["skill_level"]; got != (col{"character varying", "NO"}) {
		t.Errorf("skill_level = %+v", got)
	}
	if got := cols["locked"]; got != (col{"boolean", "NO"}) {
		t.Errorf("locked = %+v", got)
	}
	if typeExists(t, ctx, c, "proficiency_level") {
		t.Error("type proficiency_level still present after up")
	}

	// Column defaults.
	var defLevel, defLocked string
	if err := c.QueryRow(ctx,
		`SELECT
		   (SELECT column_default FROM information_schema.columns
		     WHERE table_schema = current_schema() AND table_name = 'user_skills' AND column_name = 'skill_level'),
		   (SELECT column_default FROM information_schema.columns
		     WHERE table_schema = current_schema() AND table_name = 'user_skills' AND column_name = 'locked')`,
	).Scan(&defLevel, &defLocked); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(defLevel, "'basic'") || defLocked != "false" {
		t.Errorf("defaults = %q, %q", defLevel, defLocked)
	}

	// CHECK constraint: only the three levels.
	for _, bad := range []string{"beginner", "expert", "", "Basic"} {
		_, err := c.Exec(ctx, `UPDATE user_skills SET skill_level = $1`, bad)
		if sqlState(err) != "23514" {
			t.Errorf("skill_level %q: SQLSTATE %q, want 23514", bad, sqlState(err))
		}
	}
	for _, ok := range []string{"basic", "intermediate", "advanced"} {
		if _, err := c.Exec(ctx, `UPDATE user_skills SET skill_level = $1`, ok); err != nil {
			t.Errorf("skill_level %q rejected: %v", ok, err)
		}
	}

	// UNIQUE (user_id, skill_id).
	_, err := c.Exec(ctx,
		`INSERT INTO user_skills (user_id, skill_id) SELECT $1::uuid, id FROM skills WHERE name = 'S-expert'`, uid)
	if sqlState(err) != "23505" {
		t.Errorf("duplicate (user, skill): %v", err)
	}

	// Foreign keys: unknown user, unknown skill, restricted skill delete, cascading user delete.
	_, err = c.Exec(ctx,
		`INSERT INTO user_skills (user_id, skill_id) SELECT gen_random_uuid(), id FROM skills LIMIT 1`)
	if sqlState(err) != "23503" {
		t.Errorf("unknown user: %v", err)
	}
	_, err = c.Exec(ctx, `INSERT INTO user_skills (user_id, skill_id) VALUES ($1::uuid, 999999)`, uid)
	if sqlState(err) != "23503" {
		t.Errorf("unknown skill: %v", err)
	}
	_, err = c.Exec(ctx, `DELETE FROM skills WHERE name = 'S-expert'`)
	if sqlState(err) != "23001" {
		t.Errorf("delete referenced skill: %v", err)
	}

	// updated_at trigger survives the migration.
	var before, after time.Time
	if err := c.QueryRow(ctx,
		`SELECT us.updated_at FROM user_skills us JOIN skills s ON s.id = us.skill_id WHERE s.name = 'S-beginner'`,
	).Scan(&before); err != nil {
		t.Fatal(err)
	}
	if _, err := c.Exec(ctx, `SELECT pg_sleep(0.01)`); err != nil {
		t.Fatal(err)
	}
	if _, err := c.Exec(ctx, `UPDATE user_skills SET locked = TRUE`); err != nil {
		t.Fatal(err)
	}
	if err := c.QueryRow(ctx,
		`SELECT us.updated_at FROM user_skills us JOIN skills s ON s.id = us.skill_id WHERE s.name = 'S-beginner'`,
	).Scan(&after); err != nil {
		t.Fatal(err)
	}
	if !after.After(before) {
		t.Error("updated_at not bumped by trigger")
	}
	if _, err := c.Exec(ctx, `UPDATE user_skills SET locked = FALSE`); err != nil {
		t.Fatal(err)
	}

	// Down: restores columns and type, maps basic back to beginner.
	for _, l := range legacy {
		if _, err := c.Exec(ctx, `UPDATE user_skills us SET skill_level = $2
			FROM skills s WHERE s.id = us.skill_id AND s.name = $1`, l.skill, l.wantUp); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := c.Exec(ctx, m12.down); err != nil {
		t.Fatalf("down 12: %v", err)
	}
	wantDown := map[string]string{
		"S-beginner": "beginner", "S-intermediate": "intermediate",
		"S-advanced": "advanced", "S-expert": "advanced",
	}
	for skill, want := range wantDown {
		var got string
		var years *float64
		err := c.QueryRow(ctx,
			`SELECT us.proficiency_level::text, us.years_of_experience::float8
			 FROM user_skills us JOIN skills s ON s.id = us.skill_id WHERE s.name = $1`, skill).Scan(&got, &years)
		if err != nil {
			t.Fatalf("read %s after down: %v", skill, err)
		}
		if got != want {
			t.Errorf("%s: proficiency_level = %s, want %s", skill, got, want)
		}
		if years != nil {
			t.Errorf("%s: years_of_experience = %v, want NULL", skill, *years)
		}
	}
	cols = columns(t, ctx, c, "user_skills")
	for _, gone := range []string{"skill_level", "locked"} {
		if _, ok := cols[gone]; ok {
			t.Errorf("column %s still present after down", gone)
		}
	}
	if !typeExists(t, ctx, c, "proficiency_level") {
		t.Error("type proficiency_level missing after down")
	}
	_, err = c.Exec(ctx, `UPDATE user_skills SET years_of_experience = 81`)
	if sqlState(err) != "23514" {
		t.Errorf("years range check not restored: %v", err)
	}
}

// Validates: Requirements 1.1, 1.2, 1.3, 1.5
func TestMigration15LanguageSlug(t *testing.T) {
	ctx, c := scratchConn(t)
	all := loadMigrations(t)

	var upTo14 []migration
	var m15 migration
	for _, m := range all {
		switch {
		case m.version <= 14:
			upTo14 = append(upTo14, m)
		case m.version == 15:
			m15 = m
		}
	}
	if m15.name == "" {
		t.Fatal("migration 15 not found")
	}
	apply(t, ctx, c, upTo14)
	if _, err := c.Exec(ctx, `INSERT INTO skills (name) VALUES ('Existing')`); err != nil {
		t.Fatal(err)
	}
	before := skillsSnapshot(t, ctx, c)

	if _, err := c.Exec(ctx, m15.up); err != nil {
		t.Fatalf("up 15: %v", err)
	}

	// The column is nullable text, and existing rows have NULL.
	if got := columns(t, ctx, c, "skills")["language_slug"]; got != (col{"text", "YES"}) {
		t.Errorf("language_slug = %+v, want text nullable", got)
	}
	var n int
	if err := c.QueryRow(ctx, `SELECT count(*) FROM skills WHERE language_slug IS NOT NULL`).Scan(&n); err != nil || n != 0 {
		t.Errorf("existing rows with slug = %d (err=%v)", n, err)
	}

	insert := `INSERT INTO skills (name, language_slug) VALUES ($1, $2)`

	// Valid slugs, including every allowed punctuation character.
	for i, slug := range []string{"go", "javascript", "c++", "c#", "a_b-c9"} {
		if _, err := c.Exec(ctx, insert, fmt.Sprintf("valid-%d", i), slug); err != nil {
			t.Errorf("valid slug %q rejected: %v", slug, err)
		}
	}

	// Invalid slugs fail the CHECK constraint.
	for i, slug := range []string{"Go", "has space", "", "dot.ted", "new\nline", "ünï"} {
		_, err := c.Exec(ctx, insert, fmt.Sprintf("invalid-%d", i), slug)
		if sqlState(err) != "23514" {
			t.Errorf("invalid slug %q: SQLSTATE %q (err=%v), want 23514", slug, sqlState(err), err)
		}
	}

	// A duplicate non-null slug fails the unique index.
	_, err := c.Exec(ctx, insert, "dup", "go")
	if sqlState(err) != "23505" {
		t.Errorf("duplicate slug: SQLSTATE %q (err=%v), want 23505", sqlState(err), err)
	}

	// Two NULL slugs are allowed.
	for _, name := range []string{"null-1", "null-2"} {
		if _, err := c.Exec(ctx, `INSERT INTO skills (name) VALUES ($1)`, name); err != nil {
			t.Errorf("NULL slug for %s rejected: %v", name, err)
		}
	}

	// Down removes the column, the constraint and the index.
	if _, err := c.Exec(ctx, `DELETE FROM skills WHERE name <> 'Existing'`); err != nil {
		t.Fatal(err)
	}
	if _, err := c.Exec(ctx, m15.down); err != nil {
		t.Fatalf("down 15: %v", err)
	}
	if _, ok := columns(t, ctx, c, "skills")["language_slug"]; ok {
		t.Error("language_slug still present after down")
	}
	var leftovers int
	if err := c.QueryRow(ctx,
		`SELECT (SELECT count(*) FROM pg_class ic JOIN pg_namespace n ON n.oid = ic.relnamespace
		          WHERE n.nspname = current_schema() AND ic.relname = 'skills_language_slug_uidx')
		      + (SELECT count(*) FROM pg_constraint WHERE conname = 'skills_language_slug_format'
		          AND connamespace = current_schema()::regnamespace)`).Scan(&leftovers); err != nil {
		t.Fatal(err)
	}
	if leftovers != 0 {
		t.Errorf("%d index/constraint objects left after down", leftovers)
	}
	if !equalSnap(before, skillsSnapshot(t, ctx, c)) {
		t.Error("skills changed after up/down round trip")
	}

	// Re-apply works after the rollback.
	if _, err := c.Exec(ctx, m15.up); err != nil {
		t.Fatalf("re-apply up 15: %v", err)
	}
}

// Validates: Requirements 8.2, 8.6
func TestMigration16ConceptsSupportedOrder(t *testing.T) {
	ctx, c := scratchConn(t)
	all := loadMigrations(t)

	var upTo15 []migration
	var m16 migration
	for _, m := range all {
		switch {
		case m.version <= 15:
			upTo15 = append(upTo15, m)
		case m.version == 16:
			m16 = m
		}
	}
	if m16.name == "" {
		t.Fatal("migration 16 not found")
	}
	apply(t, ctx, c, upTo15)

	insert := `INSERT INTO programming_concepts (code, name, slug, description, level, category)
		VALUES ($1, 'N', $2, 'D', 'basic', 'cat')`
	if _, err := c.Exec(ctx, insert, "prog.basic.loops", "loops"); err != nil {
		t.Fatal(err)
	}
	// Old schema: (level, slug) is unique across catalogues.
	if _, err := c.Exec(ctx, insert, "react.basic.loops", "loops"); sqlState(err) != "23514" {
		t.Errorf("pre-migration non-prog code: SQLSTATE %q, want 23514", sqlState(err))
	}

	if _, err := c.Exec(ctx, m16.up); err != nil {
		t.Fatalf("up 16: %v", err)
	}

	// Existing rows keep valid defaults.
	var cat string
	var supported []string
	var order int
	if err := c.QueryRow(ctx,
		`SELECT catalogue, supported, learning_order FROM programming_concepts WHERE code = 'prog.basic.loops'`,
	).Scan(&cat, &supported, &order); err != nil {
		t.Fatal(err)
	}
	if cat != "programming" || len(supported) != 1 || supported[0] != "*" || order != 0 {
		t.Errorf("defaults = %q %v %d", cat, supported, order)
	}

	// Skill rows insert, including the same (level, slug) as a programming row.
	skillInsert := `INSERT INTO programming_concepts (code, name, slug, description, level, category, catalogue, supported, learning_order)
		VALUES ($1, 'N', $2, 'D', 'basic', 'cat', $3, $4, $5)`
	if _, err := c.Exec(ctx, skillInsert, "react.basic.loops", "loops", "react", []string{"react"}, 10); err != nil {
		t.Errorf("skill row rejected: %v", err)
	}
	if _, err := c.Exec(ctx, skillInsert, "c++.basic.templates", "templates", "c++", []string{"c++"}, 1); err != nil {
		t.Errorf("c++ code rejected: %v", err)
	}
	// Unique within a catalogue, and code stays globally unique.
	if _, err := c.Exec(ctx, skillInsert, "react.advanced.loops", "loops", "react", []string{"react"}, 1); sqlState(err) != "23505" {
		t.Errorf("duplicate (catalogue, level, slug): %v", err)
	}
	if _, err := c.Exec(ctx, skillInsert, "prog.basic.loops", "loops", "vue", []string{"react"}, 1); sqlState(err) != "23505" {
		t.Errorf("duplicate code: %v", err)
	}

	// Malformed codes and bad values are still rejected.
	bad := []struct {
		name, code, slug string
		supported        []string
		order            int
	}{
		{"uppercase code", "React.basic.x", "x", []string{"react"}, 1},
		{"no dot segment", "react", "react", []string{"react"}, 1},
		{"space in prefix", "re act.basic.x", "x", []string{"react"}, 1},
		{"empty segment", "react..x", "x", []string{"react"}, 1},
		{"trailing dash segment", "react.basic.x-", "x-", []string{"react"}, 1},
		{"code not ending with slug", "react.basic.y", "x", []string{"react"}, 1},
		{"empty supported", "react.basic.z", "z", []string{}, 1},
		{"negative order", "react.basic.w", "w", []string{"react"}, -1},
	}
	for _, b := range bad {
		_, err := c.Exec(ctx, skillInsert, b.code, b.slug, "react", b.supported, b.order)
		if sqlState(err) != "23514" {
			t.Errorf("%s: SQLSTATE %q (err=%v), want 23514", b.name, sqlState(err), err)
		}
	}

	// Down removes skill rows and restores the old schema.
	if _, err := c.Exec(ctx, m16.down); err != nil {
		t.Fatalf("down 16: %v", err)
	}
	var n int
	if err := c.QueryRow(ctx, `SELECT count(*) FROM programming_concepts`).Scan(&n); err != nil || n != 1 {
		t.Errorf("rows after down = %d (err=%v), want 1", n, err)
	}
	cols := columns(t, ctx, c, "programming_concepts")
	for _, gone := range []string{"catalogue", "supported", "learning_order"} {
		if _, ok := cols[gone]; ok {
			t.Errorf("column %s still present after down", gone)
		}
	}
	if _, err := c.Exec(ctx, insert, "react.basic.loops", "loops"); sqlState(err) != "23514" {
		t.Errorf("non-prog code after down: SQLSTATE %q, want 23514", sqlState(err))
	}
	if _, err := c.Exec(ctx, insert, "prog.intermediate.loops", "loops"); sqlState(err) != "23505" {
		t.Errorf("(level, slug) unique after down: SQLSTATE %q, want 23505", sqlState(err))
	}

	// Re-apply works after the rollback.
	if _, err := c.Exec(ctx, m16.up); err != nil {
		t.Fatalf("re-apply up 16: %v", err)
	}
}

// Validates: Requirements 7.6, 7.7, 12.7
func TestMigration18TaskCompletedAt(t *testing.T) {
	ctx, c := scratchConn(t)
	all := loadMigrations(t)

	var upTo17 []migration
	var m18 migration
	for _, m := range all {
		switch {
		case m.version <= 17:
			upTo17 = append(upTo17, m)
		case m.version == 18:
			m18 = m
		}
	}
	if m18.name == "" {
		t.Fatal("migration 18 not found")
	}
	apply(t, ctx, c, upTo17)

	fixture, err := os.ReadFile(filepath.Join("testdata", "user_path_tasks_backfill.sql"))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := c.Exec(ctx, string(fixture)); err != nil {
		t.Fatalf("load fixture: %v", err)
	}

	type row struct {
		completed   bool
		completedAt *time.Time
		updatedAt   time.Time
	}
	read := func(withCompletedAt bool) map[string]row {
		sel := "NULL::timestamptz"
		if withCompletedAt {
			sel = "t.completed_at"
		}
		rows, err := c.Query(ctx,
			`SELECT pc.slug, t.completed, `+sel+`, t.updated_at
			 FROM user_path_tasks t JOIN programming_concepts pc ON pc.id = t.concept_id`)
		if err != nil {
			t.Fatal(err)
		}
		defer rows.Close()
		out := map[string]row{}
		for rows.Next() {
			var slug string
			var r row
			if err := rows.Scan(&slug, &r.completed, &r.completedAt, &r.updatedAt); err != nil {
				t.Fatal(err)
			}
			out[slug] = r
		}
		if err := rows.Err(); err != nil {
			t.Fatal(err)
		}
		return out
	}
	before := read(false)
	if len(before) != 3 {
		t.Fatalf("fixture rows = %d, want 3", len(before))
	}

	// Up: nullable column, backfill, check constraint.
	if _, err := c.Exec(ctx, m18.up); err != nil {
		t.Fatalf("up 18: %v", err)
	}
	if got := columns(t, ctx, c, "user_path_tasks")["completed_at"]; got != (col{"timestamp with time zone", "YES"}) {
		t.Errorf("completed_at = %+v, want timestamptz nullable", got)
	}
	after := read(true)
	for slug, b := range before {
		a := after[slug]
		if !a.updatedAt.Equal(b.updatedAt) {
			t.Errorf("%s: updated_at changed by backfill: %v -> %v", slug, b.updatedAt, a.updatedAt)
		}
		switch {
		case b.completed && (a.completedAt == nil || !a.completedAt.Equal(b.updatedAt)):
			t.Errorf("%s: completed_at = %v, want %v", slug, a.completedAt, b.updatedAt)
		case !b.completed && a.completedAt != nil:
			t.Errorf("%s: completed_at = %v for an open task, want NULL", slug, a.completedAt)
		}
	}

	// The trigger is active again after the backfill.
	if _, err := c.Exec(ctx, `SELECT pg_sleep(0.01)`); err != nil {
		t.Fatal(err)
	}
	if _, err := c.Exec(ctx, `UPDATE user_path_tasks SET completed = FALSE, completed_at = NULL WHERE completed`); err != nil {
		t.Fatal(err)
	}
	for slug, r := range read(true) {
		if before[slug].completed && !r.updatedAt.After(before[slug].updatedAt) {
			t.Errorf("%s: updated_at trigger not restored", slug)
		}
	}

	// Check constraint: an open task cannot carry a completion time.
	_, err = c.Exec(ctx, `UPDATE user_path_tasks SET completed = FALSE, completed_at = now() WHERE true`)
	if sqlState(err) != "23514" {
		t.Errorf("open task with completed_at: SQLSTATE %q (err=%v), want 23514", sqlState(err), err)
	}
	if _, err := c.Exec(ctx, `UPDATE user_path_tasks SET completed = TRUE, completed_at = now() WHERE true`); err != nil {
		t.Errorf("completed task with completed_at rejected: %v", err)
	}
	if _, err := c.Exec(ctx, `UPDATE user_path_tasks SET completed = TRUE, completed_at = NULL WHERE true`); err != nil {
		t.Errorf("completed task without completed_at rejected: %v", err)
	}

	// Down: column and constraint are gone, rows are kept.
	if _, err := c.Exec(ctx, m18.down); err != nil {
		t.Fatalf("down 18: %v", err)
	}
	if _, ok := columns(t, ctx, c, "user_path_tasks")["completed_at"]; ok {
		t.Error("completed_at still present after down")
	}
	var leftovers, n int
	if err := c.QueryRow(ctx,
		`SELECT count(*) FROM pg_constraint
		 WHERE conname = 'user_path_tasks_completed_at_consistent'
		   AND connamespace = current_schema()::regnamespace`).Scan(&leftovers); err != nil {
		t.Fatal(err)
	}
	if leftovers != 0 {
		t.Error("check constraint still present after down")
	}
	if err := c.QueryRow(ctx, `SELECT count(*) FROM user_path_tasks`).Scan(&n); err != nil || n != 3 {
		t.Errorf("rows after down = %d (err=%v), want 3", n, err)
	}

	// Re-apply works after the rollback.
	if _, err := c.Exec(ctx, m18.up); err != nil {
		t.Fatalf("re-apply up 18: %v", err)
	}
}

// Validates: Requirements 1.5, 1.6, 1.7
func TestMigration19ConceptSnippets(t *testing.T) {
	ctx, c := scratchConn(t)
	all := loadMigrations(t)

	var upTo18 []migration
	var m19 migration
	for _, m := range all {
		switch {
		case m.version <= 18:
			upTo18 = append(upTo18, m)
		case m.version == 19:
			m19 = m
		}
	}
	if m19.name == "" {
		t.Fatal("migration 19 not found")
	}
	apply(t, ctx, c, upTo18)
	if tableExists(t, ctx, c, "concept_snippets") {
		t.Fatal("concept_snippets present before migration 19")
	}

	if _, err := c.Exec(ctx, m19.up); err != nil {
		t.Fatalf("up 19: %v", err)
	}

	want := map[string]col{
		"id": {"bigint", "NO"}, "concept_id": {"bigint", "NO"}, "language": {"text", "NO"},
		"code": {"text", "NO"}, "description": {"text", "NO"},
		"created_at": {"timestamp with time zone", "NO"}, "updated_at": {"timestamp with time zone", "NO"},
	}
	got := columns(t, ctx, c, "concept_snippets")
	if len(got) != len(want) {
		t.Errorf("got %d columns, want %d", len(got), len(want))
	}
	for name, w := range want {
		if g, ok := got[name]; !ok {
			t.Errorf("concept_snippets.%s missing", name)
		} else if g != w {
			t.Errorf("concept_snippets.%s = %+v, want %+v", name, g, w)
		}
	}

	// Foreign key to programming_concepts with ON DELETE CASCADE.
	var action string
	if err := c.QueryRow(ctx,
		`SELECT con.confdeltype::text FROM pg_constraint con
		 JOIN pg_class r ON r.oid = con.conrelid
		 JOIN pg_class f ON f.oid = con.confrelid
		 JOIN pg_namespace n ON n.oid = r.relnamespace
		 JOIN pg_attribute a ON a.attrelid = r.oid AND a.attnum = ANY (con.conkey)
		 WHERE con.contype = 'f' AND n.nspname = current_schema()
		   AND r.relname = 'concept_snippets' AND a.attname = 'concept_id'
		   AND f.relname = 'programming_concepts'`).Scan(&action); err != nil {
		t.Fatalf("foreign key: %v", err)
	}
	if action != "c" {
		t.Errorf("fk delete action = %s, want c", action)
	}

	var cid int64
	if err := c.QueryRow(ctx,
		`INSERT INTO programming_concepts (code, name, slug, description, level, category)
		 VALUES ('prog.basic.loops', 'N', 'loops', 'D', 'basic', 'cat') RETURNING id`).Scan(&cid); err != nil {
		t.Fatal(err)
	}

	insert := `INSERT INTO concept_snippets (concept_id, language, code, description) VALUES ($1, $2, $3, $4)`
	for _, lang := range []string{"go", "c++", "c#", "a_b-c9"} {
		if _, err := c.Exec(ctx, insert, cid, lang, "x := 1", "d"); err != nil {
			t.Errorf("valid language %q rejected: %v", lang, err)
		}
	}

	failing := []struct {
		name string
		args []any
		code string
	}{
		{"duplicate (concept, language)", []any{cid, "go", "y", "d"}, "23505"},
		{"unknown concept", []any{cid + 1000, "rust", "y", "d"}, "23503"},
		{"blank code", []any{cid, "rust", "  \n", "d"}, "23514"},
		{"blank description", []any{cid, "rust", "y", " "}, "23514"},
		{"uppercase language", []any{cid, "Go2", "y", "d"}, "23514"},
		{"language with space", []any{cid, "has space", "y", "d"}, "23514"},
		{"empty language", []any{cid, "", "y", "d"}, "23514"},
	}
	for _, f := range failing {
		_, err := c.Exec(ctx, insert, f.args...)
		if got := sqlState(err); got != f.code {
			t.Errorf("%s: SQLSTATE %q (err=%v), want %s", f.name, got, err, f.code)
		}
	}

	// updated_at trigger.
	var before, after time.Time
	if err := c.QueryRow(ctx, `SELECT updated_at FROM concept_snippets WHERE language = 'go'`).Scan(&before); err != nil {
		t.Fatal(err)
	}
	if _, err := c.Exec(ctx, `SELECT pg_sleep(0.01)`); err != nil {
		t.Fatal(err)
	}
	if _, err := c.Exec(ctx, `UPDATE concept_snippets SET code = 'z := 2' WHERE language = 'go'`); err != nil {
		t.Fatal(err)
	}
	if err := c.QueryRow(ctx, `SELECT updated_at FROM concept_snippets WHERE language = 'go'`).Scan(&after); err != nil {
		t.Fatal(err)
	}
	if !after.After(before) {
		t.Error("concept_snippets.updated_at not bumped by trigger")
	}

	// Deleting the concept cascades to its snippets.
	if _, err := c.Exec(ctx, `DELETE FROM programming_concepts WHERE id = $1`, cid); err != nil {
		t.Fatal(err)
	}
	var n int
	if err := c.QueryRow(ctx, `SELECT count(*) FROM concept_snippets`).Scan(&n); err != nil || n != 0 {
		t.Errorf("snippets after concept delete = %d (err=%v), want 0", n, err)
	}

	// Down drops only the table; other tables stay.
	if _, err := c.Exec(ctx, m19.down); err != nil {
		t.Fatalf("down 19: %v", err)
	}
	if tableExists(t, ctx, c, "concept_snippets") {
		t.Error("concept_snippets still present after down")
	}
	for _, tbl := range []string{"programming_concepts", "concept_tasks", "user_path_tasks"} {
		if !tableExists(t, ctx, c, tbl) {
			t.Errorf("table %s missing after down 19", tbl)
		}
	}

	// Re-apply works after the rollback.
	if _, err := c.Exec(ctx, m19.up); err != nil {
		t.Fatalf("re-apply up 19: %v", err)
	}
}

// Validates: Requirements 13.1, 13.2, 13.3, 13.4, 13.5
func TestMigration20TaskSubmissions(t *testing.T) {
	ctx, c := scratchConn(t)
	all := loadMigrations(t)
	var upTo19 []migration
	var m20 migration
	for _, m := range all {
		switch {
		case m.version <= 19:
			upTo19 = append(upTo19, m)
		case m.version == 20:
			m20 = m
		}
	}
	if m20.name == "" {
		t.Fatal("migration 20 not found")
	}
	apply(t, ctx, c, upTo19)
	if tableExists(t, ctx, c, "task_submissions") {
		t.Fatal("task_submissions present before migration 20")
	}
	if _, err := c.Exec(ctx, m20.up); err != nil {
		t.Fatalf("up 20: %v", err)
	}

	want := map[string]col{
		"id": {"bigint", "NO"}, "user_id": {"uuid", "NO"}, "path_id": {"bigint", "NO"},
		"task_id": {"bigint", "NO"}, "concept_id": {"bigint", "NO"}, "language": {"text", "NO"},
		"code": {"text", "NO"}, "status": {"text", "NO"},
		"created_at": {"timestamp with time zone", "NO"},
	}
	got := columns(t, ctx, c, "task_submissions")
	if len(got) != len(want) {
		t.Errorf("got %d columns, want %d", len(got), len(want))
	}
	for name, w := range want {
		if g, ok := got[name]; !ok {
			t.Errorf("task_submissions.%s missing", name)
		} else if g != w {
			t.Errorf("task_submissions.%s = %+v, want %+v", name, g, w)
		}
	}

	// Foreign key to user_path_tasks with ON DELETE CASCADE.
	var action string
	if err := c.QueryRow(ctx,
		`SELECT con.confdeltype::text FROM pg_constraint con
		 JOIN pg_class r ON r.oid = con.conrelid
		 JOIN pg_class f ON f.oid = con.confrelid
		 JOIN pg_namespace n ON n.oid = r.relnamespace
		 JOIN pg_attribute a ON a.attrelid = r.oid AND a.attnum = ANY (con.conkey)
		 WHERE con.contype = 'f' AND n.nspname = current_schema()
		   AND r.relname = 'task_submissions' AND a.attname = 'task_id'
		   AND f.relname = 'user_path_tasks'`).Scan(&action); err != nil {
		t.Fatalf("foreign key: %v", err)
	}
	if action != "c" {
		t.Errorf("fk delete action = %s, want c", action)
	}

	var uid string
	if err := c.QueryRow(ctx,
		`INSERT INTO users (first_name, last_name, email, password_hash)
		 VALUES ('A', 'B', 'sub@example.com', 'h') RETURNING id::text`).Scan(&uid); err != nil {
		t.Fatal(err)
	}
	var skillID, cid, pathID, taskID int64
	if err := c.QueryRow(ctx,
		`INSERT INTO skills (name) VALUES ('Go') RETURNING id`).Scan(&skillID); err != nil {
		t.Fatal(err)
	}
	if err := c.QueryRow(ctx,
		`INSERT INTO programming_concepts (code, name, slug, description, level, category)
		 VALUES ('prog.basic.loops', 'N', 'loops', 'D', 'basic', 'cat') RETURNING id`).Scan(&cid); err != nil {
		t.Fatal(err)
	}
	if err := c.QueryRow(ctx,
		`INSERT INTO user_path (user_id, skill_id) VALUES ($1::uuid, $2) RETURNING id`, uid, skillID).Scan(&pathID); err != nil {
		t.Fatal(err)
	}
	if err := c.QueryRow(ctx,
		`INSERT INTO user_path_tasks (path_id, concept_id) VALUES ($1, $2) RETURNING id`, pathID, cid).Scan(&taskID); err != nil {
		t.Fatal(err)
	}

	insert := `INSERT INTO task_submissions (user_id, path_id, task_id, concept_id, language, code, status)
	           VALUES ($1::uuid, $2, $3, $4, $5, $6, $7)`
	// Default status is pending.
	var status string
	if err := c.QueryRow(ctx,
		`INSERT INTO task_submissions (user_id, path_id, task_id, concept_id, language, code)
		 VALUES ($1::uuid, $2, $3, $4, 'go', 'x := 1') RETURNING status`,
		uid, pathID, taskID, cid).Scan(&status); err != nil || status != "pending" {
		t.Fatalf("default status = %q (err=%v), want pending", status, err)
	}
	for _, s := range []string{"pending", "verified", "rejected"} {
		if _, err := c.Exec(ctx, insert, uid, pathID, taskID, cid, "go", "x := 1", s); err != nil {
			t.Errorf("status %q rejected: %v", s, err)
		}
	}
	failing := []struct {
		name string
		args []any
		code string
	}{
		{"invalid status", []any{uid, pathID, taskID, cid, "go", "x", "approved"}, "23514"},
		{"blank code", []any{uid, pathID, taskID, cid, "go", " \n", "pending"}, "23514"},
		{"blank language", []any{uid, pathID, taskID, cid, " ", "x", "pending"}, "23514"},
		{"unknown task", []any{uid, pathID, taskID + 1000, cid, "go", "x", "pending"}, "23503"},
	}
	for _, f := range failing {
		_, err := c.Exec(ctx, insert, f.args...)
		if got := sqlState(err); got != f.code {
			t.Errorf("%s: SQLSTATE %q (err=%v), want %s", f.name, got, err, f.code)
		}
	}

	// Deleting the task cascades to its submissions.
	if _, err := c.Exec(ctx, `DELETE FROM user_path_tasks WHERE id = $1`, taskID); err != nil {
		t.Fatal(err)
	}
	var n int
	if err := c.QueryRow(ctx, `SELECT count(*) FROM task_submissions`).Scan(&n); err != nil || n != 0 {
		t.Errorf("submissions after task delete = %d (err=%v), want 0", n, err)
	}

	// Down drops only the table.
	if _, err := c.Exec(ctx, m20.down); err != nil {
		t.Fatalf("down 20: %v", err)
	}
	if tableExists(t, ctx, c, "task_submissions") {
		t.Error("task_submissions still present after down")
	}
	for _, tbl := range []string{"users", "user_path", "user_path_tasks"} {
		if !tableExists(t, ctx, c, tbl) {
			t.Errorf("table %s missing after down 20", tbl)
		}
	}
	if _, err := c.Exec(ctx, m20.up); err != nil {
		t.Fatalf("re-apply up 20: %v", err)
	}
}
