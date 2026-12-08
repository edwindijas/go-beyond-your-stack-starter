package catalogue

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path"
	"path/filepath"
	"strings"
)

// TaskFileName is the name of the per-concept task file.
const TaskFileName = "task.json"

// Task types and difficulties accepted in task.json.
const (
	TaskTypeCodeWriting    = "code-writing"
	TaskTypeMultipleChoice = "multiple-choice"
)

var (
	taskTypes        = map[string]bool{TaskTypeCodeWriting: true, TaskTypeMultipleChoice: true}
	taskDifficulties = map[string]bool{"beginner": true, "intermediate": true, "advanced": true}
)

// Task is the practice task of one concept (task.json). Its stable ID is
// derived from ConceptID by TaskCode, so a concept has at most one task.
type Task struct {
	ConceptID        string           `json:"concept_id"`
	Title            string           `json:"title"`
	Type             string           `json:"type"`
	Optional         bool             `json:"optional"`
	Difficulty       string           `json:"difficulty"`
	EstimatedMinutes int              `json:"estimated_minutes"`
	Description      string           `json:"description"`
	Question         string           `json:"question"`
	ExpectedOutcome  string           `json:"expected_outcome"`
	Hints            []string         `json:"hints"`
	Tags             []string         `json:"tags"`
	Answer           TaskAnswer       `json:"answer"`
	MultipleChoice   []TaskChoiceItem `json:"multiple_choice"`
}

// TaskAnswer points at the reference answer, which lives in snippets.json.
type TaskAnswer struct {
	Source            string   `json:"source"`
	ReferenceLanguage string   `json:"reference_language"`
	Languages         []string `json:"languages"`
}

// TaskChoiceItem is one multiple-choice question.
type TaskChoiceItem struct {
	Language        string       `json:"language"`
	Question        string       `json:"question"`
	Options         []TaskOption `json:"options"`
	CorrectOptionID string       `json:"correct_option_id"`
}

// TaskOption is one answer option. Its Source names the snippet it shows.
type TaskOption struct {
	ID     string           `json:"id"`
	Source TaskOptionSource `json:"source"`
}

// TaskOptionSource names a snippet by concept and language.
type TaskOptionSource struct {
	ConceptID string `json:"concept_id"`
	Language  string `json:"language"`
}

// TaskCode returns the stable task ID for a concept ID. A concept has one
// task, so the code is unique whenever the concept ID is.
func TaskCode(conceptID string) string { return conceptID + ".task" }

// LoadTask reads the task.json beside the concept file at conceptPath, which
// is relative to root and slash-separated. found is false when the concept has
// no task file; that is not an error. Unknown fields and trailing data are
// reported as issues.
func LoadTask(root, conceptPath string) (task Task, found bool, issues []Issue) {
	rel := path.Join(path.Dir(conceptPath), TaskFileName)
	data, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(rel)))
	if errors.Is(err, os.ErrNotExist) {
		return Task{}, false, nil
	}
	if err != nil {
		return Task{}, true, []Issue{{Path: rel, Message: fmt.Sprintf("cannot read file: %v", err), Severity: SeverityError}}
	}
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&task); err != nil {
		return Task{}, true, []Issue{{Path: rel, Message: fmt.Sprintf("invalid JSON: %v", err), Severity: SeverityError}}
	}
	if _, err := dec.Token(); err != io.EOF {
		return Task{}, true, []Issue{{Path: rel, Message: "invalid JSON: unexpected data after top-level value", Severity: SeverityError}}
	}
	return task, true, nil
}

// CheckTask validates t, found at file, against the concept it belongs to and
// the tutor language list. Every problem found is reported.
func CheckTask(file, conceptID string, t Task, langs []Language) []Issue {
	known := make(map[string]bool, len(langs))
	for _, l := range langs {
		known[l.Key] = true
	}
	var issues []Issue
	add := func(format string, args ...any) {
		issues = append(issues, Issue{Path: file, Message: fmt.Sprintf(format, args...), Severity: SeverityError})
	}
	blank := func(name, v string) {
		if strings.TrimSpace(v) == "" {
			add("%s is empty", name)
		}
	}
	if t.ConceptID != conceptID {
		add("concept_id is %q, want %q", t.ConceptID, conceptID)
	}
	blank("title", t.Title)
	blank("description", t.Description)
	blank("question", t.Question)
	blank("expected_outcome", t.ExpectedOutcome)
	if !taskTypes[t.Type] {
		add("type %q is not code-writing or multiple-choice", t.Type)
	}
	if !taskDifficulties[t.Difficulty] {
		add("difficulty %q is not beginner, intermediate or advanced", t.Difficulty)
	}
	if t.EstimatedMinutes <= 0 {
		add("estimated_minutes is %d, want a positive number", t.EstimatedMinutes)
	}
	for i, h := range t.Hints {
		blank(fmt.Sprintf("hints[%d]", i), h)
	}
	if t.Type == TaskTypeCodeWriting {
		issues = append(issues, checkTaskAnswer(file, t.Answer, known)...)
	}
	if t.Type == TaskTypeMultipleChoice && len(t.MultipleChoice) == 0 {
		add("multiple-choice task has no multiple_choice questions")
	}
	for i, q := range t.MultipleChoice {
		where := fmt.Sprintf("multiple_choice[%d]", i)
		blank(where+".question", q.Question)
		if !known[q.Language] {
			add("%s: language %q is not a tutor language", where, q.Language)
		}
		ids := make(map[string]bool, len(q.Options))
		for _, o := range q.Options {
			if o.ID == "" || ids[o.ID] {
				add("%s: option id %q is empty or repeated", where, o.ID)
			}
			ids[o.ID] = true
		}
		if len(q.Options) < 2 {
			add("%s: needs at least 2 options", where)
		}
		if !ids[q.CorrectOptionID] {
			add("%s: correct_option_id %q is not an option", where, q.CorrectOptionID)
		}
	}
	return issues
}

func checkTaskAnswer(file string, a TaskAnswer, known map[string]bool) []Issue {
	var issues []Issue
	add := func(format string, args ...any) {
		issues = append(issues, Issue{Path: file, Message: fmt.Sprintf(format, args...), Severity: SeverityError})
	}
	if a.Source != SnippetsFileName {
		add("answer.source is %q, want %q", a.Source, SnippetsFileName)
	}
	inList := false
	for _, l := range a.Languages {
		if !known[l] {
			add("answer.languages: %q is not a tutor language", l)
		}
		if l == a.ReferenceLanguage {
			inList = true
		}
	}
	if !inList {
		add("answer.reference_language %q is not in answer.languages", a.ReferenceLanguage)
	}
	return issues
}

// LoadCheckedTask loads and validates the task of one concept entry. found is
// false when the concept has no task file.
func LoadCheckedTask(root string, e Entry, langs []Language) (Task, bool, []Issue) {
	t, found, issues := LoadTask(root, e.Path)
	if !found || len(issues) > 0 {
		return t, found, issues
	}
	rel := path.Join(path.Dir(e.Path), TaskFileName)
	return t, true, CheckTask(rel, e.Concept.ID, t, langs)
}
