// Package services holds the business rules of the learning_assistant
// feature. The assistant keeps no state: the caller sends the conversation
// with every request.
package services

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"unicode/utf8"

	"github.com/edwindijas/go-beyond-your-stack/apps/server/internal/llm"
	"github.com/edwindijas/go-beyond-your-stack/apps/server/internal/llm/prompts"
)

// introRequest stands in for the learner's request for the introduction.
const introRequest = "Please introduce this task to me."

// pathIntroRequest stands in for the learner's request for the path summary.
const pathIntroRequest = "Please summarise this learning path for me."

// Limits on a chat request.
const (
	// MaxMessages is the most messages a request may carry.
	MaxMessages = 30
	// MaxMessageRunes is the longest single message.
	MaxMessageRunes = 4000
	// MaxTotalRunes is the longest sum of all messages.
	MaxTotalRunes = 40000
	// MaxCodeRunes is the longest code attachment. It matches the submission limit.
	MaxCodeRunes = 20000
)

// Errors returned by Chat, besides the llm errors, which pass through.
var (
	// ErrUnauthorized means the context carries no user.
	ErrUnauthorized = errors.New("unauthorized")
	// ErrInvalidID means a path or task id is not a positive number.
	ErrInvalidID = errors.New("invalid id")
	// ErrTaskNotFound means the task is missing, not in the path, or the path is not the caller's.
	ErrTaskNotFound = errors.New("task not found")
	// ErrPathNotFound means the skill is unknown, has no language or the path
	// source is not set up.
	ErrPathNotFound = errors.New("learning path not found")
	// ErrInvalidInput means the messages or code break the limits. It is
	// wrapped with a reason that is safe to show to the learner.
	ErrInvalidInput = errors.New("invalid input")
)

// TaskLockedError means the task comes after the learner's current task.
type TaskLockedError struct{ CurrentTaskID int64 }

// Error implements error.
func (e *TaskLockedError) Error() string {
	return fmt.Sprintf("task is locked: complete task %d first", e.CurrentTaskID)
}

// TaskSource supplies the authoritative context of a task the caller may open.
// It returns ErrUnauthorized, ErrInvalidID, ErrTaskNotFound or
// *TaskLockedError. The app wires it to the learning_paths service, so the two
// features do not import each other.
type TaskSource interface {
	LearningContext(ctx context.Context, pathID, taskID int64) (LearningContext, error)
}

// PathSource supplies the authoritative context of the learning path for a
// target skill, for the signed-in learner only. It returns ErrUnauthorized,
// ErrInvalidID or ErrPathNotFound. The app wires it to the learning_paths
// service.
type PathSource interface {
	PathContext(ctx context.Context, targetSkillID int64) (PathContext, error)
}

// Generator produces a reply. *llm.Service implements it.
type Generator interface {
	Generate(ctx context.Context, req llm.Request) (string, error)
}

// PromptRenderer renders a named prompt. *prompts.Library implements it.
type PromptRenderer interface {
	Render(name string, data any) (string, error)
}

// ChatInput is one chat request.
type ChatInput struct {
	// Messages is the conversation so far, oldest first. Empty asks for the
	// introduction of the task. Otherwise the last message is the question.
	Messages []llm.Message
	// Code is the learner's current code. It may be empty.
	Code string
	// Language is the language the learner selected. It is checked against
	// the task's languages.
	Language string
}

// Service answers learner questions about one task.
type Service struct {
	tasks   TaskSource
	paths   PathSource
	gen     Generator
	prompts PromptRenderer
}

// New returns a Service.
func New(tasks TaskSource, gen Generator, p PromptRenderer) *Service {
	return &Service{tasks: tasks, gen: gen, prompts: p}
}

// WithPathSource sets the source of the learning path chat and returns s.
func (s *Service) WithPathSource(p PathSource) *Service {
	s.paths = p
	return s
}

// ChatPath answers a question about the learner's learning path for a target
// skill. An empty conversation asks for the summary of the path. The path
// data comes from the server, never from the request.
func (s *Service) ChatPath(ctx context.Context, targetSkillID int64, in ChatInput) (llm.Message, error) {
	if targetSkillID <= 0 {
		return llm.Message{}, ErrInvalidID
	}
	if err := validate(in); err != nil {
		return llm.Message{}, err
	}
	if s.paths == nil {
		return llm.Message{}, ErrPathNotFound
	}
	pc, err := s.paths.PathContext(ctx, targetSkillID)
	if err != nil {
		return llm.Message{}, err
	}
	view := pc.view()
	base, err := s.prompts.Render(prompts.LearningPathAssistant, view)
	if err != nil {
		return llm.Message{}, fmt.Errorf("build prompt: %w", err)
	}
	turn := prompts.LearningPathAnswer
	msgs := append([]llm.Message(nil), in.Messages...)
	if len(msgs) == 0 {
		turn = prompts.LearningPathIntro
		msgs = []llm.Message{{Role: llm.RoleUser, Content: pathIntroRequest}}
	} else if msgs[0].Role == llm.RoleAssistant {
		msgs = append([]llm.Message{{Role: llm.RoleUser, Content: pathIntroRequest}}, msgs...)
	}
	mode, err := s.prompts.Render(turn, view)
	if err != nil {
		return llm.Message{}, fmt.Errorf("build prompt: %w", err)
	}
	text, err := s.gen.Generate(ctx, llm.Request{System: base + "\n\n" + mode, Messages: msgs})
	if err != nil {
		return llm.Message{}, err
	}
	return llm.Message{Role: llm.RoleAssistant, Content: text}, nil
}

// Chat checks the input and the learner's access to the task, builds the
// prompt from server-side data and returns the assistant's reply. The task
// context and the prompt are never taken from the request.
func (s *Service) Chat(ctx context.Context, pathID, taskID int64, in ChatInput) (llm.Message, error) {
	if pathID <= 0 || taskID <= 0 {
		return llm.Message{}, ErrInvalidID
	}
	if err := validate(in); err != nil {
		return llm.Message{}, err
	}
	lc, err := s.tasks.LearningContext(ctx, pathID, taskID)
	if err != nil {
		return llm.Message{}, err
	}
	lc = lc.withDefaults(in.Language)

	req, err := s.buildRequest(lc, in)
	if err != nil {
		return llm.Message{}, err
	}
	text, err := s.gen.Generate(ctx, req)
	if err != nil {
		return llm.Message{}, err
	}
	return llm.Message{Role: llm.RoleAssistant, Content: text}, nil
}

// buildRequest renders the system prompt (role, task context and the
// instruction for this turn) and appends the learner's code to the last user
// message. Learner text only ever appears in user messages.
func (s *Service) buildRequest(lc LearningContext, in ChatInput) (llm.Request, error) {
	base, err := s.prompts.Render(prompts.LearningAssistant, lc)
	if err != nil {
		return llm.Request{}, fmt.Errorf("build prompt: %w", err)
	}
	turn := prompts.LearningAnswerQuestion
	msgs := append([]llm.Message(nil), in.Messages...)
	if len(msgs) == 0 {
		turn = prompts.LearningExplainProblem
	}
	// The browser's history starts with the assistant's introduction, which
	// answered this request. Some providers require the first message to come
	// from the user, so restore it.
	if len(msgs) == 0 || msgs[0].Role == llm.RoleAssistant {
		msgs = append([]llm.Message{{Role: llm.RoleUser, Content: introRequest}}, msgs...)
	}
	mode, err := s.prompts.Render(turn, lc)
	if err != nil {
		return llm.Request{}, fmt.Errorf("build prompt: %w", err)
	}
	if code := strings.TrimSpace(in.Code); code != "" {
		last := &msgs[len(msgs)-1]
		last.Content += attachCode(lc.ProgrammingLanguage, code)
	}
	return llm.Request{System: base + "\n\n" + mode, Messages: msgs}, nil
}

// attachCode formats the learner's code as a fenced block that the code
// itself cannot close.
func attachCode(language, code string) string {
	fence := "```"
	for strings.Contains(code, fence) {
		fence += "`"
	}
	tag := ""
	if language != unknown {
		tag = language
	}
	return "\n\nMy current code:\n" + fence + tag + "\n" + code + "\n" + fence
}

func invalid(reason string) error { return fmt.Errorf("%w: %s", ErrInvalidInput, reason) }

// validate enforces the limits and the roles. Only user and assistant
// messages are allowed, so a request cannot carry a system message.
func validate(in ChatInput) error {
	if len(in.Messages) > MaxMessages {
		return invalid(fmt.Sprintf("at most %d messages are allowed", MaxMessages))
	}
	total := 0
	for _, m := range in.Messages {
		if m.Role != llm.RoleUser && m.Role != llm.RoleAssistant {
			return invalid("message role must be user or assistant")
		}
		if strings.TrimSpace(m.Content) == "" {
			return invalid("message content must not be empty")
		}
		n := utf8.RuneCountInString(m.Content)
		if n > MaxMessageRunes {
			return invalid(fmt.Sprintf("a message may have at most %d characters", MaxMessageRunes))
		}
		total += n
	}
	if total > MaxTotalRunes {
		return invalid("the conversation is too long")
	}
	if n := len(in.Messages); n > 0 && in.Messages[n-1].Role != llm.RoleUser {
		return invalid("the last message must be from the user")
	}
	if utf8.RuneCountInString(in.Code) > MaxCodeRunes {
		return invalid(fmt.Sprintf("code may have at most %d characters", MaxCodeRunes))
	}
	return nil
}
