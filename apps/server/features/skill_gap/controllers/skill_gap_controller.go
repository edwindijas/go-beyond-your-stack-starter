// Package controllers translates HTTP requests into skill_gap service calls.
package controllers

import (
	"context"
	"errors"
	"net/http"
	"strconv"

	apperrors "github.com/edwindijas/go-beyond-your-stack/apps/server/app/errors"
	"github.com/edwindijas/go-beyond-your-stack/apps/server/features/skill_gap/repositories"
	"github.com/edwindijas/go-beyond-your-stack/apps/server/features/skill_gap/services"
	"github.com/edwindijas/go-beyond-your-stack/apps/server/shared/response"
)

// Servicer is the service behavior the controller depends on.
type Servicer interface {
	Analyze(ctx context.Context, targetSkillID int64) (services.Analysis, error)
}

// Controller handles HTTP requests for the skill gap analysis.
type Controller struct {
	service Servicer
}

// New receives the service through its constructor.
func New(service Servicer) *Controller {
	return &Controller{service: service}
}

// GapAnalysis handles GET /api/v1/learning-paths/gap-analysis?target_skill_id=N.
// A missing, non-numeric, zero or negative id is answered with 422 before the
// service is called.
func (c *Controller) GapAnalysis(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(r.URL.Query().Get("target_skill_id"), 10, 64)
	if err != nil || id <= 0 {
		apperrors.WriteError(w, apperrors.New(http.StatusUnprocessableEntity, "target_skill_id must be a positive integer", nil))
		return
	}
	analysis, err := c.service.Analyze(r.Context(), id)
	if err != nil {
		apperrors.WriteError(w, mapError(err))
		return
	}
	response.Write(w, http.StatusOK, true, "Skill gap analysis retrieved", analysis)
}

// mapError converts service sentinel errors to *apperrors.AppError. Unknown
// errors become a generic 500 whose cause is logged but not returned.
func mapError(err error) error {
	switch {
	case errors.Is(err, services.ErrUnauthorized):
		return apperrors.New(http.StatusUnauthorized, "Unauthorized", nil)
	case errors.Is(err, repositories.ErrSkillNotFound):
		return apperrors.New(http.StatusNotFound, "Skill not found", nil)
	case errors.Is(err, services.ErrTargetNoLanguage):
		return apperrors.New(http.StatusUnprocessableEntity, "Target skill is not a programming language", nil)
	default:
		return apperrors.New(http.StatusInternalServerError, "Internal server error", err)
	}
}
