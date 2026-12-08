package seeds

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/edwindijas/go-beyond-your-stack/apps/server/catalogue"
	"github.com/edwindijas/go-beyond-your-stack/apps/server/features/concepts/db"
)

// buildTask turns a task.json into a row. The task code derives from the
// concept ID, so it is unique and stays the same between runs.
func buildTask(conceptCode string, t catalogue.Task) (taskRow, error) {
	row := taskRow{
		code: catalogue.TaskCode(conceptCode), conceptCode: conceptCode, title: t.Title,
		taskType: t.Type, difficulty: t.Difficulty, description: t.Description,
		question: t.Question, expectedOutcome: t.ExpectedOutcome, optional: t.Optional,
		estimatedMinutes: t.EstimatedMinutes,
	}
	for _, f := range []struct {
		dst *string
		v   any
	}{
		{&row.hints, nonNil(t.Hints)},
		{&row.tags, nonNil(t.Tags)},
		{&row.answer, t.Answer},
		{&row.multipleChoice, nonNil(t.MultipleChoice)},
	} {
		b, err := json.Marshal(f.v)
		if err != nil {
			return taskRow{}, fmt.Errorf("task %s: encode json: %w", conceptCode, err)
		}
		*f.dst = string(b)
	}
	return row, nil
}

// nonNil makes a nil slice encode as [] instead of null.
func nonNil[T any](s []T) []T {
	if s == nil {
		return []T{}
	}
	return s
}

// applyTasks upserts the tasks by code, then deletes the ones no longer in the
// catalogue. A task keeps its id, so user assignments stay valid.
func applyTasks(ctx context.Context, q *db.Queries, p *plan, conceptIDs map[string]int64, res *Result) error {
	err := batches(len(p.tasks), func(lo, hi int) error {
		rows := p.tasks[lo:hi]
		var a db.UpsertConceptTasksParams
		for _, r := range rows {
			a.Codes = append(a.Codes, r.code)
			a.ConceptIds = append(a.ConceptIds, conceptIDs[r.conceptCode])
			a.Positions = append(a.Positions, int32(r.position))
			a.Titles = append(a.Titles, r.title)
			a.TaskTypes = append(a.TaskTypes, r.taskType)
			a.Optionals = append(a.Optionals, r.optional)
			a.Difficulties = append(a.Difficulties, r.difficulty)
			a.EstimatedMinutes = append(a.EstimatedMinutes, int32(r.estimatedMinutes))
			a.Descriptions = append(a.Descriptions, r.description)
			a.Questions = append(a.Questions, r.question)
			a.ExpectedOutcomes = append(a.ExpectedOutcomes, r.expectedOutcome)
			a.Hints = append(a.Hints, r.hints)
			a.Tags = append(a.Tags, r.tags)
			a.Answers = append(a.Answers, r.answer)
			a.MultipleChoices = append(a.MultipleChoices, r.multipleChoice)
		}
		changed, err := q.UpsertConceptTasks(ctx, a)
		if err != nil {
			return err
		}
		inserted := 0
		for _, c := range changed {
			if c.Inserted {
				inserted++
			}
		}
		res.add(tableTasks, inserted, len(changed)-inserted, 0)
		return nil
	})
	if err != nil {
		return fmt.Errorf("write tasks: %w", err)
	}
	codes := make([]string, 0, len(p.tasks))
	for _, t := range p.tasks {
		codes = append(codes, t.code)
	}
	n, err := q.DeleteRemovedConceptTasks(ctx, codes)
	if err != nil {
		return fmt.Errorf("delete removed tasks: %w", err)
	}
	res.add(tableTasks, 0, 0, int(n))
	return nil
}
