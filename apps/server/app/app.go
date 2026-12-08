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
	"github.com/edwindijas/go-beyond-your-stack/apps/server/features/auth"
	learningpaths "github.com/edwindijas/go-beyond-your-stack/apps/server/features/learning_paths"
	"github.com/edwindijas/go-beyond-your-stack/apps/server/features/profile"
	skillgap "github.com/edwindijas/go-beyond-your-stack/apps/server/features/skill_gap"
	sgrepositories "github.com/edwindijas/go-beyond-your-stack/apps/server/features/skill_gap/repositories"
	sgservices "github.com/edwindijas/go-beyond-your-stack/apps/server/features/skill_gap/services"
	"github.com/edwindijas/go-beyond-your-stack/apps/server/features/skills"
	skillsrepo "github.com/edwindijas/go-beyond-your-stack/apps/server/features/skills/repositories"
	"github.com/edwindijas/go-beyond-your-stack/apps/server/features/status"
	userskills "github.com/edwindijas/go-beyond-your-stack/apps/server/features/user_skills"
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

	return &App{cfg: cfg, pool: pool, handler: buildHandler(skills.NewRepository(pool), pool, authConfig(cfg.Auth))}, nil
}

// authConfig converts the application's auth settings into the auth
// feature's own config type.
func authConfig(a config.Auth) auth.Config {
	return auth.Config{
		JWTSecret:       string(a.JWTSecret),
		AccessTokenTTL:  a.AccessTokenTTL,
		RefreshTokenTTL: a.RefreshTokenTTL,
		ResetTokenTTL:   a.ResetTokenTTL,
		BcryptCost:      a.BcryptCost,
		TrustProxy:      a.TrustProxy,
		CookieSecure:    a.CookieSecure,
	}
}

// buildHandler assembles the router and global middleware. The auth,
// user_skills and profile features use pool; the skills feature uses repo.
func buildHandler(repo skillsrepo.SkillsRepository, pool *pgxpool.Pool, authCfg auth.Config) http.Handler {
	authFeature := auth.RegisterRoutes(auth.Deps{Pool: pool, Config: authCfg})
	router := routes.NewRouter(
		status.RegisterRoutes,
		skills.RegisterRoutes(repo),
		authFeature.Register,
		userskills.RegisterRoutes(pool, authFeature.Verifier),
		profile.RegisterRoutes(pool, authFeature.Verifier),
		learningpaths.RegisterRoutes(pool, authFeature.Verifier, gapSource{analyzer: sgservices.New(sgrepositories.New(pool))}),
		skillgap.RegisterRoutes(pool, authFeature.Verifier),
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
