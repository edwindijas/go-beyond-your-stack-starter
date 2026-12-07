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

// AccessCookieName is the name of the HttpOnly cookie that carries the access
// token. Handlers set and clear it, and Authenticate reads it as a fallback
// when no valid Authorization header is present.
const AccessCookieName = "access_token"

type (
	userIDKey    struct{}
	viaCookieKey struct{}
)

var errUnauthorized = errors.New("unauthorized")

// Authenticate requires a token accepted by v, taken from an
// "Authorization: Bearer <token>" header or, when that header is missing or
// malformed, from the access_token cookie. A well-formed Bearer header always
// wins over the cookie. On success the user id is stored in the request
// context (see UserIDFromContext). On any failure it answers 401 with the
// message "Unauthorized" and does not call the next handler.
func Authenticate(v TokenVerifier) Middleware {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			token, ok := bearerToken(r.Header.Get("Authorization"))
			viaCookie := false
			if !ok {
				if c, err := r.Cookie(AccessCookieName); err == nil && c.Value != "" {
					token, ok, viaCookie = c.Value, true, true
				}
			}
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
			ctx = context.WithValue(ctx, viaCookieKey{}, viaCookie)
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

// AuthenticatedViaCookie reports whether Authenticate accepted the request
// using the access_token cookie rather than a Bearer header.
func AuthenticatedViaCookie(ctx context.Context) bool {
	v, _ := ctx.Value(viaCookieKey{}).(bool)
	return v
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
