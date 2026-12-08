package services

import (
	"reflect"
	"testing"

	"github.com/edwindijas/go-beyond-your-stack/apps/server/features/learning_paths/repositories"
	"pgregory.net/rapid"
)

// Feature: task-workspace-redesign, Property 13: Valid submissions are stored as pending and read back
// Validates: Requirements 12.9, 12.11, 13.7, 14.1, 17.7
func TestValidSubmissionsStoredPendingProperty(t *testing.T) {
	rapid.Check(t, func(t *rapid.T) {
		const user = "owner"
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
		ctx := lpsvcCtx(t, user)
		res, err := s.StartPath(ctx, lpsvcSkillID)
		if err != nil {
			t.Fatal(err)
		}
		pathID := res.Path.ID
		list, err := repo.ListPathTasks(ctx, user, pathID)
		if err != nil {
			t.Fatal(err)
		}
		target := orderTasks(toTaskRows(list))[0]

		before, err := repo.ListPathTasks(ctx, user, pathID)
		if err != nil {
			t.Fatal(err)
		}

		n := rapid.IntRange(1, 5).Draw(t, "count")
		var stored []Submission
		for i := 0; i < n; i++ {
			lang := rapid.SampledFrom([]string{"go", "python"}).Draw(t, "language")
			pre := rapid.StringN(0, 9999, -1).Draw(t, "pre")
			post := rapid.StringN(0, 9999, -1).Draw(t, "post")
			code := pre + "x" + post // 1..20000 runes with a non-space char

			got, err := s.CreateSubmission(ctx, pathID, target.ID, lang, code)
			if err != nil {
				t.Fatalf("submission %d: %v", i, err)
			}
			if got.Status != "pending" || got.Code != code || got.Language != lang || got.ID == 0 {
				t.Fatalf("submission %d stored wrongly: status %q, language %q", i, got.Status, got.Language)
			}
			stored = append(stored, got)

			latest, err := s.LatestSubmission(ctx, pathID, target.ID)
			if err != nil {
				t.Fatal(err)
			}
			if !reflect.DeepEqual(latest, got) {
				t.Fatalf("submission %d: latest differs from the one just stored", i)
			}
			// Earlier submissions stay unchanged (the repo only exposes the
			// latest, so check the stored copies were not aliased or mutated).
			for j, prev := range stored[:len(stored)-1] {
				if prev.Status != "pending" || prev.ID >= got.ID {
					t.Fatalf("earlier submission %d changed", j)
				}
			}
		}

		latest, err := s.LatestSubmission(ctx, pathID, target.ID)
		if err != nil || latest.ID != stored[n-1].ID || latest.Code != stored[n-1].Code {
			t.Fatalf("latest = %+v, %v; want last stored", latest, err)
		}

		after, err := repo.ListPathTasks(ctx, user, pathID)
		if err != nil {
			t.Fatal(err)
		}
		if !reflect.DeepEqual(before, after) {
			t.Fatalf("tasks changed by submissions")
		}
	})
}
