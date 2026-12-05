// Package routes composes feature route registrations into one http.Handler.
package routes

import (
	"net/http"

	"github.com/edwindijas/go-beyond-your-stack/apps/server/shared/response"
)

// RouteRegistrar registers a feature's endpoints on mux. Implementations may
// wrap their handlers with route-specific middleware before attaching them.
type RouteRegistrar func(mux *http.ServeMux)

// NewRouter builds the top-level handler on a standard library ServeMux. It
// registers a "/" fallback that answers 404 with a Response_Envelope, then
// invokes each registrar in order. More specific patterns registered by
// features take precedence over the fallback.
func NewRouter(registrars ...RouteRegistrar) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/", notFound)
	for _, register := range registrars {
		if register != nil {
			register(mux)
		}
	}
	return mux
}

func notFound(w http.ResponseWriter, _ *http.Request) {
	response.Write(w, http.StatusNotFound, false, "Route not found", nil)
}
