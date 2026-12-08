package learningpaths_test

import (
	"context"
	"testing"
	"time"

	"github.com/edwindijas/go-beyond-your-stack/apps/server/features/learning_paths/db"
	"github.com/edwindijas/go-beyond-your-stack/apps/server/features/learning_paths/repositories"
)

func TestDashboardQueries(t *testing.T) {
	f := setup(t)
	ctx := context.Background()
	repo := repositories.New(f.pool)

	var owner, other string
	if err := f.pool.QueryRow(ctx, `SELECT $1::uuid::text`, f.owner).Scan(&owner); err != nil {
		t.Fatal(err)
	}
	if err := f.pool.QueryRow(ctx, `SELECT $1::uuid::text`, f.other).Scan(&other); err != nil {
		t.Fatal(err)
	}

	// An empty user: no paths, no days.
	if got, err := repo.ListPathStats(ctx, owner); err != nil || len(got) != 0 {
		t.Fatalf("empty stats = %v, %v", got, err)
	}
	if got, err := repo.ListLearningDays(ctx, owner, "UTC"); err != nil || len(got) != 0 {
		t.Fatalf("empty days = %v, %v", got, err)
	}

	p, err := repo.CreatePathWithTasks(ctx, owner, f.skillID, []int64{f.concept1, f.concept2})
	if err != nil {
		t.Fatal(err)
	}
	// A path with no tasks must still be listed.
	var emptySkill int64
	if err := f.pool.QueryRow(ctx, `INSERT INTO skills (name) VALUES ('Rust') RETURNING id`).Scan(&emptySkill); err != nil {
		t.Fatal(err)
	}
	if _, err := f.q.CreateUserPath(ctx, db.CreateUserPathParams{UserID: f.owner, SkillID: emptySkill}); err != nil {
		t.Fatal(err)
	}
	// The other user has a path with a completed task that must never show up.
	op, err := repo.CreatePathWithTasks(ctx, other, f.skillID, []int64{f.concept1})
	if err != nil {
		t.Fatal(err)
	}
	_ = op

	// Tasks are only created through concept_tasks, so add them directly.
	var t1, t2, o1 int64
	ins := func(path, concept int64, dst *int64) {
		t.Helper()
		if err := f.pool.QueryRow(ctx, `INSERT INTO user_path_tasks (path_id, concept_id, sequence) VALUES ($1,$2,$3) RETURNING id`,
			path, concept, concept).Scan(dst); err != nil {
			t.Fatal(err)
		}
	}
	ins(p.ID, f.concept1, &t1)
	ins(p.ID, f.concept2, &t2)
	ins(op.ID, f.concept1, &o1)

	// Before any completion.
	stats, err := repo.ListPathStats(ctx, owner)
	if err != nil || len(stats) != 2 {
		t.Fatalf("stats = %v, %v", stats, err)
	}
	for _, s := range stats {
		if s.ID == p.ID {
			if s.TotalTasks != 2 || s.CompletedTasks != 0 || s.LastCompletedAt != nil || s.NextTaskID == nil || *s.NextTaskID != t1 {
				t.Fatalf("open path = %+v", s)
			}
		} else if s.TotalTasks != 0 || s.NextTaskID != nil {
			t.Fatalf("task-less path = %+v", s)
		}
	}

	// Complete t1 through the repository, then move its completion time so the
	// local day depends on the time zone: 2024-05-14 23:30 UTC.
	if err := repo.SetTaskCompleted(ctx, owner, p.ID, t1, true); err != nil {
		t.Fatal(err)
	}
	at := time.Date(2024, 5, 14, 23, 30, 0, 0, time.UTC)
	set := func(id int64, ts time.Time) {
		t.Helper()
		if _, err := f.pool.Exec(ctx, `UPDATE user_path_tasks SET completed_at = $2 WHERE id = $1`, id, ts); err != nil {
			t.Fatal(err)
		}
	}
	set(t1, at)
	// The other user's completion is on yet another day.
	if err := repo.SetTaskCompleted(ctx, other, op.ID, o1, true); err != nil {
		t.Fatal(err)
	}
	set(o1, time.Date(2024, 1, 1, 12, 0, 0, 0, time.UTC))

	stats, _ = repo.ListPathStats(ctx, owner)
	for _, s := range stats {
		if s.ID != p.ID {
			continue
		}
		if s.CompletedTasks != 1 || s.LastCompletedAt == nil || !s.LastCompletedAt.Equal(at) || s.NextTaskID == nil || *s.NextTaskID != t2 {
			t.Fatalf("progressed path = %+v", s)
		}
	}

	days := func(user, tz string) []string {
		t.Helper()
		got, err := repo.ListLearningDays(ctx, user, tz)
		if err != nil {
			t.Fatal(err)
		}
		out := make([]string, len(got))
		for i, d := range got {
			out[i] = d.Format("2006-01-02")
		}
		return out
	}
	if got := days(owner, "UTC"); len(got) != 1 || got[0] != "2024-05-14" {
		t.Fatalf("UTC days = %v", got)
	}
	if got := days(owner, "Europe/Berlin"); len(got) != 1 || got[0] != "2024-05-15" { // 01:30 local
		t.Fatalf("Berlin days = %v", got)
	}
	if got := days(owner, "America/Los_Angeles"); len(got) != 1 || got[0] != "2024-05-14" {
		t.Fatalf("LA days = %v", got)
	}

	// Two tasks on the same local day count once; reopening removes the day.
	if err := repo.SetTaskCompleted(ctx, owner, p.ID, t2, true); err != nil {
		t.Fatal(err)
	}
	set(t2, at.Add(-time.Hour))
	if got := days(owner, "UTC"); len(got) != 1 {
		t.Fatalf("same-day tasks must count once: %v", got)
	}
	if err := repo.SetTaskCompleted(ctx, owner, p.ID, t1, false); err != nil {
		t.Fatal(err)
	}
	if err := repo.SetTaskCompleted(ctx, owner, p.ID, t2, false); err != nil {
		t.Fatal(err)
	}
	if got := days(owner, "UTC"); len(got) != 0 {
		t.Fatalf("reopened tasks must not count: %v", got)
	}
	// Isolation: the other user's day is still theirs alone.
	if got := days(other, "UTC"); len(got) != 1 || got[0] != "2024-01-01" {
		t.Fatalf("other days = %v", got)
	}
}
