// Package routes maps the status feature's endpoints to its controller.
package routes

import (
	"net/http"

	apperrors "github.com/edwindijas/go-beyond-your-stack/apps/server/app/errors"
	"github.com/edwindijas/go-beyond-your-stack/apps/server/app/middleware"
	"github.com/edwindijas/go-beyond-your-stack/apps/server/features/status/controllers"
)

// statusPath is the path served by the status feature.
const statusPath = "/api/status"

// Register maps GET /api/status to controller.GetStatus and answers any other
// method on the same path with a 405 Response_Envelope. Route-specific
// middleware is applied to the route before it is attached to mux; the first
// middleware is outermost.
func Register(mux *http.ServeMux, controller *controllers.StatusController, mws ...middleware.Middleware) {
	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			w.Header().Set("Allow", http.MethodGet)
			apperrors.WriteError(w, apperrors.New(http.StatusMethodNotAllowed, "Method not allowed", nil))
			return
		}
		controller.GetStatus(w, r)
	})
	mux.Handle(statusPath, middleware.Chain(handler, mws...))
}
