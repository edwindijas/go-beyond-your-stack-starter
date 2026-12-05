// Package routes maps the skills feature's endpoints to its controller.
package routes

import (
	"net/http"

	apperrors "github.com/edwindijas/go-beyond-your-stack/apps/server/app/errors"
	"github.com/edwindijas/go-beyond-your-stack/apps/server/app/middleware"
	"github.com/edwindijas/go-beyond-your-stack/apps/server/features/skills/controllers"
)

const (
	collectionPattern = "/api/skills"
	itemPattern       = "/api/skills/{id}"
	childrenPattern   = "/api/skills/{id}/children"
)

// Allow header values for each route pattern.
const (
	collectionAllow = http.MethodGet + ", " + http.MethodPost
	itemAllow       = http.MethodGet + ", " + http.MethodPut + ", " + http.MethodDelete
	childrenAllow   = http.MethodGet
)

// Register maps GET/POST /api/skills, GET/PUT/DELETE /api/skills/{id} and
// GET /api/skills/{id}/children to controller methods. Any other method on
// those paths gets a 405 Response_Envelope with an Allow header. Route-specific
// middleware is applied to each route before it is attached to mux; the first
// middleware is outermost.
func Register(mux *http.ServeMux, controller *controllers.SkillsController, mws ...middleware.Middleware) {
	collection := dispatch(collectionAllow, map[string]http.HandlerFunc{
		http.MethodGet:  controller.List,
		http.MethodPost: controller.Create,
	})
	item := dispatch(itemAllow, map[string]http.HandlerFunc{
		http.MethodGet:    controller.Get,
		http.MethodPut:    controller.Update,
		http.MethodDelete: controller.Delete,
	})
	children := dispatch(childrenAllow, map[string]http.HandlerFunc{
		http.MethodGet: controller.ListChildren,
	})

	mux.Handle(collectionPattern, middleware.Chain(collection, mws...))
	mux.Handle(itemPattern, middleware.Chain(item, mws...))
	mux.Handle(childrenPattern, middleware.Chain(children, mws...))
}

// dispatch selects a handler by HTTP method and answers unsupported methods
// with 405 and the given Allow header value.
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
