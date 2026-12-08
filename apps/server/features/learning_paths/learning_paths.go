// Package learningpaths is the root of the learning_paths feature: the skills
// a user can learn and the learning paths the user has started.
package learningpaths

import (
	"net/http"

	"github.com/edwindijas/go-beyond-your-stack/apps/server/app/middleware"
	"github.com/edwindijas/go-beyond-your-stack/apps/server/features/learning_paths/controllers"
	"github.com/edwindijas/go-beyond-your-stack/apps/server/features/learning_paths/db"
	"github.com/edwindijas/go-beyond-your-stack/apps/server/features/learning_paths/repositories"
	learningpathsroutes "github.com/edwindijas/go-beyond-your-stack/apps/server/features/learning_paths/routes"
	"github.com/edwindijas/go-beyond-your-stack/apps/server/features/learning_paths/services"
)

// RegisterRoutes builds the service and controller on top of the database
// handle and returns a registrar for the routes, all guarded by
// middleware.Authenticate(verifier).
func RegisterRoutes(conn db.DBTX, verifier middleware.TokenVerifier, gap services.GapSource) func(mux *http.ServeMux) {
	return RegisterRepository(repositories.New(conn), verifier, gap)
}

// RegisterRepository is like RegisterRoutes but takes a Repository, which
// lets tests use an in-memory one.
func RegisterRepository(repo repositories.Repository, verifier middleware.TokenVerifier, gap services.GapSource) func(mux *http.ServeMux) {
	controller := controllers.New(services.New(repo, gap))
	return func(mux *http.ServeMux) {
		learningpathsroutes.Register(mux, controller, middleware.Authenticate(verifier))
	}
}
