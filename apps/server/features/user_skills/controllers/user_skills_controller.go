// Package controllers translates HTTP requests into user_skills service calls.
package controllers

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"strings"
	"time"

	apperrors "github.com/edwindijas/go-beyond-your-stack/apps/server/app/errors"
	"github.com/edwindijas/go-beyond-your-stack/apps/server/features/user_skills/repositories"
	"github.com/edwindijas/go-beyond-your-stack/apps/server/features/user_skills/services"
	"github.com/edwindijas/go-beyond-your-stack/apps/server/shared/response"
)

const maxBodyBytes = 1 << 20

// UserSkillsServicer is the service behavior the controller depends on.
// *services.Service satisfies it.
type UserSkillsServicer interface {
	List(ctx context.Context) ([]repositories.UserSkill, error)
	Get(ctx context.Context, id string) (repositories.UserSkill, error)
	Add(ctx context.Context, in services.AddInput) (repositories.UserSkill, error)
	UpdateLevel(ctx context.Context, id, level string) (repositories.UserSkill, error)
	ListAvailable(ctx context.Context) ([]repositories.SkillRef, error)
	Remove(ctx context.Context, id string) error
}

// UserSkillsController handles HTTP requests for the signed-in user's skills.
type UserSkillsController struct {
	service UserSkillsServicer
}

// NewUserSkillsController receives the service through its constructor.
func NewUserSkillsController(service UserSkillsServicer) *UserSkillsController {
	return &UserSkillsController{service: service}
}

type skillRefResource struct {
	ID   int64  `json:"id"`
	Name string `json:"name"`
	Type string `json:"type"`
}

type userSkillResource struct {
	ID         string           `json:"id"`
	Skill      skillRefResource `json:"skill"`
	SkillLevel string           `json:"skill_level"`
	Locked     bool             `json:"locked"`
	CreatedAt  time.Time        `json:"created_at"`
	UpdatedAt  time.Time        `json:"updated_at"`
}

type createRequest struct {
	SkillID    int64  `json:"skill_id"`
	SkillLevel string `json:"skill_level"`
}

type updateRequest struct {
	SkillLevel string `json:"skill_level"`
}

// Create handles POST /api/v1/users/me/skills.
func (c *UserSkillsController) Create(w http.ResponseWriter, r *http.Request) {
	var req createRequest
	if err := decodeBody(w, r, &req); err != nil {
		apperrors.WriteError(w, err)
		return
	}
	us, err := c.service.Add(r.Context(), services.AddInput{
		SkillID:    req.SkillID,
		SkillLevel: req.SkillLevel,
	})
	if err != nil {
		apperrors.WriteError(w, mapError(err))
		return
	}
	response.Write(w, http.StatusCreated, true, "User skill created", toResource(us))
}

// List handles GET /api/v1/users/me/skills.
func (c *UserSkillsController) List(w http.ResponseWriter, r *http.Request) {
	items, err := c.service.List(r.Context())
	if err != nil {
		apperrors.WriteError(w, mapError(err))
		return
	}
	out := make([]userSkillResource, 0, len(items))
	for _, it := range items {
		out = append(out, toResource(it))
	}
	response.Write(w, http.StatusOK, true, "User skills retrieved", out)
}

// ListAvailable handles GET /api/v1/users/me/skills/available.
func (c *UserSkillsController) ListAvailable(w http.ResponseWriter, r *http.Request) {
	items, err := c.service.ListAvailable(r.Context())
	if err != nil {
		apperrors.WriteError(w, mapError(err))
		return
	}
	out := make([]skillRefResource, 0, len(items))
	for _, it := range items {
		out = append(out, skillRefResource{ID: it.ID, Name: it.Name, Type: it.Type})
	}
	response.Write(w, http.StatusOK, true, "Available skills retrieved", out)
}

// Get handles GET /api/v1/users/me/skills/{id}.
func (c *UserSkillsController) Get(w http.ResponseWriter, r *http.Request) {
	us, err := c.service.Get(r.Context(), r.PathValue("id"))
	if err != nil {
		apperrors.WriteError(w, mapError(err))
		return
	}
	response.Write(w, http.StatusOK, true, "User skill retrieved", toResource(us))
}

// Update handles PUT /api/v1/users/me/skills/{id}.
func (c *UserSkillsController) Update(w http.ResponseWriter, r *http.Request) {
	var req updateRequest
	if err := decodeBody(w, r, &req); err != nil {
		apperrors.WriteError(w, err)
		return
	}
	us, err := c.service.UpdateLevel(r.Context(), r.PathValue("id"), req.SkillLevel)
	if err != nil {
		apperrors.WriteError(w, mapError(err))
		return
	}
	response.Write(w, http.StatusOK, true, "User skill updated", toResource(us))
}

// Delete handles DELETE /api/v1/users/me/skills/{id}.
func (c *UserSkillsController) Delete(w http.ResponseWriter, r *http.Request) {
	if err := c.service.Remove(r.Context(), r.PathValue("id")); err != nil {
		apperrors.WriteError(w, mapError(err))
		return
	}
	response.Write(w, http.StatusOK, true, "User skill deleted", nil)
}

func toResource(us repositories.UserSkill) userSkillResource {
	return userSkillResource{
		ID:         us.ID,
		Skill:      skillRefResource{ID: us.Skill.ID, Name: us.Skill.Name, Type: us.Skill.Type},
		SkillLevel: us.SkillLevel,
		Locked:     us.Locked,
		CreatedAt:  us.CreatedAt,
		UpdatedAt:  us.UpdatedAt,
	}
}

// decodeBody strictly decodes a single JSON object (at most maxBodyBytes,
// no unknown fields) into dst.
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
	// encoding/json reports unknown fields only as a formatted string error.
	if strings.HasPrefix(err.Error(), "json: unknown field ") {
		return apperrors.New(http.StatusUnprocessableEntity, "Request body contains an unknown field", nil)
	}
	return apperrors.New(http.StatusBadRequest, "Invalid request body", nil)
}

// mapError converts service sentinel errors to *apperrors.AppError. Unknown
// errors become a generic 500 whose cause is logged but not returned.
func mapError(err error) error {
	switch {
	case errors.Is(err, services.ErrUnauthorized):
		return apperrors.New(http.StatusUnauthorized, "Unauthorized", err)
	case errors.Is(err, services.ErrInvalidInput):
		msg := strings.TrimSuffix(err.Error(), ": "+services.ErrInvalidInput.Error())
		return apperrors.New(http.StatusUnprocessableEntity, msg, nil)
	case errors.Is(err, services.ErrNotFound):
		return apperrors.New(http.StatusNotFound, "User skill not found", nil)
	case errors.Is(err, services.ErrSkillNotFound):
		return apperrors.New(http.StatusNotFound, "Skill not found", nil)
	case errors.Is(err, services.ErrLocked):
		return apperrors.New(http.StatusConflict, "This skill is locked and cannot be changed or removed", nil)
	case errors.Is(err, services.ErrDuplicate):
		return apperrors.New(http.StatusConflict, "Skill already added", nil)
	default:
		return apperrors.New(http.StatusInternalServerError, "Internal server error", err)
	}
}
