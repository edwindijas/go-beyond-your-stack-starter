// Package controllers translates HTTP requests into learning_paths service calls.
package controllers

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"strconv"
	"strings"
	"time"

	apperrors "github.com/edwindijas/go-beyond-your-stack/apps/server/app/errors"
	"github.com/edwindijas/go-beyond-your-stack/apps/server/features/learning_paths/repositories"
	"github.com/edwindijas/go-beyond-your-stack/apps/server/features/learning_paths/services"
	"github.com/edwindijas/go-beyond-your-stack/apps/server/shared/response"
)

// Servicer is the service behavior the controller depends on.
type Servicer interface {
	ListSkills(ctx context.Context) ([]repositories.SkillRef, error)
	ListUserPaths(ctx context.Context) ([]repositories.UserPath, error)
	GetDashboard(ctx context.Context, tz string) (services.Dashboard, error)
	StartPath(ctx context.Context, targetSkillID int64) (services.StartResult, error)
	PreviewPath(ctx context.Context, targetSkillID int64) (services.Overview, error)
	GetOverview(ctx context.Context, pathID int64) (services.Overview, error)
	ListTasks(ctx context.Context, pathID int64) ([]services.TaskItem, error)
	GetProgress(ctx context.Context, pathID int64) (services.ProgressView, error)
	GetTaskOverview(ctx context.Context, pathID, taskID int64) (services.TaskOverview, error)
	GetQuestion(ctx context.Context, pathID, taskID int64, language string) (services.Question, error)
	SubmitAnswer(ctx context.Context, pathID, taskID int64, optionID, language string) (services.Verdict, error)
	CreateSubmission(ctx context.Context, pathID, taskID int64, language, code string) (services.Submission, error)
	LatestSubmission(ctx context.Context, pathID, taskID int64) (services.Submission, error)
}

// createSubmissionRequest is the body of POST .../tasks/{taskId}/submissions.
type createSubmissionRequest struct {
	Language string `json:"language"`
	Code     string `json:"code"`
}

// submissionCreatedResource is the 201 body. It leaves out the code.
type submissionCreatedResource struct {
	ID        int64     `json:"id"`
	Language  string    `json:"language"`
	Status    string    `json:"status"`
	CreatedAt time.Time `json:"created_at"`
}

// maxSubmissionBodyBytes caps a submission body. 20000 runes take at most
// 80000 bytes as UTF-8, and JSON escapes add some more.
const maxSubmissionBodyBytes = 100 << 10

// submitAnswerRequest is the body of POST .../tasks/{taskId}/answer.
type submitAnswerRequest struct {
	OptionID string `json:"option_id"`
	// Language is optional; empty keeps the task's default language.
	Language string `json:"language"`
}

// maxBodyBytes caps a request body.
const maxBodyBytes = 1 << 10

type generatePathRequest struct {
	TargetSkillID int64 `json:"target_skill_id"`
}

type generatedPathResource struct {
	userPathResource
	TaskCount  int64  `json:"task_count"`
	Created    bool   `json:"created"`
	NextTaskID *int64 `json:"next_task_id"`
}

// Controller handles HTTP requests for learning paths.
type Controller struct {
	service Servicer
}

// New receives the service through its constructor.
func New(service Servicer) *Controller {
	return &Controller{service: service}
}

type skillResource struct {
	ID   int64  `json:"id"`
	Name string `json:"name"`
	Type string `json:"type"`
}

type userPathResource struct {
	ID        int64         `json:"id"`
	Skill     skillResource `json:"skill"`
	Completed bool          `json:"completed"`
	StartedAt time.Time     `json:"started_at"`
	UpdatedAt time.Time     `json:"updated_at"`
}

// ListSkills handles GET /api/v1/learning-paths/skills.
func (c *Controller) ListSkills(w http.ResponseWriter, r *http.Request) {
	items, err := c.service.ListSkills(r.Context())
	if err != nil {
		apperrors.WriteError(w, mapError(err))
		return
	}
	out := make([]skillResource, 0, len(items))
	for _, s := range items {
		out = append(out, skillResource{ID: s.ID, Name: s.Name, Type: s.Type})
	}
	response.Write(w, http.StatusOK, true, "Learnable skills retrieved", out)
}

// ListUserPaths handles GET /api/v1/users/me/paths.
func (c *Controller) ListUserPaths(w http.ResponseWriter, r *http.Request) {
	items, err := c.service.ListUserPaths(r.Context())
	if err != nil {
		apperrors.WriteError(w, mapError(err))
		return
	}
	out := make([]userPathResource, 0, len(items))
	for _, p := range items {
		out = append(out, userPathResource{
			ID:        p.ID,
			Skill:     skillResource{ID: p.SkillID, Name: p.SkillName, Type: p.SkillType},
			Completed: p.Completed,
			StartedAt: p.StartedAt,
			UpdatedAt: p.UpdatedAt,
		})
	}
	response.Write(w, http.StatusOK, true, "Learning paths retrieved", out)
}

// GetDashboard handles GET /api/v1/users/me/dashboard?tz=<IANA zone>.
func (c *Controller) GetDashboard(w http.ResponseWriter, r *http.Request) {
	d, err := c.service.GetDashboard(r.Context(), r.URL.Query().Get("tz"))
	if err != nil {
		apperrors.WriteError(w, mapError(err))
		return
	}
	response.Write(w, http.StatusOK, true, "Dashboard retrieved", d)
}

// GeneratePath handles POST /api/v1/users/me/paths.
func (c *Controller) GeneratePath(w http.ResponseWriter, r *http.Request) {
	var req generatePathRequest
	if err := decodeBody(w, r, &req); err != nil {
		apperrors.WriteError(w, err)
		return
	}
	p, err := c.service.StartPath(r.Context(), req.TargetSkillID)
	if err != nil {
		apperrors.WriteError(w, mapError(err))
		return
	}
	status, msg := http.StatusOK, "Learning path retrieved"
	if p.Created {
		status, msg = http.StatusCreated, "Learning path created"
	}
	response.Write(w, status, true, msg, generatedPathResource{
		userPathResource: userPathResource{
			ID:        p.Path.ID,
			Skill:     skillResource{ID: p.Path.SkillID, Name: p.Path.SkillName, Type: p.Path.SkillType},
			Completed: p.Path.Completed,
			StartedAt: p.Path.StartedAt,
			UpdatedAt: p.Path.UpdatedAt,
		},
		TaskCount:  p.TaskCount,
		Created:    p.Created,
		NextTaskID: p.NextTaskID,
	})
}

// PreviewPath handles GET /api/v1/users/me/paths/preview?skill_id=.
func (c *Controller) PreviewPath(w http.ResponseWriter, r *http.Request) {
	skillID, err := strconv.ParseInt(r.URL.Query().Get("skill_id"), 10, 64)
	if err != nil || skillID <= 0 {
		skillID = 0 // the service answers ErrInvalidSkill (422)
	}
	o, err := c.service.PreviewPath(r.Context(), skillID)
	if err != nil {
		apperrors.WriteError(w, mapError(err))
		return
	}
	response.Write(w, http.StatusOK, true, "Learning path preview retrieved", o)
}

// GetOverview handles GET /api/v1/users/me/paths/{pathId}/overview.
func (c *Controller) GetOverview(w http.ResponseWriter, r *http.Request) {
	pathID, err := pathValueID(r, "pathId")
	if err != nil {
		apperrors.WriteError(w, mapError(err))
		return
	}
	o, err := c.service.GetOverview(r.Context(), pathID)
	if err != nil {
		apperrors.WriteError(w, mapError(err))
		return
	}
	response.Write(w, http.StatusOK, true, "Learning path overview retrieved", o)
}

// ListTasks handles GET /api/v1/users/me/paths/{pathId}/tasks.
func (c *Controller) ListTasks(w http.ResponseWriter, r *http.Request) {
	pathID, err := pathValueID(r, "pathId")
	if err != nil {
		apperrors.WriteError(w, mapError(err))
		return
	}
	items, err := c.service.ListTasks(r.Context(), pathID)
	if err != nil {
		apperrors.WriteError(w, mapError(err))
		return
	}
	if items == nil {
		items = []services.TaskItem{}
	}
	response.Write(w, http.StatusOK, true, "Learning path tasks retrieved", items)
}

// GetProgress handles GET /api/v1/users/me/paths/{pathId}/progress.
func (c *Controller) GetProgress(w http.ResponseWriter, r *http.Request) {
	pathID, err := pathValueID(r, "pathId")
	if err != nil {
		apperrors.WriteError(w, mapError(err))
		return
	}
	p, err := c.service.GetProgress(r.Context(), pathID)
	if err != nil {
		apperrors.WriteError(w, mapError(err))
		return
	}
	response.Write(w, http.StatusOK, true, "Learning path progress retrieved", p)
}

// GetTaskOverview handles GET /api/v1/users/me/paths/{pathId}/tasks/{taskId}/overview.
func (c *Controller) GetTaskOverview(w http.ResponseWriter, r *http.Request) {
	pathID, taskID, err := pathAndTaskIDs(r)
	if err != nil {
		apperrors.WriteError(w, mapError(err))
		return
	}
	t, err := c.service.GetTaskOverview(r.Context(), pathID, taskID)
	if err != nil {
		apperrors.WriteError(w, mapTaskError(err))
		return
	}
	response.Write(w, http.StatusOK, true, "Task overview retrieved", t)
}

// GetQuestion handles GET /api/v1/users/me/paths/{pathId}/tasks/{taskId}/question.
func (c *Controller) GetQuestion(w http.ResponseWriter, r *http.Request) {
	pathID, taskID, err := pathAndTaskIDs(r)
	if err != nil {
		apperrors.WriteError(w, mapError(err))
		return
	}
	q, err := c.service.GetQuestion(r.Context(), pathID, taskID, r.URL.Query().Get("language"))
	if err != nil {
		apperrors.WriteError(w, mapTaskError(err))
		return
	}
	response.Write(w, http.StatusOK, true, "Question retrieved", q)
}

// SubmitAnswer handles POST /api/v1/users/me/paths/{pathId}/tasks/{taskId}/answer.
func (c *Controller) SubmitAnswer(w http.ResponseWriter, r *http.Request) {
	pathID, taskID, err := pathAndTaskIDs(r)
	if err != nil {
		apperrors.WriteError(w, mapError(err))
		return
	}
	var req submitAnswerRequest
	if err := decodeBody(w, r, &req); err != nil {
		apperrors.WriteError(w, err)
		return
	}
	v, err := c.service.SubmitAnswer(r.Context(), pathID, taskID, req.OptionID, req.Language)
	if err != nil {
		apperrors.WriteError(w, mapTaskError(err))
		return
	}
	response.Write(w, http.StatusOK, true, "Answer checked", v)
}

// CreateSubmission handles POST /api/v1/users/me/paths/{pathId}/tasks/{taskId}/submissions.
func (c *Controller) CreateSubmission(w http.ResponseWriter, r *http.Request) {
	pathID, taskID, err := pathAndTaskIDs(r)
	if err != nil {
		apperrors.WriteError(w, mapError(err))
		return
	}
	var req createSubmissionRequest
	if err := decodeBodyLimit(w, r, &req, maxSubmissionBodyBytes); err != nil {
		apperrors.WriteError(w, err)
		return
	}
	s, err := c.service.CreateSubmission(r.Context(), pathID, taskID, req.Language, req.Code)
	if err != nil {
		apperrors.WriteError(w, mapTaskError(err))
		return
	}
	response.Write(w, http.StatusCreated, true, "Submission created", submissionCreatedResource{
		ID: s.ID, Language: s.Language, Status: s.Status, CreatedAt: s.CreatedAt,
	})
}

// LatestSubmission handles GET /api/v1/users/me/paths/{pathId}/tasks/{taskId}/submissions/latest.
func (c *Controller) LatestSubmission(w http.ResponseWriter, r *http.Request) {
	pathID, taskID, err := pathAndTaskIDs(r)
	if err != nil {
		apperrors.WriteError(w, mapError(err))
		return
	}
	s, err := c.service.LatestSubmission(r.Context(), pathID, taskID)
	if err != nil {
		apperrors.WriteError(w, mapTaskError(err))
		return
	}
	response.Write(w, http.StatusOK, true, "Submission retrieved", s)
}

// pathValueID parses a positive int64 path parameter.
func pathValueID(r *http.Request, name string) (int64, error) {
	id, err := strconv.ParseInt(r.PathValue(name), 10, 64)
	if err != nil || id <= 0 {
		return 0, services.ErrInvalidID
	}
	return id, nil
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

// decodeBody strictly decodes one JSON object (at most maxBodyBytes, no
// unknown fields) into dst.
func decodeBody(w http.ResponseWriter, r *http.Request, dst any) error {
	return decodeBodyLimit(w, r, dst, maxBodyBytes)
}

// decodeBodyLimit is decodeBody with a caller-chosen size limit.
func decodeBodyLimit(w http.ResponseWriter, r *http.Request, dst any, limit int64) error {
	dec := json.NewDecoder(http.MaxBytesReader(w, r.Body, limit))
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

// mapTaskError is mapError for task endpoints. A missing task, a task of
// another path and a path that is missing or not the caller's all give the
// same 404 body, so the response does not reveal which one applies.
func mapTaskError(err error) error {
	if errors.Is(err, services.ErrPathNotFound) {
		err = services.ErrTaskNotFound
	}
	return mapError(err)
}

// mapError converts service sentinel errors to *apperrors.AppError. Unknown
// errors become a generic 500 whose cause is logged but not returned.
func mapError(err error) error {
	var locked *services.TaskLockedError
	if errors.As(err, &locked) {
		// The locked task is the caller's own, so naming the current task
		// leaks nothing. The body carries no title or question.
		return apperrors.NewWithData(http.StatusForbidden, "Complete your current task first",
			map[string]int64{"current_task_id": locked.CurrentTaskID}, nil)
	}
	switch {
	case errors.Is(err, services.ErrUnauthorized):
		return apperrors.New(http.StatusUnauthorized, "Unauthorized", err)
	case errors.Is(err, services.ErrInvalidSkill):
		return apperrors.New(http.StatusUnprocessableEntity, "target_skill_id must be a positive number", nil)
	case errors.Is(err, services.ErrSkillNotFound):
		return apperrors.New(http.StatusNotFound, "Skill not found", nil)
	case errors.Is(err, services.ErrPathNotFound):
		return apperrors.New(http.StatusNotFound, "Learning path not found", nil)
	case errors.Is(err, services.ErrTaskNotFound):
		return apperrors.New(http.StatusNotFound, "Task not found", nil)
	case errors.Is(err, services.ErrQuestionNotFound):
		return apperrors.New(http.StatusNotFound, "Question not found", nil)
	case errors.Is(err, services.ErrInvalidOption):
		return apperrors.New(http.StatusUnprocessableEntity, "option_id is not an option of this question", nil)
	case errors.Is(err, services.ErrInvalidLanguage):
		return apperrors.New(http.StatusUnprocessableEntity, "language is not available for this task", nil)
	case errors.Is(err, services.ErrInvalidSubmission):
		return apperrors.New(http.StatusUnprocessableEntity, "Invalid submission", nil)
	case errors.Is(err, services.ErrTaskCompleted):
		return apperrors.New(http.StatusConflict, "Task already completed", nil)
	case errors.Is(err, services.ErrSubmissionNotFound):
		return apperrors.New(http.StatusNotFound, "Submission not found", nil)
	case errors.Is(err, services.ErrNothingToLearn):
		return apperrors.New(http.StatusUnprocessableEntity, "Nothing to learn", nil)
	case errors.Is(err, services.ErrInvalidTimezone):
		return apperrors.New(http.StatusUnprocessableEntity, "tz must be an IANA time zone name", nil)
	case errors.Is(err, services.ErrInvalidID):
		return apperrors.New(http.StatusUnprocessableEntity, "id must be a positive number", nil)
	case errors.Is(err, services.ErrTargetNoLanguage):
		return apperrors.New(http.StatusUnprocessableEntity, "Target skill is not a programming language", nil)
	}
	return apperrors.New(http.StatusInternalServerError, "Internal server error", err)
}
