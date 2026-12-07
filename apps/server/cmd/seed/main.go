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
	conceptsseeds "github.com/edwindijas/go-beyond-your-stack/apps/server/features/concepts/seeds"
	skillsseeds "github.com/edwindijas/go-beyond-your-stack/apps/server/features/skills/seeds"
)

// seeder runs one feature's seed. Add new features here.
type seeder struct {
	name string
	run  func(ctx context.Context, pool *pgxpool.Pool) error
}

// catalogueDirEnv names the environment variable that overrides the concepts
// catalogue root. When unset, the seeder uses its default root.
const catalogueDirEnv = "CATALOGUE_DIR"

// seedConcepts runs the concepts seeder. Tests replace it to avoid a database.
var seedConcepts = func(ctx context.Context, pool *pgxpool.Pool, opts conceptsseeds.Options) error {
	_, err := conceptsseeds.Run(ctx, pool, opts)
	return err
}

// newSeeders returns the seeders in execution order. The concepts seeder runs
// after the skills seeder. catalogueDir is the concepts catalogue root; empty
// selects the default.
func newSeeders(catalogueDir string) []seeder {
	return []seeder{
		{name: "skills", run: func(ctx context.Context, pool *pgxpool.Pool) error { return skillsseeds.Run(ctx, pool) }},
		{name: "concepts", run: func(ctx context.Context, pool *pgxpool.Pool) error {
			return seedConcepts(ctx, pool, conceptsseeds.Options{Root: catalogueDir})
		}},
	}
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

	catalogueDir, _ := os.LookupEnv(catalogueDirEnv)
	return runSeeders(ctx, pool, newSeeders(catalogueDir))
}

// runSeeders runs each seeder in order and stops at the first failure.
// It returns 0 on success and 1 otherwise.
func runSeeders(ctx context.Context, pool *pgxpool.Pool, list []seeder) int {
	for _, s := range list {
		log.Printf("seeding %s", s.name)
		if err := s.run(ctx, pool); err != nil {
			log.Printf("seed %s failed: %v", s.name, err)
			return 1
		}
	}
	return 0
}
