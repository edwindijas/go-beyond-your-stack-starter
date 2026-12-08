package catalogue

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

var taskTestLangs = []Language{{Name: "Golang", Key: "go"}, {Name: "Python", Key: "python"}}

func validTask() Task {
	return Task{
		ConceptID: "prog.core.x", Title: "T", Type: TaskTypeCodeWriting, Optional: true,
		Difficulty: "beginner", EstimatedMinutes: 10, Description: "d", Question: "q", ExpectedOutcome: "o",
		Answer: TaskAnswer{Source: SnippetsFileName, ReferenceLanguage: "go", Languages: []string{"go", "python"}},
		MultipleChoice: []TaskChoiceItem{{
			Language: "go", Question: "q",
			Options:         []TaskOption{{ID: "a"}, {ID: "b"}},
			CorrectOptionID: "a",
		}},
	}
}

func TestCheckTaskAcceptsValid(t *testing.T) {
	if issues := CheckTask("task.json", "prog.core.x", validTask(), taskTestLangs); len(issues) != 0 {
		t.Fatalf("unexpected issues: %v", issues)
	}
}

func TestCheckTaskRejects(t *testing.T) {
	cases := map[string]struct {
		mutate func(*Task)
		want   string
	}{
		"concept mismatch": {func(t *Task) { t.ConceptID = "prog.core.y" }, "concept_id"},
		"blank title":      {func(t *Task) { t.Title = " " }, "title is empty"},
		"bad type":         {func(t *Task) { t.Type = "essay" }, "type"},
		"bad difficulty":   {func(t *Task) { t.Difficulty = "hard" }, "difficulty"},
		"zero minutes":     {func(t *Task) { t.EstimatedMinutes = 0 }, "estimated_minutes"},
		"unknown language": {func(t *Task) { t.Answer.Languages = []string{"go", "cobol"} }, "cobol"},
		"reference absent": {func(t *Task) { t.Answer.ReferenceLanguage = "python"; t.Answer.Languages = []string{"go"} }, "reference_language"},
		"correct option missing": {func(t *Task) {
			t.MultipleChoice[0].CorrectOptionID = "z"
		}, "correct_option_id"},
		"repeated option id": {func(t *Task) {
			t.MultipleChoice[0].Options = []TaskOption{{ID: "a"}, {ID: "a"}}
		}, "repeated"},
	}
	for name, tc := range cases {
		task := validTask()
		tc.mutate(&task)
		issues := CheckTask("task.json", "prog.core.x", task, taskTestLangs)
		found := false
		for _, is := range issues {
			if strings.Contains(is.Message, tc.want) && is.IsError() {
				found = true
			}
		}
		if !found {
			t.Errorf("%s: want an error containing %q, got %v", name, tc.want, issues)
		}
	}
}

func TestLoadTask(t *testing.T) {
	root := t.TempDir()
	dir := filepath.Join(root, "basic", "x")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	if _, found, issues := LoadTask(root, "basic/x/concept.json"); found || len(issues) != 0 {
		t.Fatalf("missing file: found=%v issues=%v, want neither", found, issues)
	}
	write := func(s string) {
		if err := os.WriteFile(filepath.Join(dir, TaskFileName), []byte(s), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	write(`{"concept_id": "prog.core.x", "surprise": 1}`)
	if _, found, issues := LoadTask(root, "basic/x/concept.json"); !found || len(issues) != 1 {
		t.Fatalf("unknown field: found=%v issues=%v, want one issue", found, issues)
	}
	write(`{"concept_id": "prog.core.x"} {}`)
	if _, _, issues := LoadTask(root, "basic/x/concept.json"); len(issues) != 1 {
		t.Fatalf("trailing data: issues=%v, want one issue", issues)
	}
	write(`{"concept_id": "prog.core.x"}`)
	task, found, issues := LoadTask(root, "basic/x/concept.json")
	if !found || len(issues) != 0 || task.ConceptID != "prog.core.x" {
		t.Fatalf("valid JSON: %+v found=%v issues=%v", task, found, issues)
	}
}

func TestTaskCode(t *testing.T) {
	if got := TaskCode("prog.api.jwt"); got != "prog.api.jwt.task" {
		t.Fatalf("TaskCode = %q", got)
	}
}
