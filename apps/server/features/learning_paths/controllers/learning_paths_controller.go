// Package controllers translates HTTP requests into learning_paths service calls.
package controllers

import (
	"context"
	"errors"
	"net/http"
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

// mapError converts service sentinel errors to *apperrors.AppError. Unknown
// errors become a generic 500 whose cause is logged but not returned.
func mapError(err error) error {
	if errors.Is(err, services.ErrUnauthorized) {
		return apperrors.New(http.StatusUnauthorized, "Unauthorized", err)
	}
	return apperrors.New(http.StatusInternalServerError, "Internal server error", err)
}
