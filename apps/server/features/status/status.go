// Package status is the root of the status feature. It wires the feature's
// repository, service and controller and exposes its route registration.
package status

import (
	"net/http"

	"github.com/edwindijas/go-beyond-your-stack/apps/server/features/status/controllers"
	"github.com/edwindijas/go-beyond-your-stack/apps/server/features/status/repositories"
	"github.com/edwindijas/go-beyond-your-stack/apps/server/features/status/routes"
	"github.com/edwindijas/go-beyond-your-stack/apps/server/features/status/services"
)

// RegisterRoutes builds the status repository, service and controller, then
// registers the feature's routes on mux.
func RegisterRoutes(mux *http.ServeMux) {
	repo := repositories.NewInMemoryStatusRepository()
	service := services.NewStatusService(repo)
	controller := controllers.NewStatusController(service)
	routes.Register(mux, controller)
}
