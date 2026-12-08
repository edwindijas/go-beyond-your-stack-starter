// Package routes maps the skill_gap feature's endpoint to its controller.
package routes

import (
	"net/http"

	apperrors "github.com/edwindijas/go-beyond-your-stack/apps/server/app/errors"
	"github.com/edwindijas/go-beyond-your-stack/apps/server/app/middleware"
	"github.com/edwindijas/go-beyond-your-stack/apps/server/features/skill_gap/controllers"
)

const gapAnalysisPattern = "/api/v1/learning-paths/gap-analysis"

// Register maps GET /api/v1/learning-paths/gap-analysis. Any other method gets
// a 405 envelope with an Allow header. The first middleware is outermost, so
// Authenticate also guards the 405 answers.
func Register(mux *http.ServeMux, controller *controllers.Controller, mws ...middleware.Middleware) {
	mux.Handle(gapAnalysisPattern, middleware.Chain(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			w.Header().Set("Allow", http.MethodGet)
			apperrors.WriteError(w, apperrors.New(http.StatusMethodNotAllowed, "Method not allowed", nil))
			return
		}
		controller.GapAnalysis(w, r)
	}), mws...))
}
