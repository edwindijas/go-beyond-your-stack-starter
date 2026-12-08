// Package learningassistant is the root of the learning_assistant feature: an
// AI tutor that answers questions about the task a learner has open. It stores
// nothing. The browser holds the conversation and sends it with each request.
package learningassistant

import (
	"net/http"

	"github.com/edwindijas/go-beyond-your-stack/apps/server/app/middleware"
	"github.com/edwindijas/go-beyond-your-stack/apps/server/features/learning_assistant/controllers"
	"github.com/edwindijas/go-beyond-your-stack/apps/server/features/learning_assistant/routes"
	"github.com/edwindijas/go-beyond-your-stack/apps/server/features/learning_assistant/services"
)

// Deps are the collaborators of the feature.
type Deps struct {
	Verifier middleware.TokenVerifier
	Tasks    services.TaskSource
	// Paths feeds the learning path chat. Without it that endpoint answers 404.
	Paths   services.PathSource
	LLM     services.Generator
	Prompts services.PromptRenderer
}

// RegisterRoutes returns a registrar for the assistant routes, guarded by
// Authenticate and, for cookie sessions, RequireJSONContentType.
func RegisterRoutes(d Deps) func(mux *http.ServeMux) {
	svc := services.New(d.Tasks, d.LLM, d.Prompts).WithPathSource(d.Paths)
	controller := controllers.New(svc).WithPaths(svc)
	return func(mux *http.ServeMux) {
		routes.Register(mux, controller, middleware.Authenticate(d.Verifier), middleware.RequireJSONContentType())
	}
}
