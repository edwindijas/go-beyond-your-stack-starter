// Package app wires configuration, routing, middleware and the HTTP server.
package app

import (
	"context"
	"fmt"
	"log"
	"net"

	"net/http"

	"github.com/edwindijas/go-beyond-your-stack/apps/server/app/config"
	"github.com/edwindijas/go-beyond-your-stack/apps/server/app/database"
	"github.com/edwindijas/go-beyond-your-stack/apps/server/app/middleware"
	"github.com/edwindijas/go-beyond-your-stack/apps/server/app/routes"
	"github.com/edwindijas/go-beyond-your-stack/apps/server/features/auth"
	learningassistant "github.com/edwindijas/go-beyond-your-stack/apps/server/features/learning_assistant"
	learningpaths "github.com/edwindijas/go-beyond-your-stack/apps/server/features/learning_paths"
	lprepositories "github.com/edwindijas/go-beyond-your-stack/apps/server/features/learning_paths/repositories"
	lpservices "github.com/edwindijas/go-beyond-your-stack/apps/server/features/learning_paths/services"
	"github.com/edwindijas/go-beyond-your-stack/apps/server/features/profile"
	skillgap "github.com/edwindijas/go-beyond-your-stack/apps/server/features/skill_gap"
	sgrepositories "github.com/edwindijas/go-beyond-your-stack/apps/server/features/skill_gap/repositories"
	sgservices "github.com/edwindijas/go-beyond-your-stack/apps/server/features/skill_gap/services"
	"github.com/edwindijas/go-beyond-your-stack/apps/server/features/skills"
	skillsrepo "github.com/edwindijas/go-beyond-your-stack/apps/server/features/skills/repositories"
	"github.com/edwindijas/go-beyond-your-stack/apps/server/features/status"
	userskills "github.com/edwindijas/go-beyond-your-stack/apps/server/features/user_skills"
	"github.com/edwindijas/go-beyond-your-stack/apps/server/internal/llm"
	"github.com/edwindijas/go-beyond-your-stack/apps/server/internal/llm/prompts"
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

	assistant, err := newAssistantDeps(cfg.LLM)
	if err != nil {
		pool.Close()
		return nil, err
	}
	return &App{cfg: cfg, pool: pool, handler: buildHandlerWith(skills.NewRepository(pool), pool, authConfig(cfg.Auth), assistant)}, nil
}

// assistantDeps are the LLM service and prompts the learning assistant uses.
type assistantDeps struct {
	llm     *llm.Service
	prompts *prompts.Library
}

// newAssistantDeps initialises the configured model once. Without LLM_MODEL
// the assistant is switched off and its endpoint answers 503. A model that is
// set but invalid stops the start, since that is a configuration mistake. The
// log line carries no key or URL.
func newAssistantDeps(cfg llm.LLMConfig) (assistantDeps, error) {
	lib, err := prompts.Default()
	if err != nil {
		return assistantDeps{}, fmt.Errorf("load prompts: %w", err)
	}
	if !cfg.Configured() {
		log.Printf("llm: LLM_MODEL is not set, the learning assistant is disabled")
		return assistantDeps{llm: llm.NewService(nil), prompts: lib}, nil
	}
	model, err := llm.NewModel(cfg)
	if err != nil {
		return assistantDeps{}, fmt.Errorf("init llm: %w", err)
	}
	log.Printf("llm: ready (%s)", cfg)
	return assistantDeps{llm: llm.NewService(model), prompts: lib}, nil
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
	lib, err := prompts.Default()
	if err != nil {
		panic(err) // the prompts are compiled in, so this is a build defect
	}
	return buildHandlerWith(repo, pool, authCfg, assistantDeps{llm: llm.NewService(nil), prompts: lib})
}

// buildHandlerWith is buildHandler with the learning assistant's dependencies.
func buildHandlerWith(repo skillsrepo.SkillsRepository, pool *pgxpool.Pool, authCfg auth.Config, assistant assistantDeps) http.Handler {
	gap := gapSource{analyzer: sgservices.New(sgrepositories.New(pool))}
	authFeature := auth.RegisterRoutes(auth.Deps{Pool: pool, Config: authCfg})
	router := routes.NewRouter(
		status.RegisterRoutes,
		skills.RegisterRoutes(repo),
		authFeature.Register,
		userskills.RegisterRoutes(pool, authFeature.Verifier),
		profile.RegisterRoutes(pool, authFeature.Verifier),
		learningpaths.RegisterRoutes(pool, authFeature.Verifier, gap),
		skillgap.RegisterRoutes(pool, authFeature.Verifier),
		learningassistant.RegisterRoutes(learningassistant.Deps{
			Verifier: authFeature.Verifier,
			Tasks:    assistantTaskSource{tasks: lpservices.New(lprepositories.New(pool), gap)},
			Paths:    assistantPathSource{paths: lpservices.New(lprepositories.New(pool), gap)},
			LLM:      assistant.llm,
			Prompts:  assistant.prompts,
		}),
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
