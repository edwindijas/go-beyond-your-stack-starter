// Package controllers translates HTTP requests into profile service calls.
package controllers

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"strings"
	"time"

	apperrors "github.com/edwindijas/go-beyond-your-stack/apps/server/app/errors"
	"github.com/edwindijas/go-beyond-your-stack/apps/server/features/profile/repositories"
	"github.com/edwindijas/go-beyond-your-stack/apps/server/features/profile/services"
	"github.com/edwindijas/go-beyond-your-stack/apps/server/shared/response"
)

const maxBodyBytes = 1 << 20

// ProfileServicer is the service behavior the controller depends on.
// *services.Service satisfies it.
type ProfileServicer interface {
	Get(ctx context.Context) (repositories.Profile, error)
	Update(ctx context.Context, in services.UpdateInput) (repositories.Profile, error)
}

// ProfileController handles HTTP requests for the signed-in user's profile.
type ProfileController struct {
	service ProfileServicer
}

// NewProfileController receives the service through its constructor.
func NewProfileController(service ProfileServicer) *ProfileController {
	return &ProfileController{service: service}
}

type skillRefResource struct {
	ID   int64  `json:"id"`
	Name string `json:"name"`
	Type string `json:"type"`
}

type profileSkillResource struct {
	ID         string           `json:"id"`
	Skill      skillRefResource `json:"skill"`
	SkillLevel string           `json:"skill_level"`
	Locked     bool             `json:"locked"`
	CreatedAt  time.Time        `json:"created_at"`
	UpdatedAt  time.Time        `json:"updated_at"`
}

type profileResource struct {
	FirstName string                 `json:"first_name"`
	LastName  string                 `json:"last_name"`
	Username  *string                `json:"username"`
	Email     string                 `json:"email"`
	Skills    []profileSkillResource `json:"skills"`
}

// updateRequest holds the editable fields. A null or missing username clears
// it; missing names fail validation in the service.
type updateRequest struct {
	FirstName string  `json:"first_name"`
	LastName  string  `json:"last_name"`
	Username  *string `json:"username"`
}

// Get handles GET /api/v1/users/me/profile.
func (c *ProfileController) Get(w http.ResponseWriter, r *http.Request) {
	p, err := c.service.Get(r.Context())
	if err != nil {
		apperrors.WriteError(w, mapError(err))
		return
	}
	response.Write(w, http.StatusOK, true, "Profile retrieved", toResource(p))
}

// Update handles PUT /api/v1/users/me/profile.
func (c *ProfileController) Update(w http.ResponseWriter, r *http.Request) {
	var req updateRequest
	if err := decodeBody(w, r, &req); err != nil {
		apperrors.WriteError(w, err)
		return
	}
	in := services.UpdateInput{FirstName: req.FirstName, LastName: req.LastName}
	if req.Username != nil {
		in.Username = *req.Username
	}
	p, err := c.service.Update(r.Context(), in)
	if err != nil {
		apperrors.WriteError(w, mapError(err))
		return
	}
	response.Write(w, http.StatusOK, true, "Profile updated", toResource(p))
}

func toResource(p repositories.Profile) profileResource {
	skills := make([]profileSkillResource, 0, len(p.Skills))
	for _, s := range p.Skills {
		skills = append(skills, profileSkillResource{
			ID:         s.ID,
			Skill:      skillRefResource{ID: s.Skill.ID, Name: s.Skill.Name, Type: s.Skill.Type},
			SkillLevel: s.SkillLevel,
			Locked:     s.Locked,
			CreatedAt:  s.CreatedAt,
			UpdatedAt:  s.UpdatedAt,
		})
	}
	return profileResource{
		FirstName: p.FirstName,
		LastName:  p.LastName,
		Username:  p.Username,
		Email:     p.Email,
		Skills:    skills,
	}
}

// decodeBody strictly decodes a single JSON object (at most maxBodyBytes,
// no unknown fields) into dst. Unknown fields answer 422.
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
	case errors.Is(err, services.ErrInvalidInput):
		msg := strings.TrimPrefix(err.Error(), services.ErrInvalidInput.Error()+": ")
		return apperrors.New(http.StatusUnprocessableEntity, msg, nil)
	case errors.Is(err, services.ErrNotFound):
		return apperrors.New(http.StatusNotFound, "User not found", nil)
	case errors.Is(err, services.ErrUsernameTaken):
		return apperrors.New(http.StatusConflict, "Username already taken", nil)
	default:
		return apperrors.New(http.StatusInternalServerError, "Internal server error", err)
	}
}
