// Package routes maps the learning_assistant feature's endpoints to its controller.
package routes

import (
	"net/http"

	apperrors "github.com/edwindijas/go-beyond-your-stack/apps/server/app/errors"
	"github.com/edwindijas/go-beyond-your-stack/apps/server/app/middleware"
	"github.com/edwindijas/go-beyond-your-stack/apps/server/features/learning_assistant/controllers"
)

const (
	chatPattern     = "/api/v1/users/me/paths/{pathId}/tasks/{taskId}/assistant/chat"
	pathChatPattern = "/api/v1/learning-paths/{skillId}/assistant/chat"
)

// Register maps POST /api/v1/learning-paths/{skillId}/assistant/chat and POST /api/v1/users/me/paths/{pathId}/tasks/{taskId}/assistant/chat.
// Any other method gets a 405 envelope with an Allow header. The first
// middleware is outermost, so Authenticate also guards the 405 answers.
func Register(mux *http.ServeMux, controller *controllers.Controller, mws ...middleware.Middleware) {
	mux.Handle(chatPattern, middleware.Chain(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			w.Header().Set("Allow", http.MethodPost)
			apperrors.WriteError(w, apperrors.New(http.StatusMethodNotAllowed, "Method not allowed", nil))
			return
		}
		controller.Chat(w, r)
	}), mws...))
	mux.Handle(pathChatPattern, middleware.Chain(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			w.Header().Set("Allow", http.MethodPost)
			apperrors.WriteError(w, apperrors.New(http.StatusMethodNotAllowed, "Method not allowed", nil))
			return
		}
		controller.ChatPath(w, r)
	}), mws...))
}
