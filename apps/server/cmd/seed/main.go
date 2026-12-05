// Command seed loads initial data by running the seeder of each feature.
package main

import (
	"context"
	"log"
	"os"
	"os/signal"
	"syscall"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/edwindijas/go-beyond-your-stack/apps/server/app/config"
	"github.com/edwindijas/go-beyond-your-stack/apps/server/app/database"
	skillsseeds "github.com/edwindijas/go-beyond-your-stack/apps/server/features/skills/seeds"
)

// seeder runs one feature's seed. Add new features here.
type seeder struct {
	name string
	run  func(ctx context.Context, pool *pgxpool.Pool) error
}

var seeders = []seeder{
	{name: "skills", run: func(ctx context.Context, pool *pgxpool.Pool) error { return skillsseeds.Run(ctx, pool) }},
}

func main() {
	os.Exit(run())
}

// run returns the process exit code: 0 when every seeder succeeds, 1 otherwise.
func run() int {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	cfg, err := config.New()
	if err != nil {
		log.Printf("failed to load config: %v", err)
		return 1
	}
	pool, err := database.NewPool(ctx, cfg.DatabaseURL)
	if err != nil {
		log.Printf("failed to connect to database: %v", err)
		return 1
	}
	defer pool.Close()

	for _, s := range seeders {
		log.Printf("seeding %s", s.name)
		if err := s.run(ctx, pool); err != nil {
			log.Printf("seed %s failed: %v", s.name, err)
			return 1
		}
	}
	return 0
}
