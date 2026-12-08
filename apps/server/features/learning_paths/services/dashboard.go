package services

import (
	"context"
	"fmt"
	"time"
)

// Path statuses shown on the dashboard.
const (
	PathStatusNotStarted = "not_started"
	PathStatusInProgress = "in_progress"
	PathStatusCompleted  = "completed"
)

// dateLayout is the wire format of a calendar day.
const dateLayout = "2006-01-02"

// DashboardStats are the summary counts across the caller's paths.
type DashboardStats struct {
	ActivePaths    int `json:"active_paths"`
	CompletedPaths int `json:"completed_paths"`
	CompletedTasks int `json:"completed_tasks"`
	RemainingTasks int `json:"remaining_tasks"`
}

// WeekDay is one day of the current week and whether the user learned on it.
type WeekDay struct {
	Date   string `json:"date"` // YYYY-MM-DD in the user's time zone
	Active bool   `json:"active"`
}

// Streak measures how consistently the user learns. All days are calendar
// days in the user's time zone.
type Streak struct {
	Current     int       `json:"current"`
	Longest     int       `json:"longest"`
	ActiveToday bool      `json:"active_today"`
	LastActive  *string   `json:"last_active_date"`
	Today       string    `json:"today"`
	Week        []WeekDay `json:"week"` // Monday to Sunday of the current week
}

// DashboardPath is the summary of one learning path.
type DashboardPath struct {
	ID                 int64      `json:"id"`
	Skill              GapSkill   `json:"skill"`
	Description        string     `json:"description"`
	Status             string     `json:"status"`
	TotalTasks         int        `json:"total_tasks"`
	CompletedTasks     int        `json:"completed_tasks"`
	ProgressPercentage float64    `json:"progress_percentage"`
	LastActivityAt     *time.Time `json:"last_activity_at"`
	NextTaskID         *int64     `json:"next_task_id"`
	StartedAt          time.Time  `json:"started_at"`
}

// Dashboard is the learning overview of the caller.
type Dashboard struct {
	Stats  DashboardStats  `json:"stats"`
	Streak Streak          `json:"streak"`
	Paths  []DashboardPath `json:"paths"`
}

// GetDashboard returns the caller's statistics, streak and paths. tz is an
// IANA time zone name used to decide which calendar day a completion falls
// on; empty means UTC. Only the caller's data is read. It makes two queries.
func (s *Service) GetDashboard(ctx context.Context, tz string) (Dashboard, error) {
	uid, err := requireUser(ctx)
	if err != nil {
		return Dashboard{}, err
	}
	if tz == "" {
		tz = "UTC"
	}
	loc, err := time.LoadLocation(tz)
	if err != nil {
		return Dashboard{}, ErrInvalidTimezone
	}
	stats, err := s.repo.ListPathStats(ctx, uid)
	if err != nil {
		return Dashboard{}, err
	}
	days, err := s.repo.ListLearningDays(ctx, uid, tz)
	if err != nil {
		return Dashboard{}, err
	}
	d := Dashboard{Paths: make([]DashboardPath, 0, len(stats))}
	for _, p := range stats {
		path := dashboardPath(p.ID, p.SkillID, p.SkillName, p.SkillType, int(p.TotalTasks), int(p.CompletedTasks))
		path.LastActivityAt, path.NextTaskID, path.StartedAt = p.LastCompletedAt, p.NextTaskID, p.StartedAt
		d.Paths = append(d.Paths, path)
		d.Stats.CompletedTasks += path.CompletedTasks
		d.Stats.RemainingTasks += path.TotalTasks - path.CompletedTasks
		if path.Status == PathStatusCompleted {
			d.Stats.CompletedPaths++
		} else {
			d.Stats.ActivePaths++
		}
	}
	y, m, day := s.now().In(loc).Date()
	d.Streak = buildStreak(days, time.Date(y, m, day, 0, 0, 0, 0, time.UTC))
	return d, nil
}

func dashboardPath(id, skillID int64, name, typ string, total, completed int) DashboardPath {
	p := DashboardPath{
		ID:             id,
		Skill:          GapSkill{ID: skillID, Name: name, Type: typ},
		Description:    pathDescription(name, total),
		TotalTasks:     total,
		CompletedTasks: completed,
	}
	if total > 0 {
		p.ProgressPercentage = float64(completed) / float64(total) * 100
	}
	switch {
	case total > 0 && completed == total:
		p.Status = PathStatusCompleted
	case completed > 0:
		p.Status = PathStatusInProgress
	default:
		p.Status = PathStatusNotStarted
	}
	return p
}

func pathDescription(skill string, tasks int) string {
	if tasks == 0 {
		return fmt.Sprintf("Learn %s.", skill)
	}
	return fmt.Sprintf("Learn %s through %s.", skill, plural(tasks, "task"))
}

// buildStreak computes the streak from the distinct learning days and today.
// Days and today are midnight UTC values that stand for calendar dates. The
// order of days does not matter and days after today are ignored.
//
// The current streak is the run of consecutive days that ends today, or ends
// yesterday when the user has not learned yet today. A longer gap resets it to
// zero. The longest streak is the longest run of consecutive days ever.
func buildStreak(days []time.Time, today time.Time) Streak {
	set := make(map[time.Time]bool, len(days))
	var last *time.Time
	for _, d := range days {
		if d.After(today) {
			continue
		}
		set[d] = true
		if last == nil || d.After(*last) {
			v := d
			last = &v
		}
	}
	st := Streak{Today: today.Format(dateLayout), ActiveToday: set[today], Week: weekOf(today, set)}
	if last == nil {
		return st
	}
	lastStr := last.Format(dateLayout)
	st.LastActive = &lastStr

	for d := range set {
		if set[d.AddDate(0, 0, -1)] {
			continue // not the first day of a run
		}
		n := 0
		for c := d; set[c]; c = c.AddDate(0, 0, 1) {
			n++
		}
		if n > st.Longest {
			st.Longest = n
		}
	}

	anchor := today
	if !set[anchor] {
		anchor = today.AddDate(0, 0, -1)
	}
	for c := anchor; set[c]; c = c.AddDate(0, 0, -1) {
		st.Current++
	}
	return st
}

// weekOf returns the Monday to Sunday week that contains today.
func weekOf(today time.Time, set map[time.Time]bool) []WeekDay {
	offset := (int(today.Weekday()) + 6) % 7 // days since Monday
	monday := today.AddDate(0, 0, -offset)
	week := make([]WeekDay, 7)
	for i := range week {
		d := monday.AddDate(0, 0, i)
		week[i] = WeekDay{Date: d.Format(dateLayout), Active: set[d]}
	}
	return week
}
