// Package routes maps the user_skills feature's endpoints to its controller.
package routes

import (
	"net/http"

	apperrors "github.com/edwindijas/go-beyond-your-stack/apps/server/app/errors"
	"github.com/edwindijas/go-beyond-your-stack/apps/server/app/middleware"
	"github.com/edwindijas/go-beyond-your-stack/apps/server/features/user_skills/controllers"
)

const (
	collectionPattern = "/api/v1/users/me/skills"
	availablePattern  = "/api/v1/users/me/skills/available"
	itemPattern       = "/api/v1/users/me/skills/{id}"
)

const (
	collectionAllow = http.MethodGet + ", " + http.MethodPost
	availableAllow  = http.MethodGet
	itemAllow       = http.MethodGet + ", " + http.MethodPut + ", " + http.MethodDelete
)

// Register maps GET/POST /api/v1/users/me/skills, GET /api/v1/users/me/skills/available and
// GET/PUT/DELETE /api/v1/users/me/skills/{id} to controller methods. Any other
// method gets a 405 envelope with an Allow header. Middleware is applied to
// each route; the first one is outermost, so Authenticate also guards the 405
// answers.
func Register(mux *http.ServeMux, controller *controllers.UserSkillsController, mws ...middleware.Middleware) {
	collection := dispatch(collectionAllow, map[string]http.HandlerFunc{
		http.MethodGet:  controller.List,
		http.MethodPost: controller.Create,
	})
	item := dispatch(itemAllow, map[string]http.HandlerFunc{
		http.MethodGet:    controller.Get,
		http.MethodPut:    controller.Update,
		http.MethodDelete: controller.Delete,
	})
	available := dispatch(availableAllow, map[string]http.HandlerFunc{
		http.MethodGet: controller.ListAvailable,
	})
	mux.Handle(availablePattern, middleware.Chain(available, mws...))
	mux.Handle(collectionPattern, middleware.Chain(collection, mws...))
	mux.Handle(itemPattern, middleware.Chain(item, mws...))
}

func dispatch(allow string, handlers map[string]http.HandlerFunc) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		h, ok := handlers[r.Method]
		if !ok {
			w.Header().Set("Allow", allow)
			apperrors.WriteError(w, apperrors.New(http.StatusMethodNotAllowed, "Method not allowed", nil))
			return
		}
		h(w, r)
	})
}
