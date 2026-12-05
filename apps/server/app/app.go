// Package app wires configuration, routing, middleware and the HTTP server.
package app

import (
	"context"
	"net"

	"net/http"

	"github.com/edwindijas/go-beyond-your-stack/apps/server/app/config"
	"github.com/edwindijas/go-beyond-your-stack/apps/server/app/database"
	"github.com/edwindijas/go-beyond-your-stack/apps/server/app/middleware"
	"github.com/edwindijas/go-beyond-your-stack/apps/server/app/routes"
	"github.com/edwindijas/go-beyond-your-stack/apps/server/features/skills"
	skillsrepo "github.com/edwindijas/go-beyond-your-stack/apps/server/features/skills/repositories"
	"github.com/edwindijas/go-beyond-your-stack/apps/server/features/status"
	"github.com/jackc/pgx/v5/pgxpool"
)

// App holds the loaded configuration, the database pool and the fully built
// request handler.
type App struct {
	cfg     config.Config
	pool    *pgxpool.Pool
	handler http.Handler
}

// New loads the configuration, opens the database pool (failing if Postgres
// is unreachable), builds the router from all feature registrars and wraps
// it with the global middleware. Recovery is outermost so recovered panics
// are still logged with a status code by Logging.
// Adding a feature means adding one registrar to buildHandler.
func New(ctx context.Context) (*App, error) {
	cfg, err := config.New()
	if err != nil {
		return nil, err
	}

	pool, err := database.NewPool(ctx, cfg.DatabaseURL)
	if err != nil {
		return nil, err
	}

	return &App{cfg: cfg, pool: pool, handler: buildHandler(skills.NewRepository(pool))}, nil
}

// buildHandler assembles the router and global middleware.
func buildHandler(repo skillsrepo.SkillsRepository) http.Handler {
	router := routes.NewRouter(
		status.RegisterRoutes,
		skills.RegisterRoutes(repo),
	)
	return middleware.Chain(router, middleware.Recovery, middleware.Logging)
}

// Run starts the HTTP server on the configured port and blocks until ctx is
// cancelled or the server fails. The database pool is closed after the
// server has stopped.
func (a *App) Run(ctx context.Context) error {
	defer a.pool.Close()
	return NewServer(net.JoinHostPort("", a.cfg.Port), a.handler).Run(ctx)
}
