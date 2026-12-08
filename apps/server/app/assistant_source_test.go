package app

import (
	"context"
	"errors"
	"testing"

	laservices "github.com/edwindijas/go-beyond-your-stack/apps/server/features/learning_assistant/services"
	lpservices "github.com/edwindijas/go-beyond-your-stack/apps/server/features/learning_paths/services"
)

type fakeTaskReader struct {
	overview    lpservices.TaskOverview
	overviewErr error
	path        lpservices.Overview
	pathErr     error
}

func (f fakeTaskReader) GetTaskOverview(context.Context, int64, int64) (lpservices.TaskOverview, error) {
	return f.overview, f.overviewErr
}

func (f fakeTaskReader) GetOverview(context.Context, int64) (lpservices.Overview, error) {
	return f.path, f.pathErr
}

func TestAssistantTaskSourceMapsTask(t *testing.T) {
	r := fakeTaskReader{
		overview: lpservices.TaskOverview{
			Task: lpservices.TaskView{
				Concept: lpservices.TaskConceptView{Name: "Loops", Description: "Repeat", Level: "basic"},
				Definition: &lpservices.TaskDefinitionView{
					Title: "Sum", Type: "code", Difficulty: "easy", Description: "Add", Question: "Write Sum",
					ExpectedOutcome: "3", Hints: []string{"loop"}, Languages: []string{"go"}, ReferenceLanguage: "go",
				},
			},
			Path: lpservices.TaskPathRef{ID: 3, Name: "Go"},
		},
		path: lpservices.Overview{Gap: lpservices.GapView{CurrentLevel: "intermediate"}},
	}
	got, err := assistantTaskSource{tasks: r}.LearningContext(context.Background(), 3, 9)
	if err != nil {
		t.Fatal(err)
	}
	if got.TaskTitle != "Sum" || got.Instructions != "Write Sum" || got.ExpectedOutcome != "3" ||
		got.ConceptName != "Loops" || got.SkillName != "Go" || got.SkillLevel != "intermediate" ||
		got.ReferenceLanguage != "go" || got.PathID != 3 || got.TaskID != 9 || len(got.Hints) != 1 {
		t.Fatalf("context = %+v", got)
	}
}

func TestAssistantTaskSourceToleratesMissingDefinitionAndLevel(t *testing.T) {
	r := fakeTaskReader{
		overview: lpservices.TaskOverview{Task: lpservices.TaskView{Concept: lpservices.TaskConceptView{Name: "Loops"}}},
		pathErr:  errors.New("gap analysis failed"),
	}
	got, err := assistantTaskSource{tasks: r}.LearningContext(context.Background(), 1, 2)
	if err != nil {
		t.Fatal(err)
	}
	if got.ConceptName != "Loops" || got.TaskTitle != "" || got.SkillLevel != "" {
		t.Fatalf("context = %+v", got)
	}
}

func TestAssistantTaskSourceMapsErrors(t *testing.T) {
	boom := errors.New("db down")
	tests := []struct {
		in   error
		want error
	}{
		{lpservices.ErrTaskNotFound, laservices.ErrTaskNotFound},
		{lpservices.ErrPathNotFound, laservices.ErrTaskNotFound}, // a foreign path looks like a missing task
		{lpservices.ErrUnauthorized, laservices.ErrUnauthorized},
		{lpservices.ErrInvalidID, laservices.ErrInvalidID},
		{boom, boom},
	}
	for _, tt := range tests {
		_, err := assistantTaskSource{tasks: fakeTaskReader{overviewErr: tt.in}}.LearningContext(context.Background(), 1, 2)
		if !errors.Is(err, tt.want) {
			t.Errorf("%v: got %v, want %v", tt.in, err, tt.want)
		}
	}
	_, err := assistantTaskSource{tasks: fakeTaskReader{overviewErr: &lpservices.TaskLockedError{CurrentTaskID: 5}}}.LearningContext(context.Background(), 1, 2)
	var locked *laservices.TaskLockedError
	if !errors.As(err, &locked) || locked.CurrentTaskID != 5 {
		t.Fatalf("err = %v, want TaskLockedError for 5", err)
	}
}
