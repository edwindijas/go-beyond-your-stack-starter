package middleware

import (
	"context"
	"errors"
	"net/http"
	"strings"

	apperrors "github.com/edwindijas/go-beyond-your-stack/apps/server/app/errors"
)

// TokenVerifier validates an access token and returns the user id it carries.
type TokenVerifier interface {
	VerifyAccessToken(token string) (userID string, err error)
}

type userIDKey struct{}

var errUnauthorized = errors.New("unauthorized")

// Authenticate requires an "Authorization: Bearer <token>" header holding a
// token accepted by v. On success the user id is stored in the request
// context (see UserIDFromContext). On any failure it answers 401 with the
// message "Unauthorized" and does not call the next handler.
func Authenticate(v TokenVerifier) Middleware {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			token, ok := bearerToken(r.Header.Get("Authorization"))
			if !ok {
				apperrors.WriteError(w, apperrors.New(http.StatusUnauthorized, "Unauthorized", errUnauthorized))
				return
			}
			userID, err := v.VerifyAccessToken(token)
			if err != nil || userID == "" {
				apperrors.WriteError(w, apperrors.New(http.StatusUnauthorized, "Unauthorized", errUnauthorized))
				return
			}
			ctx := context.WithValue(r.Context(), userIDKey{}, userID)
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

// UserIDFromContext returns the user id stored by Authenticate.
func UserIDFromContext(ctx context.Context) (string, bool) {
	id, ok := ctx.Value(userIDKey{}).(string)
	return id, ok && id != ""
}

// bearerToken extracts the token from a "Bearer <token>" header value. The
// scheme is matched case-insensitively.
func bearerToken(header string) (string, bool) {
	const prefix = "bearer "
	if len(header) <= len(prefix) || !strings.EqualFold(header[:len(prefix)], prefix) {
		return "", false
	}
	token := strings.TrimSpace(header[len(prefix):])
	if token == "" {
		return "", false
	}
	return token, true
}
