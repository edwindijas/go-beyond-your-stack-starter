package services

import (
	"context"
	"errors"
	"testing"
	"time"
)

func day(s string) time.Time {
	d, err := time.Parse(dateLayout, s)
	if err != nil {
		panic(err)
	}
	return d
}

func days(ss ...string) []time.Time {
	out := make([]time.Time, len(ss))
	for i, s := range ss {
		out[i] = day(s)
	}
	return out
}

func TestBuildStreak(t *testing.T) {
	// 2024-05-15 is a Wednesday.
	const today = "2024-05-15"
	tests := []struct {
		name        string
		days        []time.Time
		current     int
		longest     int
		activeToday bool
		lastActive  string
	}{
		{name: "no activity"},
		{name: "first day of learning", days: days("2024-05-15"), current: 1, longest: 1, activeToday: true, lastActive: "2024-05-15"},
		{name: "consecutive days", days: days("2024-05-15", "2024-05-14", "2024-05-13"), current: 3, longest: 3, activeToday: true, lastActive: "2024-05-15"},
		{name: "not yet today keeps the streak alive", days: days("2024-05-14", "2024-05-13"), current: 2, longest: 2, lastActive: "2024-05-14"},
		{name: "a missed day resets the current streak", days: days("2024-05-13", "2024-05-12", "2024-05-11"), current: 0, longest: 3, lastActive: "2024-05-13"},
		{name: "gap inside the history", days: days("2024-05-15", "2024-05-13", "2024-05-12"), current: 1, longest: 2, activeToday: true, lastActive: "2024-05-15"},
		{name: "returning after a break starts a new streak", days: days("2024-05-15", "2024-05-01", "2024-05-02", "2024-05-03", "2024-05-04"), current: 1, longest: 4, activeToday: true, lastActive: "2024-05-15"},
		{name: "unsorted input", days: days("2024-05-13", "2024-05-15", "2024-05-14"), current: 3, longest: 3, activeToday: true, lastActive: "2024-05-15"},
		{name: "duplicates count once", days: days("2024-05-15", "2024-05-15", "2024-05-14"), current: 2, longest: 2, activeToday: true, lastActive: "2024-05-15"},
		{name: "future days are ignored", days: days("2024-05-16", "2024-05-15"), current: 1, longest: 1, activeToday: true, lastActive: "2024-05-15"},
		{name: "month boundary", days: days("2024-05-01", "2024-04-30", "2024-04-29"), current: 0, longest: 3, lastActive: "2024-05-01"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := buildStreak(tc.days, day(today))
			if got.Current != tc.current || got.Longest != tc.longest || got.ActiveToday != tc.activeToday {
				t.Fatalf("got current=%d longest=%d activeToday=%v, want %d %d %v",
					got.Current, got.Longest, got.ActiveToday, tc.current, tc.longest, tc.activeToday)
			}
			switch {
			case tc.lastActive == "" && got.LastActive != nil:
				t.Fatalf("LastActive = %q, want nil", *got.LastActive)
			case tc.lastActive != "" && (got.LastActive == nil || *got.LastActive != tc.lastActive):
				t.Fatalf("LastActive = %v, want %q", got.LastActive, tc.lastActive)
			}
		})
	}
}

func TestBuildStreakWeek(t *testing.T) {
	// Wednesday 2024-05-15: the week runs Monday 13th to Sunday 19th.
	got := buildStreak(days("2024-05-12", "2024-05-13", "2024-05-15"), day("2024-05-15"))
	wantDates := []string{"2024-05-13", "2024-05-14", "2024-05-15", "2024-05-16", "2024-05-17", "2024-05-18", "2024-05-19"}
	wantActive := []bool{true, false, true, false, false, false, false}
	if len(got.Week) != 7 {
		t.Fatalf("week has %d days", len(got.Week))
	}
	for i, w := range got.Week {
		if w.Date != wantDates[i] || w.Active != wantActive[i] {
			t.Errorf("week[%d] = %+v, want %s active=%v", i, w, wantDates[i], wantActive[i])
		}
	}
	if got.Today != "2024-05-15" {
		t.Errorf("Today = %q", got.Today)
	}
	// On a Sunday the week still starts on the Monday before.
	sun := buildStreak(nil, day("2024-05-19"))
	if sun.Week[0].Date != "2024-05-13" || sun.Week[6].Date != "2024-05-19" {
		t.Errorf("sunday week = %s..%s", sun.Week[0].Date, sun.Week[6].Date)
	}
}

func TestDashboardPathStatusAndProgress(t *testing.T) {
	tests := []struct {
		total, done int
		status      string
		percent     float64
	}{
		{0, 0, PathStatusNotStarted, 0},
		{4, 0, PathStatusNotStarted, 0},
		{4, 1, PathStatusInProgress, 25},
		{4, 4, PathStatusCompleted, 100},
	}
	for _, tc := range tests {
		p := dashboardPath(1, 1, "Go", "language", tc.total, tc.done)
		if p.Status != tc.status || p.ProgressPercentage != tc.percent {
			t.Errorf("%d/%d: status %q percent %v, want %q %v", tc.done, tc.total, p.Status, p.ProgressPercentage, tc.status, tc.percent)
		}
	}
}

func TestGetDashboard(t *testing.T) {
	repo, _, svc := lpsvcFixture(lpsvcDefaultConcepts()) // 3 tasks
	// Wednesday 2024-05-15, 10:00 UTC.
	svc.now = func() time.Time { return time.Date(2024, 5, 15, 10, 0, 0, 0, time.UTC) }
	owner, other := lpsvcCtx(t, "owner"), lpsvcCtx(t, "other")

	t.Run("no paths", func(t *testing.T) {
		d, err := svc.GetDashboard(owner, "UTC")
		if err != nil {
			t.Fatal(err)
		}
		if len(d.Paths) != 0 || d.Stats != (DashboardStats{}) || d.Streak.Current != 0 || d.Streak.Longest != 0 {
			t.Fatalf("empty dashboard = %+v", d)
		}
		if d.Paths == nil {
			t.Fatal("Paths must be an empty list, not nil")
		}
	})

	start := lpsvcMustStart(t, svc, owner)
	tasks, err := svc.ListTasks(owner, start.Path.ID)
	if err != nil || len(tasks) != 3 {
		t.Fatalf("tasks = %v, %v", tasks, err)
	}

	t.Run("paths without completed tasks", func(t *testing.T) {
		d, err := svc.GetDashboard(owner, "UTC")
		if err != nil {
			t.Fatal(err)
		}
		p := d.Paths[0]
		if p.Status != PathStatusNotStarted || p.CompletedTasks != 0 || p.TotalTasks != 3 || p.ProgressPercentage != 0 ||
			p.LastActivityAt != nil || p.NextTaskID == nil || *p.NextTaskID != tasks[0].ID {
			t.Fatalf("path = %+v", p)
		}
		want := DashboardStats{ActivePaths: 1, RemainingTasks: 3}
		if d.Stats != want {
			t.Fatalf("stats = %+v, want %+v", d.Stats, want)
		}
		if d.Streak.Current != 0 || d.Streak.LastActive != nil {
			t.Fatalf("streak = %+v", d.Streak)
		}
	})

	t.Run("progress, streak and several tasks on one day", func(t *testing.T) {
		repo.SetCompletedAt("owner", start.Path.ID, tasks[0].ID, time.Date(2024, 5, 14, 8, 0, 0, 0, time.UTC))
		repo.SetCompletedAt("owner", start.Path.ID, tasks[1].ID, time.Date(2024, 5, 14, 20, 0, 0, 0, time.UTC))
		d, err := svc.GetDashboard(owner, "UTC")
		if err != nil {
			t.Fatal(err)
		}
		p := d.Paths[0]
		if p.Status != PathStatusInProgress || p.CompletedTasks != 2 || p.LastActivityAt == nil ||
			p.NextTaskID == nil || *p.NextTaskID != tasks[2].ID {
			t.Fatalf("path = %+v", p)
		}
		if d.Stats != (DashboardStats{ActivePaths: 1, CompletedTasks: 2, RemainingTasks: 1}) {
			t.Fatalf("stats = %+v", d.Stats)
		}
		if d.Streak.Current != 1 || d.Streak.Longest != 1 || d.Streak.ActiveToday {
			t.Fatalf("two tasks on one day must be one learning day: %+v", d.Streak)
		}
	})

	t.Run("time zone decides the calendar day", func(t *testing.T) {
		// 2024-05-14 20:00 UTC is already 05-15 in Auckland (UTC+12).
		d, err := svc.GetDashboard(owner, "Pacific/Auckland")
		if err != nil {
			t.Fatal(err)
		}
		// Auckland "now" is 2024-05-15 22:00, so 05-15 is today and active.
		if !d.Streak.ActiveToday || d.Streak.Today != "2024-05-15" {
			t.Fatalf("streak = %+v", d.Streak)
		}
	})

	t.Run("completed path leaves the active count", func(t *testing.T) {
		repo.SetCompletedAt("owner", start.Path.ID, tasks[2].ID, time.Date(2024, 5, 15, 9, 0, 0, 0, time.UTC))
		d, err := svc.GetDashboard(owner, "UTC")
		if err != nil {
			t.Fatal(err)
		}
		if d.Paths[0].Status != PathStatusCompleted || d.Paths[0].ProgressPercentage != 100 || d.Paths[0].NextTaskID != nil {
			t.Fatalf("path = %+v", d.Paths[0])
		}
		if d.Stats != (DashboardStats{CompletedPaths: 1, CompletedTasks: 3}) {
			t.Fatalf("stats = %+v", d.Stats)
		}
		if d.Streak.Current != 2 || d.Streak.Longest != 2 || !d.Streak.ActiveToday {
			t.Fatalf("streak = %+v", d.Streak)
		}
	})

	t.Run("another user sees none of it", func(t *testing.T) {
		d, err := svc.GetDashboard(other, "UTC")
		if err != nil {
			t.Fatal(err)
		}
		if len(d.Paths) != 0 || d.Stats != (DashboardStats{}) || d.Streak.Longest != 0 {
			t.Fatalf("other user's dashboard leaks data: %+v", d)
		}
	})
}

func TestGetDashboardErrors(t *testing.T) {
	_, _, svc := lpsvcFixture(lpsvcDefaultConcepts())
	if _, err := svc.GetDashboard(lpsvcCtx(t, "u"), "Not/AZone"); !errors.Is(err, ErrInvalidTimezone) {
		t.Errorf("invalid zone: err = %v", err)
	}
	if _, err := svc.GetDashboard(context.Background(), "UTC"); !errors.Is(err, ErrUnauthorized) {
		t.Errorf("no user: err = %v", err)
	}
	if _, err := svc.GetDashboard(lpsvcCtx(t, "u"), ""); err != nil {
		t.Errorf("empty zone must default to UTC: %v", err)
	}
}
