// Package config loads application settings from environment variables.
package config

import (
	"errors"
	"fmt"
	"log"
	"os"
	"strconv"
	"time"

	"github.com/edwindijas/go-beyond-your-stack/apps/server/internal/llm"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/joho/godotenv"
)

const defaultPort = "8080"

// Config holds the application settings.
type Config struct {
	Port        string
	DatabaseURL string
	Auth        Auth
	// LLM selects the language model. It is read from LLM_PROVIDER,
	// LLM_BASE_URL, LLM_API_KEY and LLM_MODEL and validated by llm.NewModel.
	// An empty LLM_MODEL switches the learning assistant off.
	LLM llm.LLMConfig
}

// Auth holds the authentication settings.
type Auth struct {
	JWTSecret       []byte
	AccessTokenTTL  time.Duration // ACCESS_TOKEN_TTL, default 720h
	RefreshTokenTTL time.Duration // REFRESH_TOKEN_TTL, default 168h
	ResetTokenTTL   time.Duration // RESET_TOKEN_TTL, default 30m
	BcryptCost      int           // BCRYPT_COST, default 12, range 10..14
	TrustProxy      bool          // TRUST_PROXY, default false
	CookieSecure    bool          // COOKIE_SECURE, default false
}

const (
	minJWTSecretBytes = 32
	minBcryptCost     = 10
	maxBcryptCost     = 14
)

// New reads DATABASE_URL, which must be a non-empty string accepted by
// pgxpool.ParseConfig; its errors never include the value. It also reads
// PORT from the environment, defaults to "8080" when it is unset or empty, and returns an error naming PORT unless the value is an integer
// in [1, 65535]. It keeps no package-level state; each call re-reads the
// environment.
func New() (Config, error) {
	// A missing .env is fine (variables may come from the environment);
	// an unreadable or malformed one is fatal.
	if err := godotenv.Load(); err != nil && !errors.Is(err, os.ErrNotExist) {
		log.Fatal("Error loading .env file")
	}
	port := os.Getenv("PORT")
	if port == "" {
		port = defaultPort
	}
	if err := validatePort(port); err != nil {
		return Config{}, err
	}
	dbURL := os.Getenv("DATABASE_URL")
	if dbURL == "" {
		return Config{}, errors.New("DATABASE_URL is required but unset or empty")
	}
	// The underlying parse error can echo the connection string, so it is
	// discarded rather than wrapped.
	if _, err := pgxpool.ParseConfig(dbURL); err != nil {
		return Config{}, errors.New("invalid DATABASE_URL: not a valid Postgres connection string")
	}
	auth, err := loadAuth()
	if err != nil {
		return Config{}, err
	}
	return Config{Port: port, DatabaseURL: dbURL, Auth: auth, LLM: llm.ConfigFromEnv()}, nil
}

// loadAuth reads the authentication settings. JWT_SECRET is required and
// must be at least 32 bytes; the other settings have defaults. Errors name
// the variable and never include the secret.
func loadAuth() (Auth, error) {
	secret := os.Getenv("JWT_SECRET")
	if len(secret) < minJWTSecretBytes {
		return Auth{}, fmt.Errorf("JWT_SECRET is required and must be at least %d bytes", minJWTSecretBytes)
	}
	a := Auth{JWTSecret: []byte(secret)}
	var err error
	if a.AccessTokenTTL, err = durationEnv("ACCESS_TOKEN_TTL", 720*time.Hour); err != nil {
		return Auth{}, err
	}
	if a.RefreshTokenTTL, err = durationEnv("REFRESH_TOKEN_TTL", 168*time.Hour); err != nil {
		return Auth{}, err
	}
	if a.ResetTokenTTL, err = durationEnv("RESET_TOKEN_TTL", 30*time.Minute); err != nil {
		return Auth{}, err
	}
	a.BcryptCost = 12
	if v := os.Getenv("BCRYPT_COST"); v != "" {
		n, err := strconv.Atoi(v)
		if err != nil || n < minBcryptCost || n > maxBcryptCost {
			return Auth{}, fmt.Errorf("invalid BCRYPT_COST %q: must be an integer from %d to %d", v, minBcryptCost, maxBcryptCost)
		}
		a.BcryptCost = n
	}
	if v := os.Getenv("TRUST_PROXY"); v != "" {
		b, err := strconv.ParseBool(v)
		if err != nil {
			return Auth{}, fmt.Errorf("invalid TRUST_PROXY %q: must be a boolean", v)
		}
		a.TrustProxy = b
	}
	if v := os.Getenv("COOKIE_SECURE"); v != "" {
		b, err := strconv.ParseBool(v)
		if err != nil {
			return Auth{}, fmt.Errorf("invalid COOKIE_SECURE %q: must be a boolean", v)
		}
		a.CookieSecure = b
	}
	return a, nil
}

func durationEnv(name string, def time.Duration) (time.Duration, error) {
	v := os.Getenv(name)
	if v == "" {
		return def, nil
	}
	d, err := time.ParseDuration(v)
	if err != nil || d <= 0 {
		return 0, fmt.Errorf("invalid %s %q: must be a positive duration such as 15m", name, v)
	}
	return d, nil
}

func validatePort(port string) error {
	// Digits only: rejects signs and whitespace that strconv.Atoi would
	// tolerate but that are not usable in a listen address.
	for _, r := range port {
		if r < '0' || r > '9' {
			return fmt.Errorf("invalid PORT %q: must be an integer from 1 to 65535", port)
		}
	}
	n, err := strconv.Atoi(port)
	if err != nil || n < 1 || n > 65535 {
		return fmt.Errorf("invalid PORT %q: must be an integer from 1 to 65535", port)
	}
	return nil
}
