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

// Register maps GET /api/v1/learning-paths/skills, GET /api/v1/users/me/dashboard, and GET and POST /api/v1/users/me/paths.
// Any other method gets a 405 envelope with an Allow header. The first
// middleware is outermost, so Authenticate also guards the 405 answers.
func Register(mux *http.ServeMux, controller *controllers.Controller, mws ...middleware.Middleware) {
	mux.Handle(skillsPattern, middleware.Chain(getOnly(controller.ListSkills), mws...))
	mux.Handle(pathsPattern, middleware.Chain(methods(map[string]http.HandlerFunc{
		http.MethodGet:  controller.ListUserPaths,
		http.MethodPost: controller.GeneratePath,
	}), mws...))
	mux.Handle("/api/v1/users/me/dashboard", middleware.Chain(getOnly(controller.GetDashboard), mws...))
	// The literal "preview" is more specific than {pathId} and wins in ServeMux.
	mux.Handle(pathsPattern+"/preview", middleware.Chain(getOnly(controller.PreviewPath), mws...))
	mux.Handle(pathsPattern+"/{pathId}/overview", middleware.Chain(getOnly(controller.GetOverview), mws...))
	mux.Handle(pathsPattern+"/{pathId}/tasks", middleware.Chain(getOnly(controller.ListTasks), mws...))
	mux.Handle(pathsPattern+"/{pathId}/progress", middleware.Chain(getOnly(controller.GetProgress), mws...))
	mux.Handle(pathsPattern+"/{pathId}/tasks/{taskId}/overview", middleware.Chain(getOnly(controller.GetTaskOverview), mws...))
	mux.Handle(pathsPattern+"/{pathId}/tasks/{taskId}/question", middleware.Chain(getOnly(controller.GetQuestion), mws...))
	mux.Handle(pathsPattern+"/{pathId}/tasks/{taskId}/answer", middleware.Chain(methods(map[string]http.HandlerFunc{
		http.MethodPost: controller.SubmitAnswer,
	}), mws...))
	mux.Handle(pathsPattern+"/{pathId}/tasks/{taskId}/submissions", middleware.Chain(methods(map[string]http.HandlerFunc{
		http.MethodPost: controller.CreateSubmission,
	}), mws...))
	mux.Handle(pathsPattern+"/{pathId}/tasks/{taskId}/submissions/latest", middleware.Chain(getOnly(controller.LatestSubmission), mws...))
	// No method is allowed here since PUT was retired.
	mux.Handle(pathsPattern+"/{pathId}/tasks/{taskId}", middleware.Chain(methods(map[string]http.HandlerFunc{}), mws...))
}

// methods dispatches by HTTP method and answers 405 with an Allow header for
// any other.
func methods(handlers map[string]http.HandlerFunc) http.Handler {
	allow := make([]string, 0, len(handlers))
	for _, m := range []string{http.MethodGet, http.MethodPost, http.MethodPut} {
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
