// Package auth is the root of the auth feature: sign up, sign in, token
// refresh, sign out, current user and password recovery.
package auth

import (
	"log/slog"
	"net/http"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/edwindijas/go-beyond-your-stack/apps/server/app/middleware"
	"github.com/edwindijas/go-beyond-your-stack/apps/server/features/auth/controllers"
	"github.com/edwindijas/go-beyond-your-stack/apps/server/features/auth/mailer"
	"github.com/edwindijas/go-beyond-your-stack/apps/server/features/auth/password"
	"github.com/edwindijas/go-beyond-your-stack/apps/server/features/auth/repositories"
	authroutes "github.com/edwindijas/go-beyond-your-stack/apps/server/features/auth/routes"
	"github.com/edwindijas/go-beyond-your-stack/apps/server/features/auth/services"
	"github.com/edwindijas/go-beyond-your-stack/apps/server/features/auth/token"
)

// Default rate limit for the public auth routes, per client IP.
const (
	defaultRatePerSecond = 10.0 / 60.0 // 10 requests per minute
	defaultBurst         = 5
	limiterIdleTTL       = 10 * time.Minute
)

// Config holds the auth settings. It is defined here so the feature does not
// import app/config; app/app.go converts its own config into this struct.
type Config struct {
	JWTSecret       string
	AccessTokenTTL  time.Duration
	RefreshTokenTTL time.Duration
	ResetTokenTTL   time.Duration
	BcryptCost      int
	// TrustProxy makes the rate limiter read the client IP from the last
	// X-Forwarded-For entry.
	TrustProxy bool
	// CookieSecure sets the Secure attribute on the auth cookie.
	CookieSecure bool
}

// Deps are the feature's dependencies. Set Pool, or Repo for tests (Repo wins).
// Mailer, Clock and Limiter are optional.
type Deps struct {
	Pool   *pgxpool.Pool
	Repo   repositories.Repository
	Config Config
	// Mailer defaults to mailer.NewLogMailer(slog.Default()).
	Mailer mailer.Mailer
	// Clock defaults to time.Now.
	Clock func() time.Time
	// Limiter defaults to a token bucket of 10 requests per minute per IP with
	// burst 5, shared by all five public routes.
	Limiter middleware.Limiter
}

// Feature is the wired auth feature.
type Feature struct {
	// Register mounts the routes; it matches app/routes.RouteRegistrar.
	Register func(mux *http.ServeMux)
	// Verifier validates access tokens, for other features' Authenticate.
	Verifier middleware.TokenVerifier
}

// RegisterRoutes builds the hasher, token issuer, service and controller and
// returns the registrar and token verifier.
func RegisterRoutes(d Deps) Feature {
	repo := d.Repo
	if repo == nil {
		repo = repositories.NewPostgres(d.Pool)
	}
	m := d.Mailer
	if m == nil {
		m = mailer.NewLogMailer(slog.Default())
	}
	clock := d.Clock
	if clock == nil {
		clock = time.Now
	}
	limiter := d.Limiter
	if limiter == nil {
		limiter = middleware.NewTokenBucketLimiter(defaultRatePerSecond, defaultBurst, limiterIdleTTL, clock)
	}

	issuer := token.NewIssuer([]byte(d.Config.JWTSecret), d.Config.AccessTokenTTL, clock)
	service := services.NewAuthService(repo, password.NewHasher(d.Config.BcryptCost), issuer, m, clock, services.Config{
		RefreshTokenTTL: d.Config.RefreshTokenTTL,
		ResetTokenTTL:   d.Config.ResetTokenTTL,
		BcryptCost:      d.Config.BcryptCost,
	})
	controller := controllers.NewAuthController(service, d.Config.CookieSecure, d.Config.AccessTokenTTL)

	public := []middleware.Middleware{middleware.RateLimit(limiter, middleware.ClientIP(d.Config.TrustProxy))}
	protected := []middleware.Middleware{middleware.Authenticate(issuer), middleware.RequireJSONContentType()}

	return Feature{
		Register: func(mux *http.ServeMux) {
			authroutes.Register(mux, controller, public, protected)
		},
		Verifier: issuer,
	}
}
