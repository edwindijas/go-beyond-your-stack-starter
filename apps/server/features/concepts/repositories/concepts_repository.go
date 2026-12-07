// Package repositories is the data access layer of the concepts feature. Its
// public API identifies concepts by their catalogue code (for example
// "prog.fundamentals.functions"). Numeric primary keys stay inside the package.
package repositories

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgtype"

	conceptsdb "github.com/edwindijas/go-beyond-your-stack/apps/server/features/concepts/db"
)

// Concept is a programming concept in the catalogue shape described in
// data/programming/README.md. References to other concepts are codes.
type Concept struct {
	PK                 int64    `json:"-"`  // programming_concepts.id, never serialised
	ID                 string   `json:"id"` // programming_concepts.code
	Name               string   `json:"name"`
	Slug               string   `json:"slug"`
	Description        string   `json:"description"`
	Level              string   `json:"level"`
	Category           string   `json:"category"`
	ParentID           *string  `json:"parent_id"` // parent's code
	Prerequisites      []string `json:"prerequisites"`
	LearningObjectives []string `json:"learning_objectives"`
	SubConcepts        []string `json:"sub_concepts"`
	RelatedConcepts    []string `json:"related_concepts"`
	Tags               []string `json:"tags"`
}

// ConceptSummary is a concept row without its relations.
type ConceptSummary struct {
	ID       string  `json:"id"`
	Name     string  `json:"name"`
	Slug     string  `json:"slug"`
	Level    string  `json:"level"`
	Category string  `json:"category"`
	ParentID *string `json:"parent_id"`
}

// HierarchyNode is one concept in a subtree. Depth is 0 for the root. ParentID
// is nil for the root, whose parent is not part of the subtree.
type HierarchyNode struct {
	ID       string  `json:"id"`
	Name     string  `json:"name"`
	ParentID *string `json:"parent_id"`
	Depth    int     `json:"depth"`
}

// Scores are the seven similarity dimensions of a mapping.
type Scores struct {
	Purpose    float64 `json:"purpose"`
	Syntax     float64 `json:"syntax"`
	Semantics  float64 `json:"semantics"`
	Behaviour  float64 `json:"behaviour"`
	Memory     float64 `json:"memory"`
	TypeSystem float64 `json:"type_system"`
	Runtime    float64 `json:"runtime"`
}

// SimilarityMapping maps a construct in one language to a construct in
// another for a concept. SkillID is the concept code.
type SimilarityMapping struct {
	SkillID           string  `json:"skill_id"`
	Source            string  `json:"source"`
	Target            string  `json:"target"`
	Scores            Scores  `json:"scores"`
	OverallSimilarity float64 `json:"overall_similarity"`
	Relationship      string  `json:"relationship"`
	LearningAction    string  `json:"learning_action"`
}

// SimilarityFilter selects mappings. Zero values mean "no filter". Limit
// defaults to DefaultLimit when not positive.
type SimilarityFilter struct {
	SkillCode    string
	Source       string
	Target       string
	Relationship string
	MinOverall   *float64
	Limit        int
	Offset       int
}

// DefaultLimit is the page size used when a filter has no positive Limit.
const DefaultLimit = 100

var (
	ErrNotFound    = errors.New("concept not found")
	ErrHasChildren = errors.New("concept has child concepts")
	ErrDuplicate   = errors.New("duplicate record")
	ErrInvalid     = errors.New("invalid value")
)

// ConceptsRepository provides persistence operations for concepts.
type ConceptsRepository interface {
	// GetConcept returns the full concept for a code, or ErrNotFound.
	GetConcept(ctx context.Context, code string) (Concept, error)
	// GetHierarchy returns the subtree under rootCode down to maxDepth levels
	// (0 returns only the root), or ErrNotFound.
	GetHierarchy(ctx context.Context, rootCode string, maxDepth int) ([]HierarchyNode, error)
	// ListChildren returns the direct children of parentCode, or ErrNotFound.
	ListChildren(ctx context.Context, parentCode string) ([]ConceptSummary, error)
	// ListSimilarity returns mappings matching the filter.
	ListSimilarity(ctx context.Context, f SimilarityFilter) ([]SimilarityMapping, error)
	// ReplaceConcept inserts or updates a concept and replaces its
	// objectives, prerequisites, related concepts and tags in one
	// transaction. Every referenced code must already exist, so an importer
	// writes all concepts parent-first without links, then writes them again
	// with their links. The code and slug of an existing concept cannot change.
	ReplaceConcept(ctx context.Context, c Concept) error
	// DeleteConcept removes a concept, or returns ErrNotFound, or
	// ErrHasChildren when it still has child concepts.
	DeleteConcept(ctx context.Context, code string) error
}

// TxBeginner is implemented by *pgxpool.Pool, *pgx.Conn and pgx.Tx.
type TxBeginner interface {
	Begin(ctx context.Context) (pgx.Tx, error)
}

type conceptsRepository struct {
	q    *conceptsdb.Queries
	conn conceptsdb.DBTX
}

// NewConceptsRepository returns a ConceptsRepository backed by the sqlc
// queries. ReplaceConcept needs a conn that also implements TxBeginner, such
// as a *pgxpool.Pool.
func NewConceptsRepository(conn conceptsdb.DBTX) ConceptsRepository {
	return &conceptsRepository{q: conceptsdb.New(conn), conn: conn}
}

const (
	opGet        = "get concept"
	opHierarchy  = "get concept hierarchy"
	opChildren   = "list child concepts"
	opSimilarity = "list similarity mappings"
	opReplace    = "replace concept"
	opDelete     = "delete concept"
)

func (r *conceptsRepository) GetConcept(ctx context.Context, code string) (Concept, error) {
	row, err := r.q.GetConceptDetailByCode(ctx, code)
	if err != nil {
		return Concept{}, mapError(opGet, err)
	}
	return toConcept(row), nil
}

func (r *conceptsRepository) GetHierarchy(ctx context.Context, rootCode string, maxDepth int) ([]HierarchyNode, error) {
	if maxDepth < 0 {
		return nil, fmt.Errorf("%s: %w: negative max depth", opHierarchy, ErrInvalid)
	}
	root, err := r.q.GetConceptByCode(ctx, rootCode)
	if err != nil {
		return nil, mapError(opHierarchy, err)
	}
	rows, err := r.q.GetConceptHierarchy(ctx, conceptsdb.GetConceptHierarchyParams{
		RootID:   root.ID,
		MaxDepth: int32(min(maxDepth, 1<<30)),
	})
	if err != nil {
		return nil, mapError(opHierarchy, err)
	}
	codes := make(map[int64]string, len(rows))
	for _, row := range rows {
		codes[row.ID] = row.Code
	}
	out := make([]HierarchyNode, 0, len(rows))
	for _, row := range rows {
		var parent *string
		if row.ParentID.Valid {
			if code, ok := codes[row.ParentID.Int64]; ok {
				parent = &code
			}
		}
		out = append(out, HierarchyNode{ID: row.Code, Name: row.Name, ParentID: parent, Depth: int(row.Depth)})
	}
	return out, nil
}

func (r *conceptsRepository) ListChildren(ctx context.Context, parentCode string) ([]ConceptSummary, error) {
	parent, err := r.q.GetConceptByCode(ctx, parentCode)
	if err != nil {
		return nil, mapError(opChildren, err)
	}
	rows, err := r.q.ListChildConcepts(ctx, parent.ID)
	if err != nil {
		return nil, mapError(opChildren, err)
	}
	out := make([]ConceptSummary, 0, len(rows))
	for _, row := range rows {
		out = append(out, ConceptSummary{
			ID:       row.Code,
			Name:     row.Name,
			Slug:     row.Slug,
			Level:    string(row.Level),
			Category: row.Category,
			ParentID: &parentCode,
		})
	}
	return out, nil
}

func (r *conceptsRepository) ListSimilarity(ctx context.Context, f SimilarityFilter) ([]SimilarityMapping, error) {
	if f.Offset < 0 {
		return nil, fmt.Errorf("%s: %w: negative offset", opSimilarity, ErrInvalid)
	}
	limit := f.Limit
	if limit <= 0 {
		limit = DefaultLimit
	}
	if f.Relationship != "" && !validRelationship(f.Relationship) {
		return nil, fmt.Errorf("%s: %w: relationship %q", opSimilarity, ErrInvalid, f.Relationship)
	}

	var skillID pgtype.Int8
	if f.SkillCode != "" {
		skill, err := r.q.GetConceptByCode(ctx, f.SkillCode)
		if err != nil {
			return nil, mapError(opSimilarity, err)
		}
		skillID = pgtype.Int8{Int64: skill.ID, Valid: true}
	}

	var rows []conceptsdb.SkillSimilarityMapping
	var err error
	switch {
	case f.Source != "" || f.Target != "":
		rows, err = r.listByConstruct(ctx, f, skillID)
		if err == nil {
			rows = page(rows, f.Offset, limit)
		}
	default:
		rows, err = r.q.FilterSimilarityMappings(ctx, conceptsdb.FilterSimilarityMappingsParams{
			SkillID: skillID,
			Relationship: conceptsdb.NullSimilarityRelationship{
				SimilarityRelationship: conceptsdb.SimilarityRelationship(f.Relationship),
				Valid:                  f.Relationship != "",
			},
			MinOverall: f.MinOverall,
			PageOffset: int32(min(f.Offset, 1<<30)),
			PageSize:   int32(min(limit, 1<<30)),
		})
	}
	if err != nil {
		return nil, mapError(opSimilarity, err)
	}

	codes := make(map[int64]string)
	if f.SkillCode != "" {
		codes[skillID.Int64] = f.SkillCode
	}
	out := make([]SimilarityMapping, 0, len(rows))
	for _, row := range rows {
		code, ok := codes[row.SkillID]
		if !ok {
			c, err := r.q.GetConcept(ctx, row.SkillID)
			if err != nil {
				return nil, mapError(opSimilarity, err)
			}
			code = c.Code
			codes[row.SkillID] = code
		}
		out = append(out, toMapping(row, code))
	}
	return out, nil
}

// listByConstruct reads by source and/or target, then applies the remaining
// filters in memory because those queries have no other parameters.
func (r *conceptsRepository) listByConstruct(ctx context.Context, f SimilarityFilter, skillID pgtype.Int8) ([]conceptsdb.SkillSimilarityMapping, error) {
	var rows []conceptsdb.SkillSimilarityMapping
	var err error
	switch {
	case f.Source != "" && f.Target != "":
		rows, err = r.q.ListSimilarityMappingsBetween(ctx, conceptsdb.ListSimilarityMappingsBetweenParams{Source: f.Source, Target: f.Target})
	case f.Source != "":
		rows, err = r.q.ListSimilarityMappingsBySource(ctx, f.Source)
	default:
		rows, err = r.q.ListSimilarityMappingsByTarget(ctx, f.Target)
	}
	if err != nil {
		return nil, err
	}
	kept := rows[:0]
	for _, row := range rows {
		if skillID.Valid && row.SkillID != skillID.Int64 {
			continue
		}
		if f.Relationship != "" && string(row.Relationship) != f.Relationship {
			continue
		}
		if f.MinOverall != nil && row.OverallSimilarity < *f.MinOverall {
			continue
		}
		kept = append(kept, row)
	}
	return kept, nil
}

func (r *conceptsRepository) DeleteConcept(ctx context.Context, code string) error {
	c, err := r.q.GetConceptByCode(ctx, code)
	if err != nil {
		return mapError(opDelete, err)
	}
	n, err := r.q.DeleteConcept(ctx, c.ID)
	if err != nil {
		return mapError(opDelete, err)
	}
	if n == 0 {
		return fmt.Errorf("%s: %w", opDelete, ErrNotFound)
	}
	return nil
}

func (r *conceptsRepository) ReplaceConcept(ctx context.Context, c Concept) (err error) {
	level, ok := toLevel(c.Level)
	if !ok {
		return fmt.Errorf("%s: %w: level %q", opReplace, ErrInvalid, c.Level)
	}
	beginner, ok := r.conn.(TxBeginner)
	if !ok {
		return fmt.Errorf("%s: connection cannot begin a transaction", opReplace)
	}
	tx, err := beginner.Begin(ctx)
	if err != nil {
		return fmt.Errorf("%s: begin: %w", opReplace, err)
	}
	defer func() {
		if err != nil {
			_ = tx.Rollback(ctx)
		}
	}()
	q := r.q.WithTx(tx)

	var parent pgtype.Int8
	if c.ParentID != nil {
		id, err := resolve(ctx, q, *c.ParentID)
		if err != nil {
			return err
		}
		parent = pgtype.Int8{Int64: id, Valid: true}
	}

	pk, err := upsertConcept(ctx, q, c, level, parent)
	if err != nil {
		return err
	}

	// Objectives.
	if _, err := q.DeleteConceptLearningObjectives(ctx, pk); err != nil {
		return mapError(opReplace, err)
	}
	if len(c.LearningObjectives) > 0 {
		if err := q.AddConceptLearningObjectives(ctx, conceptsdb.AddConceptLearningObjectivesParams{ConceptID: pk, Objectives: c.LearningObjectives}); err != nil {
			return mapError(opReplace, err)
		}
	}

	// Prerequisites.
	existing, err := q.ListConceptPrerequisites(ctx, pk)
	if err != nil {
		return mapError(opReplace, err)
	}
	for _, p := range existing {
		if _, err := q.RemoveConceptPrerequisite(ctx, conceptsdb.RemoveConceptPrerequisiteParams{ConceptID: pk, PrerequisiteConceptID: p.ID}); err != nil {
			return mapError(opReplace, err)
		}
	}
	for _, code := range c.Prerequisites {
		id, err := resolve(ctx, q, code)
		if err != nil {
			return err
		}
		if err := q.AddConceptPrerequisite(ctx, conceptsdb.AddConceptPrerequisiteParams{ConceptID: pk, PrerequisiteConceptID: id}); err != nil {
			return mapError(opReplace, err)
		}
	}

	// Related concepts (both directions are handled by the queries).
	related, err := q.ListRelatedConcepts(ctx, pk)
	if err != nil {
		return mapError(opReplace, err)
	}
	for _, rc := range related {
		if _, err := q.RemoveRelatedConcept(ctx, conceptsdb.RemoveRelatedConceptParams{ConceptID: pk, RelatedConceptID: rc.ID}); err != nil {
			return mapError(opReplace, err)
		}
	}
	for _, code := range c.RelatedConcepts {
		id, err := resolve(ctx, q, code)
		if err != nil {
			return err
		}
		if err := q.AddRelatedConcept(ctx, conceptsdb.AddRelatedConceptParams{ConceptID: pk, RelatedConceptID: id}); err != nil {
			return mapError(opReplace, err)
		}
	}

	// Tags.
	tags, err := q.ListConceptTags(ctx, pk)
	if err != nil {
		return mapError(opReplace, err)
	}
	for _, t := range tags {
		if _, err := q.RemoveTagFromConcept(ctx, conceptsdb.RemoveTagFromConceptParams{ConceptID: pk, TagID: t.ID}); err != nil {
			return mapError(opReplace, err)
		}
	}
	if len(c.Tags) > 0 {
		if err := q.AddTagsToConceptByName(ctx, conceptsdb.AddTagsToConceptByNameParams{ConceptID: pk, Names: c.Tags}); err != nil {
			return mapError(opReplace, err)
		}
	}

	if err := tx.Commit(ctx); err != nil {
		return mapError(opReplace, err)
	}
	return nil
}

// upsertConcept creates the concept or updates the mutable columns of an
// existing one, and returns its numeric key.
func upsertConcept(ctx context.Context, q *conceptsdb.Queries, c Concept, level conceptsdb.ConceptLevel, parent pgtype.Int8) (int64, error) {
	existing, err := q.GetConceptByCode(ctx, c.ID)
	switch {
	case errors.Is(err, pgx.ErrNoRows):
		row, err := q.CreateConcept(ctx, conceptsdb.CreateConceptParams{
			Code:        c.ID,
			Name:        c.Name,
			Slug:        c.Slug,
			Description: c.Description,
			Level:       level,
			Category:    c.Category,
			ParentID:    parent,
		})
		if err != nil {
			return 0, mapError(opReplace, err)
		}
		return row.ID, nil
	case err != nil:
		return 0, mapError(opReplace, err)
	}
	if existing.Slug != c.Slug {
		return 0, fmt.Errorf("%s: %w: slug of %q cannot change", opReplace, ErrInvalid, c.ID)
	}
	row, err := q.UpdateConcept(ctx, conceptsdb.UpdateConceptParams{
		ID:          existing.ID,
		Name:        c.Name,
		Description: c.Description,
		Level:       level,
		Category:    c.Category,
		ParentID:    parent,
	})
	if err != nil {
		return 0, mapError(opReplace, err)
	}
	return row.ID, nil
}

// resolve returns the numeric key of the concept with the given code.
func resolve(ctx context.Context, q *conceptsdb.Queries, code string) (int64, error) {
	row, err := q.GetConceptByCode(ctx, code)
	if err != nil {
		return 0, fmt.Errorf("resolve %q: %w", code, mapError(opReplace, err))
	}
	return row.ID, nil
}

const (
	pgUniqueViolation   = "23505"
	pgFKViolation       = "23503"
	pgRestrictViolation = "23001" // ON DELETE RESTRICT (not NO ACTION) reports this instead of 23503
	pgCheckViolation    = "23514"
)

// mapError converts pgx/Postgres errors into repository sentinel errors. A
// foreign key or restrict violation on delete means the concept still has children. Other
// errors are wrapped with the operation name.
func mapError(op string, err error) error {
	if err == nil {
		return nil
	}
	if errors.Is(err, pgx.ErrNoRows) {
		return fmt.Errorf("%s: %w", op, ErrNotFound)
	}
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) {
		switch pgErr.Code {
		case pgUniqueViolation:
			return fmt.Errorf("%s: %w: %s", op, ErrDuplicate, pgErr.ConstraintName)
		case pgFKViolation, pgRestrictViolation:
			if op == opDelete {
				return fmt.Errorf("%s: %w", op, ErrHasChildren)
			}
			return fmt.Errorf("%s: %w: %s", op, ErrInvalid, pgErr.ConstraintName)
		case pgCheckViolation:
			return fmt.Errorf("%s: %w: %s", op, ErrInvalid, pgErr.ConstraintName)
		}
	}
	return fmt.Errorf("%s: %w", op, err)
}

func toLevel(s string) (conceptsdb.ConceptLevel, bool) {
	switch l := conceptsdb.ConceptLevel(s); l {
	case conceptsdb.ConceptLevelBasic, conceptsdb.ConceptLevelIntermediate, conceptsdb.ConceptLevelAdvanced:
		return l, true
	}
	return "", false
}

func validRelationship(s string) bool {
	switch conceptsdb.SimilarityRelationship(s) {
	case conceptsdb.SimilarityRelationshipEquivalent,
		conceptsdb.SimilarityRelationshipSimilar,
		conceptsdb.SimilarityRelationshipPartial,
		conceptsdb.SimilarityRelationshipDifferent,
		conceptsdb.SimilarityRelationshipNone:
		return true
	}
	return false
}

func toConcept(row conceptsdb.GetConceptDetailByCodeRow) Concept {
	var parent *string
	if row.ParentCode.Valid {
		v := row.ParentCode.String
		parent = &v
	}
	return Concept{
		PK:                 row.ID,
		ID:                 row.Code,
		Name:               row.Name,
		Slug:               row.Slug,
		Description:        row.Description,
		Level:              string(row.Level),
		Category:           row.Category,
		ParentID:           parent,
		Prerequisites:      nonNil(row.Prerequisites),
		LearningObjectives: nonNil(row.LearningObjectives),
		SubConcepts:        nonNil(row.SubConcepts),
		RelatedConcepts:    nonNil(row.RelatedConcepts),
		Tags:               nonNil(row.Tags),
	}
}

func toMapping(row conceptsdb.SkillSimilarityMapping, skillCode string) SimilarityMapping {
	return SimilarityMapping{
		SkillID: skillCode,
		Source:  row.Source,
		Target:  row.Target,
		Scores: Scores{
			Purpose:    row.ScoresPurpose,
			Syntax:     row.ScoresSyntax,
			Semantics:  row.ScoresSemantics,
			Behaviour:  row.ScoresBehaviour,
			Memory:     row.ScoresMemory,
			TypeSystem: row.ScoresTypeSystem,
			Runtime:    row.ScoresRuntime,
		},
		OverallSimilarity: row.OverallSimilarity,
		Relationship:      string(row.Relationship),
		LearningAction:    string(row.LearningAction),
	}
}

func nonNil(s []string) []string {
	if s == nil {
		return []string{}
	}
	return s
}

func page[T any](rows []T, offset, limit int) []T {
	if offset >= len(rows) {
		return nil
	}
	end := min(offset+limit, len(rows))
	return rows[offset:end]
}
