// Package seeds loads initial data for the skills feature.
package seeds

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"os"
	"sort"
	"strings"

	"github.com/jackc/pgx/v5"

	"github.com/edwindijas/go-beyond-your-stack/apps/server/features/skills/db"
	"github.com/edwindijas/go-beyond-your-stack/apps/server/features/skills/repositories"
)

// skillsFilePath is the path to the skills data file, relative to apps/server
// (the working directory of `make seed`).
const skillsFilePath = "../../skills.json"

// DB is the database handle the seeder needs: it runs all inserts inside one
// transaction, so it must be able to begin one. *pgxpool.Pool satisfies it.
type DB interface {
	Begin(ctx context.Context) (pgx.Tx, error)
}

// seedEntry is one element of skills.json. ID only links an entry to its
// parent inside the file; it is never written to the database.
type seedEntry struct {
	ID       int64  `json:"id"`
	Name     string `json:"name"`
	ParentID *int64 `json:"parent_id"`
}

// Result reports how many skills were inserted and how many already existed.
type Result struct {
	Inserted int
	Skipped  int
}

// Run seeds the skills table from skills.json. It is safe to run repeatedly:
// skills whose name already exists are skipped. All inserts happen in one
// transaction, so an error leaves the table unchanged.
func Run(ctx context.Context, conn DB) error {
	entries, err := loadEntries(skillsFilePath)
	if err != nil {
		return err
	}
	ordered, err := orderParentsFirst(entries)
	if err != nil {
		return err
	}

	tx, err := conn.Begin(ctx)
	if err != nil {
		return fmt.Errorf("begin skills seed transaction: %w", err)
	}
	// Rollback after a successful commit is a no-op.
	defer func() { _ = tx.Rollback(ctx) }()

	res, err := apply(ctx, repositories.NewSkillsRepository(db.DBTX(tx)), entries, ordered)
	if err != nil {
		return err
	}
	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("commit skills seed: %w", err)
	}
	log.Printf("skills seed: %d inserted, %d skipped", res.Inserted, res.Skipped)
	return nil
}

// loadEntries checks that the file exists and parses it.
func loadEntries(path string) ([]seedEntry, error) {
	if _, err := os.Stat(path); err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return nil, fmt.Errorf("skills file not found at %q", path)
		}
		return nil, fmt.Errorf("check skills file %q: %w", path, err)
	}
	raw, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read skills file %q: %w", path, err)
	}
	var entries []seedEntry
	if err := json.Unmarshal(raw, &entries); err != nil {
		return nil, fmt.Errorf("parse skills file %q: %w", path, err)
	}
	return entries, nil
}

// orderParentsFirst returns the indexes of entries ordered so that every
// parent comes before its children. It rejects blank names, duplicate file
// ids, parents that do not exist in the file, and cycles.
func orderParentsFirst(entries []seedEntry) ([]int, error) {
	index := make(map[int64]int, len(entries))
	for i, e := range entries {
		if strings.TrimSpace(e.Name) == "" {
			return nil, fmt.Errorf("skills file: entry with id %d has a blank name", e.ID)
		}
		if _, dup := index[e.ID]; dup {
			return nil, fmt.Errorf("skills file: duplicate id %d", e.ID)
		}
		index[e.ID] = i
	}

	depth := make([]int, len(entries))
	for i, e := range entries {
		d := 0
		cur := e
		seen := map[int64]bool{e.ID: true}
		for cur.ParentID != nil {
			pi, ok := index[*cur.ParentID]
			if !ok {
				return nil, fmt.Errorf("skills file: %q (id %d) has unknown parent_id %d", cur.Name, cur.ID, *cur.ParentID)
			}
			cur = entries[pi]
			if seen[cur.ID] {
				return nil, fmt.Errorf("skills file: parent cycle involving %q (id %d)", e.Name, e.ID)
			}
			seen[cur.ID] = true
			d++
		}
		depth[i] = d
	}

	order := make([]int, len(entries))
	for i := range order {
		order[i] = i
	}
	sort.SliceStable(order, func(a, b int) bool { return depth[order[a]] < depth[order[b]] })
	return order, nil
}

// apply inserts the entries in the given order. A child's parent is found by
// the parent's name, so database ids never come from the file.
func apply(ctx context.Context, repo repositories.SkillsRepository, entries []seedEntry, order []int) (Result, error) {
	byID := make(map[int64]seedEntry, len(entries))
	for _, e := range entries {
		byID[e.ID] = e
	}

	var res Result
	for _, i := range order {
		e := entries[i]
		var parentID *int64
		if e.ParentID != nil {
			parentName := byID[*e.ParentID].Name
			parent, err := repo.GetByName(ctx, parentName)
			if err != nil {
				return Result{}, fmt.Errorf("seed skill %q: find parent %q: %w", e.Name, parentName, err)
			}
			parentID = &parent.ID
		}
		_, created, err := repo.CreateIfNotExists(ctx, e.Name, parentID)
		if err != nil {
			return Result{}, fmt.Errorf("seed skill %q: %w", e.Name, err)
		}
		if created {
			res.Inserted++
		} else {
			res.Skipped++
		}
	}
	return res, nil
}
