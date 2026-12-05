// Package config loads application settings from environment variables.
package config

import (
	"fmt"
	"os"
	"strconv"
)

const defaultPort = "8080"

// Config holds the application settings.
type Config struct {
	Port string // numeric string in [1, 65535], e.g. "8080"
}

// New reads PORT from the environment, defaults to "8080" when it is unset
// or empty, and returns an error naming PORT unless the value is an integer
// in [1, 65535]. It keeps no package-level state; each call re-reads the
// environment.
func New() (Config, error) {
	port := os.Getenv("PORT")
	if port == "" {
		port = defaultPort
	}
	if err := validatePort(port); err != nil {
		return Config{}, err
	}
	return Config{Port: port}, nil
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
