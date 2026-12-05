// Package config loads application settings from environment variables.
package config

import (
	"errors"
	"fmt"
	"log"
	"os"
	"strconv"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/joho/godotenv"
)

const defaultPort = "8080"

// Config holds the application settings.
type Config struct {
	Port        string
	DatabaseURL string
}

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
	return Config{Port: port, DatabaseURL: dbURL}, nil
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
