// Package routes maps the learning_paths feature's endpoints to its controller.
package routes

import (
	"net/http"
	"strings"

	apperrors "github.com/edwindijas/go-beyond-your-stack/apps/server/app/errors"
	"github.com/edwindijas/go-beyond-your-stack/apps/server/app/middleware"
	"github.com/edwindijas/go-beyond-your-stack/apps/server/features/learning_paths/controllers"
)

const (
	skillsPattern = "/api/v1/learning-paths/skills"
	pathsPattern  = "/api/v1/users/me/paths"
)

// Register maps GET /api/v1/learning-paths/skills, and GET and POST /api/v1/users/me/paths.
// Any other method gets a 405 envelope with an Allow header. The first
// middleware is outermost, so Authenticate also guards the 405 answers.
func Register(mux *http.ServeMux, controller *controllers.Controller, mws ...middleware.Middleware) {
	mux.Handle(skillsPattern, middleware.Chain(getOnly(controller.ListSkills), mws...))
	mux.Handle(pathsPattern, middleware.Chain(methods(map[string]http.HandlerFunc{
		http.MethodGet:  controller.ListUserPaths,
		http.MethodPost: controller.GeneratePath,
	}), mws...))
}

// methods dispatches by HTTP method and answers 405 with an Allow header for
// any other.
func methods(handlers map[string]http.HandlerFunc) http.Handler {
	allow := make([]string, 0, len(handlers))
	for _, m := range []string{http.MethodGet, http.MethodPost} {
		if _, ok := handlers[m]; ok {
			allow = append(allow, m)
		}
	}
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		h, ok := handlers[r.Method]
		if !ok {
			w.Header().Set("Allow", strings.Join(allow, ", "))
			apperrors.WriteError(w, apperrors.New(http.StatusMethodNotAllowed, "Method not allowed", nil))
			return
		}
		h(w, r)
	})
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
