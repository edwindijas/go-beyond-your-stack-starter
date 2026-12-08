// Package controllers translates HTTP requests into learning_paths service calls.
package controllers

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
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
	GeneratePath(ctx context.Context, targetSkillID int64) (repositories.GeneratedPath, error)
}

// maxBodyBytes caps a request body.
const maxBodyBytes = 1 << 10

type generatePathRequest struct {
	TargetSkillID int64 `json:"target_skill_id"`
}

type generatedPathResource struct {
	userPathResource
	TaskCount int64 `json:"task_count"`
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

// GeneratePath handles POST /api/v1/users/me/paths.
func (c *Controller) GeneratePath(w http.ResponseWriter, r *http.Request) {
	var req generatePathRequest
	if err := decodeBody(w, r, &req); err != nil {
		apperrors.WriteError(w, err)
		return
	}
	p, err := c.service.GeneratePath(r.Context(), req.TargetSkillID)
	if err != nil {
		apperrors.WriteError(w, mapError(err))
		return
	}
	response.Write(w, http.StatusCreated, true, "Learning path created", generatedPathResource{
		userPathResource: userPathResource{
			ID:        p.ID,
			Skill:     skillResource{ID: p.SkillID, Name: p.SkillName, Type: p.SkillType},
			Completed: p.Completed,
			StartedAt: p.StartedAt,
			UpdatedAt: p.UpdatedAt,
		},
		TaskCount: p.TaskCount,
	})
}

// decodeBody strictly decodes one JSON object (at most maxBodyBytes, no
// unknown fields) into dst.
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

// mapError converts service sentinel errors to *apperrors.AppError. Unknown
// errors become a generic 500 whose cause is logged but not returned.
func mapError(err error) error {
	switch {
	case errors.Is(err, services.ErrUnauthorized):
		return apperrors.New(http.StatusUnauthorized, "Unauthorized", err)
	case errors.Is(err, services.ErrInvalidSkill):
		return apperrors.New(http.StatusUnprocessableEntity, "target_skill_id must be a positive number", nil)
	case errors.Is(err, services.ErrSkillNotFound):
		return apperrors.New(http.StatusNotFound, "Skill not found", nil)
	case errors.Is(err, services.ErrTargetNoLanguage):
		return apperrors.New(http.StatusUnprocessableEntity, "Target skill is not a programming language", nil)
	}
	return apperrors.New(http.StatusInternalServerError, "Internal server error", err)
}
