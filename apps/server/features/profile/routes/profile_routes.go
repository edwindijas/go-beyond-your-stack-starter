// Package routes maps the profile feature's endpoints to its controller.
package routes

import (
	"net/http"

	apperrors "github.com/edwindijas/go-beyond-your-stack/apps/server/app/errors"
	"github.com/edwindijas/go-beyond-your-stack/apps/server/app/middleware"
	"github.com/edwindijas/go-beyond-your-stack/apps/server/features/profile/controllers"
)

const (
	profilePattern = "/api/v1/users/me/profile"
	profileAllow   = http.MethodGet + ", " + http.MethodPut
)

// Register maps GET and PUT /api/v1/users/me/profile to controller methods.
// Any other method gets a 405 envelope with an Allow header. Middleware is
// applied to the route; the first one is outermost, so Authenticate also
// guards the 405 answers.
func Register(mux *http.ServeMux, controller *controllers.ProfileController, mws ...middleware.Middleware) {
	h := dispatch(profileAllow, map[string]http.HandlerFunc{
		http.MethodGet: controller.Get,
		http.MethodPut: controller.Update,
	})
	mux.Handle(profilePattern, middleware.Chain(h, mws...))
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
