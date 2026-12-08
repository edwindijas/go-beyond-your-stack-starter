package services

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"
	"time"
	"unicode/utf8"
)

const (
	// taskTypeCodeWriting is the only task type that accepts submissions.
	taskTypeCodeWriting = "code-writing"
	// maxSubmissionRunes is the largest accepted code length.
	maxSubmissionRunes = 20000
)

var (
	// ErrInvalidSubmission means the task takes no submissions, or the
	// language or code is not acceptable.
	ErrInvalidSubmission = errors.New("invalid submission")
	// ErrTaskCompleted means the task is already completed and takes no
	// further submissions.
	ErrTaskCompleted = errors.New("task already completed")
	// ErrSubmissionNotFound means the task has no submission yet.
	ErrSubmissionNotFound = errors.New("submission not found")
)

// Submission is one stored code submission. Status is always "pending" in
// this feature.
type Submission struct {
	ID        int64     `json:"id"`
	Language  string    `json:"language"`
	Code      string    `json:"code"`
	Status    string    `json:"status"`
	CreatedAt time.Time `json:"created_at"`
}

// CreateSubmission stores a pending submission for a code-writing task of
// the caller. It never completes the task.
func (s *Service) CreateSubmission(ctx context.Context, pathID, taskID int64, language, code string) (Submission, error) {
	uid, err := requireUser(ctx)
	if err != nil {
		return Submission{}, err
	}
	if pathID <= 0 || taskID <= 0 {
		return Submission{}, ErrInvalidID
	}
	task, _, access, err := s.requireAccessible(ctx, uid, pathID, taskID)
	if err != nil {
		return Submission{}, err
	}
	if task.TaskID == nil || deref(task.TaskType) != taskTypeCodeWriting {
		return Submission{}, fmt.Errorf("%w: task does not take code submissions", ErrInvalidSubmission)
	}
	if access == AccessCompleted {
		return Submission{}, ErrTaskCompleted
	}
	if !slices.Contains(task.Languages, language) {
		return Submission{}, fmt.Errorf("%w: language is not one of the task languages", ErrInvalidSubmission)
	}
	if strings.TrimSpace(code) == "" {
		return Submission{}, fmt.Errorf("%w: code is empty", ErrInvalidSubmission)
	}
	if utf8.RuneCountInString(code) > maxSubmissionRunes {
		return Submission{}, fmt.Errorf("%w: code is longer than %d characters", ErrInvalidSubmission, maxSubmissionRunes)
	}
	sub, err := s.repo.CreateSubmission(ctx, uid, pathID, taskID, task.ConceptID, language, code)
	if err != nil {
		return Submission{}, fmt.Errorf("create submission: %w", err)
	}
	return Submission(sub), nil
}

// LatestSubmission returns the caller's newest submission for an accessible
// task, or ErrSubmissionNotFound when there is none.
func (s *Service) LatestSubmission(ctx context.Context, pathID, taskID int64) (Submission, error) {
	uid, err := requireUser(ctx)
	if err != nil {
		return Submission{}, err
	}
	if pathID <= 0 || taskID <= 0 {
		return Submission{}, ErrInvalidID
	}
	if _, _, _, err := s.requireAccessible(ctx, uid, pathID, taskID); err != nil {
		return Submission{}, err
	}
	sub, ok, err := s.repo.LatestSubmission(ctx, uid, pathID, taskID)
	if err != nil {
		return Submission{}, fmt.Errorf("latest submission: %w", err)
	}
	if !ok {
		return Submission{}, ErrSubmissionNotFound
	}
	return Submission(sub), nil
}
