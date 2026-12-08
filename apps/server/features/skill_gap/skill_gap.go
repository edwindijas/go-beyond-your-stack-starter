// Package skillgap is the root of the skill_gap feature: a read-only analysis
// of which programming concepts a user already knows for a target language.
package skillgap

import (
	"net/http"

	"github.com/edwindijas/go-beyond-your-stack/apps/server/app/middleware"
	"github.com/edwindijas/go-beyond-your-stack/apps/server/features/skill_gap/controllers"
	"github.com/edwindijas/go-beyond-your-stack/apps/server/features/skill_gap/db"
	"github.com/edwindijas/go-beyond-your-stack/apps/server/features/skill_gap/repositories"
	skillgaproutes "github.com/edwindijas/go-beyond-your-stack/apps/server/features/skill_gap/routes"
	"github.com/edwindijas/go-beyond-your-stack/apps/server/features/skill_gap/services"
)

// RegisterRoutes builds the service and controller on top of the database
// handle and returns a registrar for the routes, all guarded by
// middleware.Authenticate(verifier).
func RegisterRoutes(conn db.DBTX, verifier middleware.TokenVerifier) func(mux *http.ServeMux) {
	return RegisterRepository(repositories.New(conn), verifier)
}

// RegisterRepository is like RegisterRoutes but takes a Repository, which
// lets tests use an in-memory one.
func RegisterRepository(repo repositories.Repository, verifier middleware.TokenVerifier) func(mux *http.ServeMux) {
	controller := controllers.New(services.New(repo))
	return func(mux *http.ServeMux) {
		skillgaproutes.Register(mux, controller, middleware.Authenticate(verifier))
	}
}
