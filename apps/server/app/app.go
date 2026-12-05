// Package app wires configuration, routing, middleware and the HTTP server.
package app

import (
	"context"
	"net"

	"net/http"

	"github.com/edwindijas/go-beyond-your-stack/apps/server/app/config"
	"github.com/edwindijas/go-beyond-your-stack/apps/server/app/middleware"
	"github.com/edwindijas/go-beyond-your-stack/apps/server/app/routes"
	"github.com/edwindijas/go-beyond-your-stack/apps/server/features/status"
)

// App holds the loaded configuration and the fully built request handler.
type App struct {
	cfg     config.Config
	handler http.Handler
}

// New loads the configuration, builds the router from all feature
// registrars and wraps it with the global middleware. Recovery is outermost
// so recovered panics are still logged with a status code by Logging.
// Adding a feature means adding one registrar to the list below.
func New() (*App, error) {
	cfg, err := config.New()
	if err != nil {
		return nil, err
	}

	router := routes.NewRouter(
		status.RegisterRoutes,
	)
	handler := middleware.Chain(router, middleware.Recovery, middleware.Logging)

	return &App{cfg: cfg, handler: handler}, nil
}

// Run starts the HTTP server on the configured port and blocks until ctx is
// cancelled or the server fails.
func (a *App) Run(ctx context.Context) error {
	return NewServer(net.JoinHostPort("", a.cfg.Port), a.handler).Run(ctx)
}
