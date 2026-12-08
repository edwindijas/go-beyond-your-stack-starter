package learningpaths_test

import (
	"encoding/json"
	"fmt"
	"net/http"
	"testing"
)

const dashPath = "/api/v1/users/me/dashboard"

type dashResponse struct {
	Data struct {
		Stats struct {
			ActivePaths    int `json:"active_paths"`
			CompletedPaths int `json:"completed_paths"`
			CompletedTasks int `json:"completed_tasks"`
			RemainingTasks int `json:"remaining_tasks"`
		} `json:"stats"`
		Streak struct {
			Current int `json:"current"`
			Longest int `json:"longest"`
			Week    []struct {
				Date   string `json:"date"`
				Active bool   `json:"active"`
			} `json:"week"`
		} `json:"streak"`
		Paths []struct {
			ID         int64  `json:"id"`
			Status     string `json:"status"`
			NextTaskID *int64 `json:"next_task_id"`
		} `json:"paths"`
	} `json:"data"`
}

func dashGet(t *testing.T, mux *http.ServeMux, path, user string) (dashResponse, int) {
	t.Helper()
	rec := ovDo(mux, http.MethodGet, path, user, "")
	var out dashResponse
	if rec.Code == http.StatusOK {
		if err := json.Unmarshal(rec.Body.Bytes(), &out); err != nil {
			t.Fatalf("body: %v: %s", err, rec.Body)
		}
	}
	return out, rec.Code
}

func TestDashboardEndpoint(t *testing.T) {
	mux := ovServer()

	t.Run("requires authentication", func(t *testing.T) {
		if rec := ovDo(mux, http.MethodGet, dashPath, "", ""); rec.Code != http.StatusUnauthorized {
			t.Fatalf("want 401, got %d", rec.Code)
		}
	})
	t.Run("only GET", func(t *testing.T) {
		rec := ovDo(mux, http.MethodPost, dashPath, ovOwner, "")
		if rec.Code != http.StatusMethodNotAllowed || rec.Header().Get("Allow") != http.MethodGet {
			t.Fatalf("want 405 with Allow: GET, got %d %q", rec.Code, rec.Header().Get("Allow"))
		}
	})
	t.Run("rejects an unknown time zone", func(t *testing.T) {
		if rec := ovDo(mux, http.MethodGet, dashPath+"?tz=Mars/Base", ovOwner, ""); rec.Code != http.StatusUnprocessableEntity {
			t.Fatalf("want 422, got %d: %s", rec.Code, rec.Body)
		}
	})
	t.Run("empty dashboard", func(t *testing.T) {
		d, code := dashGet(t, mux, dashPath+"?tz=Europe/Berlin", ovOwner)
		if code != http.StatusOK || len(d.Data.Paths) != 0 || d.Data.Streak.Current != 0 || len(d.Data.Streak.Week) != 7 {
			t.Fatalf("code=%d %+v", code, d.Data)
		}
	})

	started, _ := ovStartPath(t, mux, ovOwner)
	task := fmt.Sprintf("%s/%d/tasks/%d", ovBase, started.Data.ID, *started.Data.NextTaskID)
	if rec := ovDo(mux, http.MethodPut, task, ovOwner, `{"completed":true}`); rec.Code != http.StatusOK {
		t.Fatalf("complete task: %d %s", rec.Code, rec.Body)
	}

	t.Run("reflects progress", func(t *testing.T) {
		d, code := dashGet(t, mux, dashPath, ovOwner)
		if code != http.StatusOK || len(d.Data.Paths) != 1 {
			t.Fatalf("code=%d %+v", code, d.Data)
		}
		p := d.Data.Paths[0]
		if p.ID != started.Data.ID || p.Status != "in_progress" || p.NextTaskID == nil {
			t.Fatalf("path = %+v", p)
		}
		s := d.Data.Stats
		if s.ActivePaths != 1 || s.CompletedTasks != 1 || s.RemainingTasks != 1 || s.CompletedPaths != 0 {
			t.Fatalf("stats = %+v", s)
		}
		if d.Data.Streak.Current != 1 || d.Data.Streak.Longest != 1 {
			t.Fatalf("streak = %+v", d.Data.Streak)
		}
	})
	t.Run("another user sees nothing", func(t *testing.T) {
		d, code := dashGet(t, mux, dashPath, ovOther)
		if code != http.StatusOK || len(d.Data.Paths) != 0 || d.Data.Stats.CompletedTasks != 0 || d.Data.Streak.Longest != 0 {
			t.Fatalf("code=%d leaked %+v", code, d.Data)
		}
	})
}
