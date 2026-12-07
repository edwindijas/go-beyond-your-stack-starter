// Package userskills is the root of the user_skills feature: the signed-in
// user's skills, with proficiency and experience.
package userskills

import (
	"net/http"

	"github.com/edwindijas/go-beyond-your-stack/apps/server/app/middleware"
	"github.com/edwindijas/go-beyond-your-stack/apps/server/features/user_skills/controllers"
	"github.com/edwindijas/go-beyond-your-stack/apps/server/features/user_skills/db"
	"github.com/edwindijas/go-beyond-your-stack/apps/server/features/user_skills/repositories"
	userskillsroutes "github.com/edwindijas/go-beyond-your-stack/apps/server/features/user_skills/routes"
	"github.com/edwindijas/go-beyond-your-stack/apps/server/features/user_skills/services"
)

// NewRepository returns a Repository backed by the given database handle.
func NewRepository(conn db.DBTX) repositories.Repository {
	return repositories.New(conn)
}

// RegisterRoutes builds the service and controller on top of the database
// handle and returns a registrar for the routes, all guarded by
// middleware.Authenticate(verifier). The return type matches
// app/routes.RouteRegistrar without importing it.
func RegisterRoutes(conn db.DBTX, verifier middleware.TokenVerifier) func(mux *http.ServeMux) {
	return RegisterRepository(NewRepository(conn), verifier)
}

// RegisterRepository is like RegisterRoutes but takes a Repository, which
// lets tests use an in-memory one.
func RegisterRepository(repo repositories.Repository, verifier middleware.TokenVerifier) func(mux *http.ServeMux) {
	controller := controllers.NewUserSkillsController(services.New(repo))
	return func(mux *http.ServeMux) {
		userskillsroutes.Register(mux, controller, middleware.Authenticate(verifier), middleware.RequireJSONContentType())
	}
}
