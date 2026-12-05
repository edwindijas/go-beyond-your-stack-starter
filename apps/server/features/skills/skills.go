// Package skills is the root of the skills feature. It exposes the feature's
// repository and its HTTP route registration.
package skills

import (
	"net/http"

	"github.com/edwindijas/go-beyond-your-stack/apps/server/features/skills/controllers"
	"github.com/edwindijas/go-beyond-your-stack/apps/server/features/skills/db"
	"github.com/edwindijas/go-beyond-your-stack/apps/server/features/skills/repositories"
	skillsroutes "github.com/edwindijas/go-beyond-your-stack/apps/server/features/skills/routes"
	"github.com/edwindijas/go-beyond-your-stack/apps/server/features/skills/services"
)

// NewRepository returns a SkillsRepository backed by the given database handle.
func NewRepository(db db.DBTX) repositories.SkillsRepository {
	return repositories.NewSkillsRepository(db)
}

// RegisterRoutes builds the skills service and controller from repo and returns
// a registrar that attaches the skills routes to a mux. The return type is
// identical in shape to app/routes.RouteRegistrar, so it can be passed to
// routes.NewRouter without this package importing app/routes.
func RegisterRoutes(repo repositories.SkillsRepository) func(mux *http.ServeMux) {
	service := services.NewSkillsService(repo)
	controller := controllers.NewSkillsController(service)
	return func(mux *http.ServeMux) {
		skillsroutes.Register(mux, controller)
	}
}
