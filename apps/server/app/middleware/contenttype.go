package middleware

import (
	"errors"
	"mime"
	"net/http"

	apperrors "github.com/edwindijas/go-beyond-your-stack/apps/server/app/errors"
)

var errUnsupportedContentType = errors.New("unsupported content type")

// RequireJSONContentType rejects POST, PUT and DELETE requests that were
// authenticated via the access_token cookie unless their Content-Type media
// type is application/json (parameters such as charset are ignored, matching
// is case-insensitive). Rejected requests get 415 "Unsupported content type".
// Bearer-authenticated and unauthenticated requests pass through unchanged, so
// it must run after Authenticate.
func RequireJSONContentType() Middleware {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			switch r.Method {
			case http.MethodPost, http.MethodPut, http.MethodDelete:
				if AuthenticatedViaCookie(r.Context()) && !isJSONContentType(r.Header.Get("Content-Type")) {
					apperrors.WriteError(w, apperrors.New(http.StatusUnsupportedMediaType, "Unsupported content type", errUnsupportedContentType))
					return
				}
			}
			next.ServeHTTP(w, r)
		})
	}
}

func isJSONContentType(v string) bool {
	mt, _, err := mime.ParseMediaType(v)
	return err == nil && mt == "application/json"
}
