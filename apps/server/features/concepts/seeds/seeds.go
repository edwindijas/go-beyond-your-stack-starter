package seeds

import (
	"context"
	"fmt"
	"log/slog"
	"sort"

	"github.com/edwindijas/go-beyond-your-stack/apps/server/features/concepts/db"
	"github.com/jackc/pgx/v5"
)

// DB is the part of a connection pool the seeder needs: it starts the one
// transaction that holds the whole run.
type DB interface {
	Begin(ctx context.Context) (pgx.Tx, error)
}

// Run seeds the database from the catalogue described by opts. It loads and
// plans before it touches the database, then applies everything in one
// transaction. Any error, including a cancelled context, rolls the
// transaction back and leaves the database unchanged. Errors wrap the cause,
// so errors.Is(err, context.Canceled) holds after a cancellation.
func Run(ctx context.Context, conn DB, opts Options) (Result, error) {
	src, err := loadCatalogue(opts)
	if err != nil {
		return Result{}, fmt.Errorf("seed concepts: %w", err)
	}
	p, err := buildPlan(src)
	if err != nil {
		return Result{}, fmt.Errorf("seed concepts: plan: %w", err)
	}

	tx, err := conn.Begin(ctx)
	if err != nil {
		return Result{}, fmt.Errorf("seed concepts: begin transaction: %w", err)
	}
	// Rollback after a successful commit returns pgx.ErrTxClosed, which is
	// ignored. Use a context that survives cancellation so the rollback is sent.
	defer func() { _ = tx.Rollback(context.WithoutCancel(ctx)) }()

	res, err := apply(ctx, db.New(tx), p)
	if err != nil {
		return Result{}, fmt.Errorf("seed concepts: apply: %w", err)
	}
	if err := ctx.Err(); err != nil {
		return Result{}, fmt.Errorf("seed concepts: %w", err)
	}
	if err := tx.Commit(ctx); err != nil {
		return Result{}, fmt.Errorf("seed concepts: commit: %w", err)
	}

	logResult(res)
	return res, nil
}

// logResult logs the per-table counts, one line per table in name order.
func logResult(res Result) {
	tables := make([]string, 0, len(res.Tables))
	for t := range res.Tables {
		tables = append(tables, t)
	}
	sort.Strings(tables)
	for _, t := range tables {
		r := res.Tables[t]
		slog.Info("concepts seed", "table", t, "inserted", r.Inserted, "updated", r.Updated, "deleted", r.Deleted)
	}
}
