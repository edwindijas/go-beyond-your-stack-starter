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
const skillsFilePath = "data/lang/skills.json"

// DB is the database handle the seeder needs: it runs all inserts inside one
// transaction, so it must be able to begin one. *pgxpool.Pool satisfies it.
type DB interface {
	Begin(ctx context.Context) (pgx.Tx, error)
}

// seedEntry is one element of data/lang/skills.json. Parent is the name of
// the parent skill, or nil for a root skill.
type seedEntry struct {
	Name     string  `json:"name"`
	Parent   *string `json:"parent"`
	Type     string  `json:"type"`
	CanTutor bool    `json:"can_tutor"`
	// LanguageSlug links the skill to a language in data/lang/constructs.json.
	LanguageSlug *string `json:"language_slug,omitempty"`
}

// Result reports how many skills were inserted and how many already existed.
type Result struct {
	Inserted int
	Skipped  int
}

// Run seeds the skills table from data/lang/skills.json. It is safe to run
// repeatedly: skills whose name already exists are counted as skipped, but their
// type, can_tutor and language_slug are refreshed from the file. All inserts happen in one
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
// parent comes before its children. It rejects blank or duplicate names, blank
// types, parents that do not exist in the file, and cycles.
func orderParentsFirst(entries []seedEntry) ([]int, error) {
	index := make(map[string]int, len(entries))
	for i, e := range entries {
		if strings.TrimSpace(e.Name) == "" {
			return nil, fmt.Errorf("skills file: entry %d has a blank name", i)
		}
		if strings.TrimSpace(e.Type) == "" {
			return nil, fmt.Errorf("skills file: %q has a blank type", e.Name)
		}
		if _, dup := index[e.Name]; dup {
			return nil, fmt.Errorf("skills file: duplicate name %q", e.Name)
		}
		index[e.Name] = i
	}
	depth := make([]int, len(entries))
	for i, e := range entries {
		d := 0
		cur := e
		seen := map[string]bool{e.Name: true}
		for cur.Parent != nil {
			pi, ok := index[*cur.Parent]
			if !ok {
				return nil, fmt.Errorf("skills file: %q has unknown parent %q", cur.Name, *cur.Parent)
			}
			cur = entries[pi]
			if seen[cur.Name] {
				return nil, fmt.Errorf("skills file: parent cycle involving %q", e.Name)
			}
			seen[cur.Name] = true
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
	var res Result
	for _, i := range order {
		e := entries[i]
		var parentID *int64
		if e.Parent != nil {
			parent, err := repo.GetByName(ctx, *e.Parent)
			if err != nil {
				return Result{}, fmt.Errorf("seed skill %q: find parent %q: %w", e.Name, *e.Parent, err)
			}
			parentID = &parent.ID
		}
		_, created, err := repo.Seed(ctx, repositories.SeedSkill{
			Name: e.Name, ParentID: parentID, Type: e.Type, CanTutor: e.CanTutor, LanguageSlug: e.LanguageSlug,
		})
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
