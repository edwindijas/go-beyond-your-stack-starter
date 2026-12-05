// Package controllers translates HTTP requests into status service calls.
package controllers

import (
	"context"
	"net/http"

	apperrors "github.com/edwindijas/go-beyond-your-stack/apps/server/app/errors"
	"github.com/edwindijas/go-beyond-your-stack/apps/server/shared/response"
)

// StatusGetter is the service behavior the controller depends on.
// *services.StatusService satisfies it.
type StatusGetter interface {
	GetStatus(ctx context.Context) (string, error)
}

// StatusController handles HTTP requests for the status feature.
type StatusController struct {
	service StatusGetter
}

// NewStatusController receives the service through its constructor.
func NewStatusController(service StatusGetter) *StatusController {
	return &StatusController{service: service}
}

// GetStatus handles GET /api/status.
func (c *StatusController) GetStatus(w http.ResponseWriter, r *http.Request) {
	status, err := c.service.GetStatus(r.Context())
	if err != nil {
		apperrors.WriteError(w, err)
		return
	}
	response.Write(w, http.StatusOK, true, "Server is up and running", map[string]string{"status": status})
}
