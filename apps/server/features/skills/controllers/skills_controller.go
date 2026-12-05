// Package controllers translates HTTP requests into skills service calls.
package controllers

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strconv"
	"strings"
	"unicode/utf8"

	apperrors "github.com/edwindijas/go-beyond-your-stack/apps/server/app/errors"
	"github.com/edwindijas/go-beyond-your-stack/apps/server/features/skills/services"
	"github.com/edwindijas/go-beyond-your-stack/apps/server/shared/response"
)

const (
	maxBodyBytes  = 1 << 20
	maxNameLength = 255
)

// SkillsServicer is the service behavior the controller depends on.
// *services.SkillsService satisfies it.
type SkillsServicer interface {
	Create(ctx context.Context, name string, parentID *int64) (services.SkillView, error)
	Get(ctx context.Context, id int64) (services.SkillView, error)
	ListRoots(ctx context.Context) ([]services.SkillView, error)
	ListAll(ctx context.Context) ([]services.SkillView, error)
	ListChildren(ctx context.Context, parentID int64) ([]services.SkillView, error)
	Update(ctx context.Context, id int64, name string, parentID *int64) (services.SkillView, error)
	Delete(ctx context.Context, id int64) error
}

// SkillsController handles HTTP requests for the skills feature.
type SkillsController struct {
	service SkillsServicer
}

// NewSkillsController receives the service through its constructor.
func NewSkillsController(service SkillsServicer) *SkillsController {
	return &SkillsController{service: service}
}

// Create handles POST /api/skills.
func (c *SkillsController) Create(w http.ResponseWriter, r *http.Request) {
	name, parentID, err := decodeSkillBody(w, r)
	if err != nil {
		apperrors.WriteError(w, err)
		return
	}
	view, err := c.service.Create(r.Context(), name, parentID)
	if err != nil {
		apperrors.WriteError(w, err)
		return
	}
	response.Write(w, http.StatusCreated, true, "Skill created", toSkillResource(view))
}

// List handles GET /api/skills. Without all=true it lists root skills.
func (c *SkillsController) List(w http.ResponseWriter, r *http.Request) {
	var all bool
	switch r.URL.Query().Get("all") {
	case "", "false":
	case "true":
		all = true
	default:
		apperrors.WriteError(w, apperrors.New(http.StatusBadRequest, "Invalid value for query parameter 'all': must be 'true' or 'false'", nil))
		return
	}

	var (
		views []services.SkillView
		err   error
	)
	if all {
		views, err = c.service.ListAll(r.Context())
	} else {
		views, err = c.service.ListRoots(r.Context())
	}
	if err != nil {
		apperrors.WriteError(w, err)
		return
	}
	response.Write(w, http.StatusOK, true, "Skills retrieved", toSkillResources(views))
}

// Get handles GET /api/skills/{id}.
func (c *SkillsController) Get(w http.ResponseWriter, r *http.Request) {
	id, err := parseID(r)
	if err != nil {
		apperrors.WriteError(w, err)
		return
	}
	view, err := c.service.Get(r.Context(), id)
	if err != nil {
		apperrors.WriteError(w, err)
		return
	}
	response.Write(w, http.StatusOK, true, "Skill retrieved", toSkillResource(view))
}

// Update handles PUT /api/skills/{id}, replacing name and parent_id.
func (c *SkillsController) Update(w http.ResponseWriter, r *http.Request) {
	id, err := parseID(r)
	if err != nil {
		apperrors.WriteError(w, err)
		return
	}
	name, parentID, err := decodeSkillBody(w, r)
	if err != nil {
		apperrors.WriteError(w, err)
		return
	}
	view, err := c.service.Update(r.Context(), id, name, parentID)
	if err != nil {
		apperrors.WriteError(w, err)
		return
	}
	response.Write(w, http.StatusOK, true, "Skill updated", toSkillResource(view))
}

// Delete handles DELETE /api/skills/{id}.
func (c *SkillsController) Delete(w http.ResponseWriter, r *http.Request) {
	id, err := parseID(r)
	if err != nil {
		apperrors.WriteError(w, err)
		return
	}
	if err := c.service.Delete(r.Context(), id); err != nil {
		apperrors.WriteError(w, err)
		return
	}
	response.Write(w, http.StatusOK, true, "Skill deleted", nil)
}

// ListChildren handles GET /api/skills/{id}/children.
func (c *SkillsController) ListChildren(w http.ResponseWriter, r *http.Request) {
	id, err := parseID(r)
	if err != nil {
		apperrors.WriteError(w, err)
		return
	}
	views, err := c.service.ListChildren(r.Context(), id)
	if err != nil {
		apperrors.WriteError(w, err)
		return
	}
	response.Write(w, http.StatusOK, true, "Child skills retrieved", toSkillResources(views))
}

func toSkillResources(views []services.SkillView) []skillResource {
	out := make([]skillResource, 0, len(views))
	for _, v := range views {
		out = append(out, toSkillResource(v))
	}
	return out
}

// parseID reads and validates the {id} path segment (integer >= 1).
func parseID(r *http.Request) (int64, error) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil || id < 1 {
		return 0, apperrors.New(http.StatusBadRequest, "Invalid skill id: must be an integer >= 1", nil)
	}
	return id, nil
}

// decodeSkillBody reads, strictly decodes and validates a skill request body.
// It returns an *apperrors.AppError describing the failure, if any.
func decodeSkillBody(w http.ResponseWriter, r *http.Request) (string, *int64, error) {
	data, err := io.ReadAll(http.MaxBytesReader(w, r.Body, maxBodyBytes))
	if err != nil {
		var tooLarge *http.MaxBytesError
		if errors.As(err, &tooLarge) {
			return "", nil, apperrors.New(http.StatusRequestEntityTooLarge, "Request body too large", nil)
		}
		return "", nil, apperrors.New(http.StatusBadRequest, "Invalid request body", nil)
	}

	in, err := parseSkillInput(data)
	if err != nil {
		var typeErr *json.UnmarshalTypeError
		if errors.As(err, &typeErr) {
			switch typeErr.Field {
			case "name":
				return "", nil, apperrors.New(http.StatusUnprocessableEntity, "Field 'name' must be a string", nil)
			case "parent_id":
				return "", nil, apperrors.New(http.StatusUnprocessableEntity, "Field 'parent_id' must be null or an integer >= 1", nil)
			}
		}
		return "", nil, apperrors.New(http.StatusBadRequest, "Invalid request body", nil)
	}

	if in.Name == nil {
		return "", nil, apperrors.New(http.StatusUnprocessableEntity, "Field 'name' is required", nil)
	}
	name := strings.TrimSpace(*in.Name)
	if n := utf8.RuneCountInString(name); n < 1 || n > maxNameLength {
		return "", nil, apperrors.New(http.StatusUnprocessableEntity, "Field 'name' must be between 1 and 255 characters after trimming", nil)
	}
	if in.ParentID != nil && *in.ParentID < 1 {
		return "", nil, apperrors.New(http.StatusUnprocessableEntity, "Field 'parent_id' must be null or an integer >= 1", nil)
	}
	return name, in.ParentID, nil
}
