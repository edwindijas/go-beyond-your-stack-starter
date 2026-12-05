// Package database creates and verifies the Postgres connection pool.
package database

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

// pingTimeout bounds the connectivity check performed by NewPool.
const pingTimeout = 5 * time.Second

// NewPool creates a pgx connection pool for url and verifies connectivity.
// If the ping fails or times out, the pool is closed and an error is returned.
// Returned errors never include url, because it may contain a password.
func NewPool(ctx context.Context, url string) (*pgxpool.Pool, error) {
	pool, err := pgxpool.New(ctx, url)
	if err != nil {
		// pgx parse errors can echo parts of the URL, so drop the cause.
		return nil, errors.New("create database pool: invalid connection configuration")
	}

	pingCtx, cancel := context.WithTimeout(ctx, pingTimeout)
	defer cancel()

	if err := pool.Ping(pingCtx); err != nil {
		pool.Close()
		// Ping errors may include host and user details; keep only the
		// context-level cause so the URL cannot leak.
		if cerr := pingCtx.Err(); cerr != nil {
			return nil, fmt.Errorf("ping database: %w", cerr)
		}
		return nil, errors.New("ping database: connection failed")
	}

	return pool, nil
}
