// Package routes maps the learning_paths feature's endpoints to its controller.
package routes

import (
	"net/http"

	apperrors "github.com/edwindijas/go-beyond-your-stack/apps/server/app/errors"
	"github.com/edwindijas/go-beyond-your-stack/apps/server/app/middleware"
	"github.com/edwindijas/go-beyond-your-stack/apps/server/features/learning_paths/controllers"
)

const (
	skillsPattern = "/api/v1/learning-paths/skills"
	pathsPattern  = "/api/v1/users/me/paths"
)

// Register maps GET /api/v1/learning-paths/skills and GET /api/v1/users/me/paths.
// Any other method gets a 405 envelope with an Allow header. The first
// middleware is outermost, so Authenticate also guards the 405 answers.
func Register(mux *http.ServeMux, controller *controllers.Controller, mws ...middleware.Middleware) {
	mux.Handle(skillsPattern, middleware.Chain(getOnly(controller.ListSkills), mws...))
	mux.Handle(pathsPattern, middleware.Chain(getOnly(controller.ListUserPaths), mws...))
}

func getOnly(h http.HandlerFunc) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			w.Header().Set("Allow", http.MethodGet)
			apperrors.WriteError(w, apperrors.New(http.StatusMethodNotAllowed, "Method not allowed", nil))
			return
		}
		h(w, r)
	})
}
