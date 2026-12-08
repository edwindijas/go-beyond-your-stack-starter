package services

import (
	"testing"

	"pgregory.net/rapid"

	"github.com/edwindijas/go-beyond-your-stack/apps/server/features/learning_paths/repositories"
)

// Feature: task-workspace-redesign, Property 15: Submissions are private to their user
//
// For any two users who both submit to their own tasks, each user's latest
// submission is that user's own and never the other's.
//
// **Validates: Requirements 14.4**
func TestProperty15_SubmissionsArePrivate(t *testing.T) {
	rapid.Check(t, func(t *rapid.T) {
		repo, _, s := lpsvcFixture(lpsvcDefaultConcepts())
		rows := make([]repositories.TaskRow, 2)
		for i := range rows {
			id := int64(1000 + i)
			title, typ, diff := "write", taskTypeCodeWriting, levelBasic
			rows[i] = repositories.TaskRow{
				ConceptName: "concept", ConceptLevel: levelBasic, ConceptCategory: "core",
				TaskID: &id, TaskTitle: &title, TaskType: &typ, TaskDifficulty: &diff,
				Languages: []string{"go", "python"},
			}
		}
		repo.SetConceptTasks(10, rows...)

		users := []string{"user-a", "user-b"}
		type owner struct {
			pathID, taskID int64
		}
		owners := map[string]owner{}
		for _, u := range users {
			ctx := lpsvcCtx(t, u)
			res, err := s.StartPath(ctx, lpsvcSkillID)
			if err != nil {
				t.Fatalf("StartPath %s: %v", u, err)
			}
			list, err := repo.ListPathTasks(ctx, u, res.Path.ID)
			if err != nil || len(list) == 0 {
				t.Fatalf("ListPathTasks %s: %d rows, %v", u, len(list), err)
			}
			first := orderTasks(toTaskRows(list))[0]
			owners[u] = owner{pathID: res.Path.ID, taskID: first.ID}
		}

		// Interleaved submissions; every code is tagged with its author.
		type op struct {
			user int
			code string
			lang string
		}
		n := rapid.IntRange(2, 12).Draw(t, "n")
		ops := make([]op, n)
		for i := range ops {
			ops[i] = op{
				user: rapid.IntRange(0, 1).Draw(t, "user"),
				code: rapid.StringMatching(`[a-z]{1,20}`).Draw(t, "code"),
				lang: rapid.SampledFrom([]string{"go", "python"}).Draw(t, "lang"),
			}
		}
		// Both users submit at least once.
		ops[0].user, ops[1].user = 0, 1

		ids := map[string]map[int64]bool{users[0]: {}, users[1]: {}}
		last := map[string]Submission{}
		for _, o := range ops {
			u := users[o.user]
			ow := owners[u]
			sub, err := s.CreateSubmission(lpsvcCtx(t, u), ow.pathID, ow.taskID, o.lang, u+":"+o.code)
			if err != nil {
				t.Fatalf("CreateSubmission %s: %v", u, err)
			}
			ids[u][sub.ID] = true
			last[u] = sub
		}

		for i, u := range users {
			other := users[1-i]
			ow := owners[u]
			got, err := s.LatestSubmission(lpsvcCtx(t, u), ow.pathID, ow.taskID)
			if err != nil {
				t.Fatalf("LatestSubmission %s: %v", u, err)
			}
			if got.ID != last[u].ID || got.Code != last[u].Code || got.Language != last[u].Language {
				t.Fatalf("%s latest = %+v, want own last %+v", u, got, last[u])
			}
			if ids[other][got.ID] {
				t.Fatalf("%s latest %d belongs to %s", u, got.ID, other)
			}

			// The other user cannot read this user's task by its ids.
			if sub, err := s.LatestSubmission(lpsvcCtx(t, other), ow.pathID, ow.taskID); err == nil {
				t.Fatalf("%s read %s's task: %+v", other, u, sub)
			}
		}
	})
}
