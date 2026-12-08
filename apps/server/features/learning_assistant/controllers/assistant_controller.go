// Package controllers translates HTTP requests into learning_assistant service calls.
package controllers

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"strconv"
	"strings"

	apperrors "github.com/edwindijas/go-beyond-your-stack/apps/server/app/errors"
	"github.com/edwindijas/go-beyond-your-stack/apps/server/features/learning_assistant/services"
	"github.com/edwindijas/go-beyond-your-stack/apps/server/internal/llm"
	"github.com/edwindijas/go-beyond-your-stack/apps/server/shared/response"
)

// maxBodyBytes caps a request body: the message and code limits in runes, at
// up to 4 bytes each, plus JSON overhead.
const maxBodyBytes = 256 << 10

// Servicer is the service behaviour the controller depends on.
type Servicer interface {
	Chat(ctx context.Context, pathID, taskID int64, in services.ChatInput) (llm.Message, error)
}

// PathServicer is the learning path chat behaviour the controller depends on.
type PathServicer interface {
	ChatPath(ctx context.Context, targetSkillID int64, in services.ChatInput) (llm.Message, error)
}

// Controller handles the assistant endpoints.
type Controller struct {
	service Servicer
	paths   PathServicer
}

// New returns a Controller.
func New(service Servicer) *Controller { return &Controller{service: service} }

// WithPaths sets the learning path chat service and returns c.
func (c *Controller) WithPaths(p PathServicer) *Controller {
	c.paths = p
	return c
}

type messageResource struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

type chatRequest struct {
	Messages []messageResource `json:"messages"`
	Code     string            `json:"code"`
	Language string            `json:"language"`
}

type chatResponse struct {
	Message messageResource `json:"message"`
}

// Chat handles POST /api/v1/users/me/paths/{pathId}/tasks/{taskId}/assistant/chat.
// An empty messages list asks for the introduction of the task.
func (c *Controller) Chat(w http.ResponseWriter, r *http.Request) {
	pathID, taskID, err := pathAndTaskIDs(r)
	if err != nil {
		apperrors.WriteError(w, mapError(err))
		return
	}
	var req chatRequest
	if err := decodeBody(w, r, &req); err != nil {
		apperrors.WriteError(w, err)
		return
	}
	in := services.ChatInput{Code: req.Code, Language: req.Language}
	for _, m := range req.Messages {
		in.Messages = append(in.Messages, llm.Message{Role: llm.Role(m.Role), Content: m.Content})
	}
	reply, err := c.service.Chat(r.Context(), pathID, taskID, in)
	if err != nil {
		apperrors.WriteError(w, mapError(err))
		return
	}
	response.Write(w, http.StatusOK, true, "Assistant replied", chatResponse{
		Message: messageResource{Role: string(reply.Role), Content: reply.Content},
	})
}

// ChatPath handles POST /api/v1/learning-paths/{skillId}/assistant/chat. An
// empty messages list asks for the summary of the learning path.
func (c *Controller) ChatPath(w http.ResponseWriter, r *http.Request) {
	skillID, err := pathValueID(r, "skillId")
	if err != nil {
		apperrors.WriteError(w, mapError(err))
		return
	}
	var req chatRequest
	if err := decodeBody(w, r, &req); err != nil {
		apperrors.WriteError(w, err)
		return
	}
	in := services.ChatInput{}
	for _, m := range req.Messages {
		in.Messages = append(in.Messages, llm.Message{Role: llm.Role(m.Role), Content: m.Content})
	}
	reply, err := c.paths.ChatPath(r.Context(), skillID, in)
	if err != nil {
		apperrors.WriteError(w, mapError(err))
		return
	}
	response.Write(w, http.StatusOK, true, "Assistant replied", chatResponse{
		Message: messageResource{Role: string(reply.Role), Content: reply.Content},
	})
}

func pathAndTaskIDs(r *http.Request) (pathID, taskID int64, err error) {
	if pathID, err = pathValueID(r, "pathId"); err != nil {
		return 0, 0, err
	}
	if taskID, err = pathValueID(r, "taskId"); err != nil {
		return 0, 0, err
	}
	return pathID, taskID, nil
}

func pathValueID(r *http.Request, name string) (int64, error) {
	id, err := strconv.ParseInt(r.PathValue(name), 10, 64)
	if err != nil || id <= 0 {
		return 0, services.ErrInvalidID
	}
	return id, nil
}

// decodeBody strictly decodes one JSON object into dst.
func decodeBody(w http.ResponseWriter, r *http.Request, dst any) error {
	dec := json.NewDecoder(http.MaxBytesReader(w, r.Body, maxBodyBytes))
	dec.DisallowUnknownFields()
	err := dec.Decode(dst)
	if err == nil {
		if dec.More() {
			return apperrors.New(http.StatusBadRequest, "Invalid request body", nil)
		}
		return nil
	}
	var tooLarge *http.MaxBytesError
	if errors.As(err, &tooLarge) {
		return apperrors.New(http.StatusRequestEntityTooLarge, "Request body too large", err)
	}
	var typeErr *json.UnmarshalTypeError
	if errors.As(err, &typeErr) && typeErr.Field != "" {
		return apperrors.New(http.StatusUnprocessableEntity, "Field '"+typeErr.Field+"' has the wrong type", nil)
	}
	if strings.HasPrefix(err.Error(), "json: unknown field ") {
		return apperrors.New(http.StatusUnprocessableEntity, "Request contains an unknown field", nil)
	}
	return apperrors.New(http.StatusBadRequest, "Invalid request body", nil)
}

// mapError converts service and llm errors to *apperrors.AppError. The cause
// is logged by apperrors.WriteError and never sent to the client, so provider
// text stays on the server.
func mapError(err error) error {
	var locked *services.TaskLockedError
	if errors.As(err, &locked) {
		return apperrors.NewWithData(http.StatusForbidden, "Complete your current task first",
			map[string]int64{"current_task_id": locked.CurrentTaskID}, nil)
	}
	switch {
	case errors.Is(err, services.ErrUnauthorized):
		return apperrors.New(http.StatusUnauthorized, "Unauthorized", err)
	case errors.Is(err, services.ErrInvalidID):
		return apperrors.New(http.StatusUnprocessableEntity, "id must be a positive number", nil)
	case errors.Is(err, services.ErrTaskNotFound):
		return apperrors.New(http.StatusNotFound, "Task not found", nil)
	case errors.Is(err, services.ErrPathNotFound):
		return apperrors.New(http.StatusNotFound, "Learning path not found", nil)
	case errors.Is(err, services.ErrInvalidInput):
		return apperrors.New(http.StatusUnprocessableEntity, clientReason(err), nil)
	case errors.Is(err, llm.ErrNotConfigured):
		return apperrors.New(http.StatusServiceUnavailable, "The learning assistant is not available right now", nil)
	case errors.Is(err, llm.ErrTimeout):
		return apperrors.New(http.StatusGatewayTimeout, "The learning assistant took too long to answer. Try again", err)
	case errors.Is(err, context.Canceled):
		return apperrors.New(http.StatusRequestTimeout, "Request canceled", nil)
	case errors.Is(err, llm.ErrProvider), errors.Is(err, llm.ErrEmptyResponse):
		return apperrors.New(http.StatusBadGateway, "The learning assistant could not answer. Try again", err)
	}
	return apperrors.New(http.StatusInternalServerError, "Internal server error", err)
}

// clientReason returns the learner-safe reason that the service appends after
// "invalid input: ".
func clientReason(err error) string {
	if _, reason, ok := strings.Cut(err.Error(), services.ErrInvalidInput.Error()+": "); ok {
		return reason
	}
	return "Invalid request"
}
