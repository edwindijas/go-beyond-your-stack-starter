package services

import (
	"context"
	"errors"
	"fmt"
	"slices"

	"github.com/edwindijas/go-beyond-your-stack/apps/server/features/learning_paths/repositories"
)

var (
	// ErrQuestionNotFound means the task has no definition or no question.
	ErrQuestionNotFound = errors.New("question not found")
	// ErrSnippetMissing means an option points at a snippet that is not
	// stored. It is an internal error, not a client error.
	ErrSnippetMissing = errors.New("snippet missing for option")
	// ErrInvalidOption means the submitted option id is empty or is not an
	// option of the question.
	ErrInvalidOption = errors.New("option_id is not an option of this question")
	// ErrInvalidLanguage means the requested language is not one of the
	// task's answer languages.
	ErrInvalidLanguage = errors.New("language is not available for this task")
)

// Verdict is the result of one submitted answer. Task is set only for a
// correct answer and holds the task overview after completion.
type Verdict struct {
	Correct     bool          `json:"correct"`
	Explanation string        `json:"explanation"`
	Task        *TaskOverview `json:"task"`
}

// SubmitAnswer checks optionID against the stored answer. A correct answer
// completes the task. An incorrect answer changes nothing and explains only
// the chosen option, so it does not reveal the right one.
func (s *Service) SubmitAnswer(ctx context.Context, pathID, taskID int64, optionID, language string) (Verdict, error) {
	uid, err := requireUser(ctx)
	if err != nil {
		return Verdict{}, err
	}
	if pathID <= 0 || taskID <= 0 {
		return Verdict{}, ErrInvalidID
	}
	task, _, _, err := s.requireAccessible(ctx, uid, pathID, taskID)
	if err != nil {
		return Verdict{}, err
	}
	if err := checkLanguage(task, language); err != nil {
		return Verdict{}, err
	}
	src, err := s.repo.GetQuizSource(ctx, uid, pathID, taskID)
	if err != nil {
		return Verdict{}, err
	}
	q, ok := selectQuestion(src, language)
	if !ok {
		return Verdict{}, ErrQuestionNotFound
	}
	var chosen *repositories.QuizOption
	for i := range q.Options {
		if q.Options[i].ID == optionID {
			chosen = &q.Options[i]
			break
		}
	}
	if optionID == "" || chosen == nil {
		return Verdict{}, ErrInvalidOption
	}
	snippets, err := s.repo.ListSnippets(ctx, []repositories.SnippetRef{chosen.Source})
	if err != nil {
		return Verdict{}, fmt.Errorf("list snippets: %w", err)
	}
	sn, ok := snippets[chosen.Source]
	if !ok {
		return Verdict{}, fmt.Errorf("%w: option %q (%s, %s)", ErrSnippetMissing, chosen.ID, chosen.Source.ConceptCode, chosen.Source.Language)
	}
	v := Verdict{
		Correct:     optionID == q.CorrectOptionID,
		Explanation: fmt.Sprintf("%s in %s: %s", sn.ConceptName, sn.Language, sn.Description),
	}
	if !v.Correct {
		return v, nil
	}
	if err := s.repo.CompleteTask(ctx, uid, pathID, taskID); err != nil {
		return Verdict{}, fmt.Errorf("complete task: %w", err)
	}
	overview, err := s.taskOverview(ctx, uid, pathID, taskID)
	if err != nil {
		return Verdict{}, err
	}
	v.Task = &overview
	return v, nil
}

// QuestionOption is one answer option as the client sees it. It carries no
// pointer to the snippet's concept, so it does not reveal the answer.
type QuestionOption struct {
	ID   string `json:"id"`
	Code string `json:"code"`
}

// Question is a multiple-choice question without its answer.
type Question struct {
	Question string           `json:"question"`
	Options  []QuestionOption `json:"options"`
}

// checkLanguage accepts an empty language or one listed in the task's
// answer languages.
func checkLanguage(task TaskRow, language string) error {
	if language == "" || slices.Contains(task.Languages, language) {
		return nil
	}
	return ErrInvalidLanguage
}

// selectQuestion picks the question in the given language when it is not
// empty. Otherwise it picks the one in the skill's language, then the one in
// the task's reference language. Empty languages never match.
func selectQuestion(src repositories.QuizSource, language string) (repositories.QuizQuestion, bool) {
	if language != "" {
		for _, q := range src.Questions {
			if q.Language == language {
				return q, true
			}
		}
		return repositories.QuizQuestion{}, false
	}
	for _, lang := range []string{src.SkillLanguage, src.ReferenceLanguage} {
		if lang == "" {
			continue
		}
		for _, q := range src.Questions {
			if q.Language == lang {
				return q, true
			}
		}
	}
	return repositories.QuizQuestion{}, false
}

// GetQuestion returns the question of one of the caller's tasks. A completed
// task still returns its question.
func (s *Service) GetQuestion(ctx context.Context, pathID, taskID int64, language string) (Question, error) {
	uid, err := requireUser(ctx)
	if err != nil {
		return Question{}, err
	}
	if pathID <= 0 || taskID <= 0 {
		return Question{}, ErrInvalidID
	}
	task, _, _, err := s.requireAccessible(ctx, uid, pathID, taskID)
	if err != nil {
		return Question{}, err
	}
	if err := checkLanguage(task, language); err != nil {
		return Question{}, err
	}
	src, err := s.repo.GetQuizSource(ctx, uid, pathID, taskID)
	if err != nil {
		return Question{}, err
	}
	q, ok := selectQuestion(src, language)
	if !ok {
		return Question{}, ErrQuestionNotFound
	}
	refs := make([]repositories.SnippetRef, len(q.Options))
	for i, o := range q.Options {
		refs[i] = o.Source
	}
	snippets, err := s.repo.ListSnippets(ctx, refs)
	if err != nil {
		return Question{}, fmt.Errorf("list snippets: %w", err)
	}
	out := Question{Question: q.Question, Options: make([]QuestionOption, len(q.Options))}
	for i, o := range q.Options {
		sn, ok := snippets[o.Source]
		if !ok {
			return Question{}, fmt.Errorf("%w: option %q (%s, %s)", ErrSnippetMissing, o.ID, o.Source.ConceptCode, o.Source.Language)
		}
		out.Options[i] = QuestionOption{ID: o.ID, Code: sn.Code}
	}
	return out, nil
}
