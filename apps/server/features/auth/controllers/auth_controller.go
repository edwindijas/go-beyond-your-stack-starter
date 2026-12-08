// Package controllers translates HTTP requests into auth service calls.
package controllers

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/edwindijas/go-beyond-your-stack/apps/server/app/middleware"

	apperrors "github.com/edwindijas/go-beyond-your-stack/apps/server/app/errors"
	"github.com/edwindijas/go-beyond-your-stack/apps/server/features/auth/repositories"
	"github.com/edwindijas/go-beyond-your-stack/apps/server/features/auth/services"
	"github.com/edwindijas/go-beyond-your-stack/apps/server/shared/response"
)

const (
	maxBodyBytes = 1 << 20

	msgInvalidBody        = "Invalid request body"
	msgUnauthorized       = "Unauthorized"
	msgInvalidCredentials = "Invalid email or password"
	msgIncorrectPassword  = "Current password is incorrect"
	msgInvalidResetToken  = "Invalid or expired reset token"
	msgForgotPassword     = "If the account exists, a reset message has been sent"
)

// AuthServicer is the service behavior the controller depends on.
// *services.AuthService satisfies it.
type AuthServicer interface {
	SignUp(ctx context.Context, in services.SignUpInput) (services.AuthResult, error)
	SignIn(ctx context.Context, in services.SignInInput) (services.AuthResult, error)
	Refresh(ctx context.Context, rawToken string) (services.AuthResult, error)
	SignOut(ctx context.Context, userID, rawToken string, all bool) error
	Me(ctx context.Context, userID string) (repositories.User, error)
	ForgotPassword(ctx context.Context, email string) error
	ResetPassword(ctx context.Context, rawToken, newPassword string) error
	ChangePassword(ctx context.Context, userID, currentPassword, newPassword string) (services.AuthResult, error)
}

var _ AuthServicer = (*services.AuthService)(nil)

// AuthController handles HTTP requests for the auth feature.
type AuthController struct {
	service        AuthServicer
	cookieSecure   bool
	accessTokenTTL time.Duration
}

// NewAuthController receives the service and the access cookie settings
// through its constructor.
func NewAuthController(service AuthServicer, cookieSecure bool, accessTokenTTL time.Duration) *AuthController {
	return &AuthController{service: service, cookieSecure: cookieSecure, accessTokenTTL: accessTokenTTL}
}

// SignUp handles POST /auth/signup.
func (c *AuthController) SignUp(w http.ResponseWriter, r *http.Request) {
	var req signUpRequest
	if err := decodeBody(w, r, &req); err != nil {
		apperrors.WriteError(w, err)
		return
	}
	in := services.SignUpInput{
		FirstName: req.FirstName,
		LastName:  req.LastName,
		Email:     req.Email,
		Password:  req.Password,
	}
	if req.Username != nil {
		in.Username = *req.Username
	}
	res, err := c.service.SignUp(r.Context(), in)
	if err != nil {
		apperrors.WriteError(w, mapError(err))
		return
	}
	setAccessCookie(w, res.AccessToken, c.accessTokenTTL, c.cookieSecure)
	response.Write(w, http.StatusCreated, true, "Account created", toAuthResource(res))
}

// SignIn handles POST /auth/signin.
func (c *AuthController) SignIn(w http.ResponseWriter, r *http.Request) {
	var req signInRequest
	if err := decodeBody(w, r, &req); err != nil {
		apperrors.WriteError(w, err)
		return
	}
	res, err := c.service.SignIn(r.Context(), services.SignInInput{Email: req.Email, Password: req.Password})
	if err != nil {
		apperrors.WriteError(w, mapError(err))
		return
	}
	setAccessCookie(w, res.AccessToken, c.accessTokenTTL, c.cookieSecure)
	response.Write(w, http.StatusOK, true, "Signed in", toAuthResource(res))
}

// Refresh handles POST /auth/refresh.
func (c *AuthController) Refresh(w http.ResponseWriter, r *http.Request) {
	var req refreshRequest
	if err := decodeBody(w, r, &req); err != nil {
		apperrors.WriteError(w, err)
		return
	}
	res, err := c.service.Refresh(r.Context(), req.RefreshToken)
	if err != nil {
		apperrors.WriteError(w, mapError(err))
		return
	}
	setAccessCookie(w, res.AccessToken, c.accessTokenTTL, c.cookieSecure)
	response.Write(w, http.StatusOK, true, "Token refreshed", toAuthResource(res))
}

// SignOut handles POST /auth/signout. The user id comes from the
// authenticated request context.
func (c *AuthController) SignOut(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.UserIDFromContext(r.Context())
	if !ok {
		apperrors.WriteError(w, apperrors.New(http.StatusUnauthorized, msgUnauthorized, nil))
		return
	}
	var req signOutRequest
	if err := decodeBody(w, r, &req); err != nil {
		apperrors.WriteError(w, err)
		return
	}
	if err := c.service.SignOut(r.Context(), userID, req.RefreshToken, req.All); err != nil {
		apperrors.WriteError(w, mapError(err))
		return
	}
	clearAccessCookie(w, c.cookieSecure)
	response.Write(w, http.StatusOK, true, "Signed out", nil)
}

// Me handles GET /auth/me.
func (c *AuthController) Me(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.UserIDFromContext(r.Context())
	if !ok {
		apperrors.WriteError(w, apperrors.New(http.StatusUnauthorized, msgUnauthorized, nil))
		return
	}
	user, err := c.service.Me(r.Context(), userID)
	if err != nil {
		apperrors.WriteError(w, mapError(err))
		return
	}
	response.Write(w, http.StatusOK, true, "Profile retrieved", toUserResource(user))
}

// ForgotPassword handles POST /auth/forgot-password. The response is the same
// whether or not the account exists.
func (c *AuthController) ForgotPassword(w http.ResponseWriter, r *http.Request) {
	var req forgotPasswordRequest
	if err := decodeBody(w, r, &req); err != nil {
		apperrors.WriteError(w, err)
		return
	}
	if err := c.service.ForgotPassword(r.Context(), req.Email); err != nil {
		apperrors.WriteError(w, mapError(err))
		return
	}
	response.Write(w, http.StatusAccepted, true, msgForgotPassword, nil)
}

// ResetPassword handles POST /auth/reset-password.
func (c *AuthController) ResetPassword(w http.ResponseWriter, r *http.Request) {
	var req resetPasswordRequest
	if err := decodeBody(w, r, &req); err != nil {
		apperrors.WriteError(w, err)
		return
	}
	if err := c.service.ResetPassword(r.Context(), req.Token, req.NewPassword); err != nil {
		apperrors.WriteError(w, mapError(err))
		return
	}
	response.Write(w, http.StatusOK, true, "Password updated", nil)
}

// ChangePassword handles POST /auth/change-password. The user id comes from the
// authenticated request context, so a caller can only change their own
// password. On success the other sessions are revoked and a new session is
// returned, like signin.
func (c *AuthController) ChangePassword(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.UserIDFromContext(r.Context())
	if !ok {
		apperrors.WriteError(w, apperrors.New(http.StatusUnauthorized, msgUnauthorized, nil))
		return
	}
	var req changePasswordRequest
	if err := decodeBody(w, r, &req); err != nil {
		apperrors.WriteError(w, err)
		return
	}
	res, err := c.service.ChangePassword(r.Context(), userID, req.CurrentPassword, req.NewPassword)
	if err != nil {
		apperrors.WriteError(w, mapError(err))
		return
	}
	setAccessCookie(w, res.AccessToken, c.accessTokenTTL, c.cookieSecure)
	response.Write(w, http.StatusOK, true, "Password updated", toAuthResource(res))
}

// decodeBody reads one JSON object into dst, limited to 1 MiB, rejecting
// unknown fields and trailing data. It returns an *apperrors.AppError.
func decodeBody(w http.ResponseWriter, r *http.Request, dst any) error {
	dec := json.NewDecoder(http.MaxBytesReader(w, r.Body, maxBodyBytes))
	dec.DisallowUnknownFields()
	if err := dec.Decode(dst); err != nil {
		return bodyError(err)
	}
	// Anything after the first value, other than whitespace, is an error.
	if _, err := dec.Token(); !errors.Is(err, io.EOF) {
		if err != nil {
			return bodyError(err)
		}
		return apperrors.New(http.StatusBadRequest, msgInvalidBody, nil)
	}
	return nil
}

func bodyError(err error) error {
	var tooLarge *http.MaxBytesError
	if errors.As(err, &tooLarge) {
		return apperrors.New(http.StatusRequestEntityTooLarge, "Request body too large", nil)
	}
	return apperrors.New(http.StatusBadRequest, msgInvalidBody, nil)
}

// mapError converts service errors to client-safe AppErrors. The cause of an
// unexpected error is kept for logging and never sent.
func mapError(err error) error {
	var ve *services.ValidationError
	switch {
	case errors.As(err, &ve):
		return apperrors.New(http.StatusUnprocessableEntity, validationMessage(ve), nil)
	case errors.Is(err, services.ErrInvalidInput):
		return apperrors.New(http.StatusUnprocessableEntity, "Validation failed", nil)
	case errors.Is(err, services.ErrEmailTaken):
		return apperrors.New(http.StatusConflict, "Email already registered", nil)
	case errors.Is(err, services.ErrUsernameTaken):
		return apperrors.New(http.StatusConflict, "Username already taken", nil)
	case errors.Is(err, services.ErrIncorrectPassword):
		// 422, not 401: the session is valid, and a 401 would make the client refresh and retry.
		return apperrors.New(http.StatusUnprocessableEntity, msgIncorrectPassword, nil)
	case errors.Is(err, services.ErrInvalidCredentials):
		return apperrors.New(http.StatusUnauthorized, msgInvalidCredentials, nil)
	case errors.Is(err, services.ErrInvalidToken), errors.Is(err, services.ErrUnauthorized):
		return apperrors.New(http.StatusUnauthorized, msgUnauthorized, nil)
	case errors.Is(err, services.ErrInvalidResetToken):
		return apperrors.New(http.StatusBadRequest, msgInvalidResetToken, nil)
	default:
		return apperrors.New(http.StatusInternalServerError, "Internal server error", err)
	}
}

// validationMessage lists each invalid field with its rule. Messages never
// contain the submitted values.
func validationMessage(ve *services.ValidationError) string {
	if len(ve.Fields) == 0 {
		return "Validation failed"
	}
	parts := make([]string, 0, len(ve.Fields))
	for _, f := range ve.Fields {
		parts = append(parts, f.Field+": "+f.Message)
	}
	return "Validation failed: " + strings.Join(parts, "; ")
}
