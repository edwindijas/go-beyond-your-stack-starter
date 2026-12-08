package seeds

import (
	"context"
	"fmt"
	"strings"

	"github.com/edwindijas/go-beyond-your-stack/apps/server/features/concepts/db"
)

// batchSize is the maximum number of rows sent in one statement.
const batchSize = 5000

// Table names used as keys in Result.Tables.
const (
	tableConstructs  = "constructs"
	tableConcepts    = "programming_concepts"
	tableTags        = "tags"
	tableObjectives  = "concept_learning_objectives"
	tablePrereqs     = "concept_prerequisites"
	tableRelated     = "concept_related_concepts"
	tableConceptTags = "concept_tags"
	tableMappings    = "skill_similarity_mappings"
	tableTasks       = "concept_tasks"
	tableSnippets    = "concept_snippets"
)

// Result counts changes per table for logging.
type Result struct {
	Tables map[string]TableResult
}

// TableResult counts the rows inserted, updated and deleted in one table.
type TableResult struct{ Inserted, Updated, Deleted int }

// add records counts for a table.
func (r *Result) add(table string, inserted, updated, deleted int) {
	t := r.Tables[table]
	t.Inserted += inserted
	t.Updated += updated
	t.Deleted += deleted
	r.Tables[table] = t
}

// apply makes the database equal to the plan. It runs the ordered steps of
// the design with q bound to one transaction; the caller commits or rolls
// back. Codes are translated to IDs from the upsert results.
func apply(ctx context.Context, q *db.Queries, p *plan) (Result, error) {
	res := Result{Tables: make(map[string]TableResult)}

	// 1. constructs.
	constructIDs, err := applyConstructs(ctx, q, p, &res)
	if err != nil {
		return res, err
	}

	// 2. concepts, parent_id untouched.
	conceptIDs, insertedConcepts, err := applyConcepts(ctx, q, p, &res)
	if err != nil {
		return res, err
	}

	// 3. parent_id from the code map.
	if err := applyParents(ctx, q, p, conceptIDs, insertedConcepts, &res); err != nil {
		return res, err
	}

	// 4. tags.
	tagIDs, err := applyTags(ctx, q, p, &res)
	if err != nil {
		return res, err
	}

	// 5. objectives, prerequisites, related concepts and concept tags.
	scope := make([]int64, 0, len(p.concepts))
	for _, c := range p.concepts {
		scope = append(scope, conceptIDs[c.code])
	}
	if err := applyObjectives(ctx, q, p, conceptIDs, scope, &res); err != nil {
		return res, err
	}
	if err := applyPrerequisites(ctx, q, p, conceptIDs, scope, &res); err != nil {
		return res, err
	}
	if err := applyRelated(ctx, q, p, conceptIDs, scope, &res); err != nil {
		return res, err
	}
	if err := applyConceptTags(ctx, q, p, conceptIDs, tagIDs, scope, &res); err != nil {
		return res, err
	}

	// 6 and 7. mappings, then delete the stale ones.
	if err := applyMappings(ctx, q, p, conceptIDs, constructIDs, &res); err != nil {
		return res, err
	}

	// 7b. tasks, and removal of the ones that left the catalogue.
	if err := applyTasks(ctx, q, p, conceptIDs, &res); err != nil {
		return res, err
	}
	// 7c. snippets, and removal of the languages that left snippets.json.
	if err := applySnippets(ctx, q, p, conceptIDs, scope, &res); err != nil {
		return res, err
	}
	// 8. remove concepts that left the catalogue (cascades to their rows).
	codes := make([]string, 0, len(p.concepts))
	for _, c := range p.concepts {
		codes = append(codes, c.code)
	}
	if _, err := q.DetachRemovedConcepts(ctx, codes); err != nil {
		return res, fmt.Errorf("detach removed concepts: %w", err)
	}
	n, err := q.DeleteRemovedConcepts(ctx, codes)
	if err != nil {
		return res, fmt.Errorf("delete removed concepts: %w", err)
	}
	res.add(tableConcepts, 0, 0, int(n))

	// 9. unused tags, then removed constructs (mappings no longer reference them).
	n, err = q.DeleteUnusedTags(ctx)
	if err != nil {
		return res, fmt.Errorf("delete unused tags: %w", err)
	}
	res.add(tableTags, 0, 0, int(n))

	constructCodes := make([]string, 0, len(p.constructs))
	for _, c := range p.constructs {
		constructCodes = append(constructCodes, c.code)
	}
	n, err = q.DeleteRemovedConstructs(ctx, constructCodes)
	if err != nil {
		return res, fmt.Errorf("delete removed constructs: %w", err)
	}
	res.add(tableConstructs, 0, 0, int(n))

	return res, nil
}

// batches calls fn with the half-open ranges [lo, hi) covering n rows in
// chunks of batchSize.
func batches(n int, fn func(lo, hi int) error) error {
	for lo := 0; lo < n; lo += batchSize {
		if err := fn(lo, min(lo+batchSize, n)); err != nil {
			return err
		}
	}
	return nil
}

func applyConstructs(ctx context.Context, q *db.Queries, p *plan, res *Result) (map[string]int64, error) {
	ids := make(map[string]int64, len(p.constructs))
	err := batches(len(p.constructs), func(lo, hi int) error {
		rows := p.constructs[lo:hi]
		arg := db.UpsertConstructsParams{
			Codes:        make([]string, 0, len(rows)),
			Languages:    make([]string, 0, len(rows)),
			Names:        make([]string, 0, len(rows)),
			Descriptions: make([]string, 0, len(rows)),
		}
		for _, r := range rows {
			arg.Codes = append(arg.Codes, r.code)
			arg.Languages = append(arg.Languages, r.language)
			arg.Names = append(arg.Names, r.name)
			arg.Descriptions = append(arg.Descriptions, r.description)
		}
		out, err := q.UpsertConstructs(ctx, arg)
		if err != nil {
			return err
		}
		for _, o := range out {
			ids[o.Code] = o.ID
			countChange(res, tableConstructs, o.Inserted, o.Changed)
		}
		return nil
	})
	if err != nil {
		return nil, fmt.Errorf("upsert constructs: %w", err)
	}
	return ids, nil
}

// countChange records one upsert result row. A row that is changed but not
// inserted was updated.
func countChange(res *Result, table string, inserted, changed bool) {
	switch {
	case inserted:
		res.add(table, 1, 0, 0)
	case changed:
		res.add(table, 0, 1, 0)
	}
}

func applyConcepts(ctx context.Context, q *db.Queries, p *plan, res *Result) (ids map[string]int64, inserted map[string]bool, err error) {
	ids = make(map[string]int64, len(p.concepts))
	inserted = make(map[string]bool)
	err = batches(len(p.concepts), func(lo, hi int) error {
		rows := p.concepts[lo:hi]
		arg := db.UpsertConceptsBaseParams{
			Codes:          make([]string, 0, len(rows)),
			Names:          make([]string, 0, len(rows)),
			Slugs:          make([]string, 0, len(rows)),
			Descriptions:   make([]string, 0, len(rows)),
			Levels:         make([]string, 0, len(rows)),
			Categories:     make([]string, 0, len(rows)),
			Catalogues:     make([]string, 0, len(rows)),
			SupportedLists: make([]string, 0, len(rows)),
			LearningOrders: make([]int32, 0, len(rows)),
		}
		for _, r := range rows {
			arg.Codes = append(arg.Codes, r.code)
			arg.Names = append(arg.Names, r.name)
			arg.Slugs = append(arg.Slugs, r.slug)
			arg.Descriptions = append(arg.Descriptions, r.description)
			arg.Levels = append(arg.Levels, r.level)
			arg.Categories = append(arg.Categories, r.category)
			arg.Catalogues = append(arg.Catalogues, r.catalogue)
			// Slugs never contain a comma, so a joined list is unambiguous.
			arg.SupportedLists = append(arg.SupportedLists, strings.Join(supportedOrUniversal(r.supported), ","))
			arg.LearningOrders = append(arg.LearningOrders, int32(r.learningOrder))
		}
		out, err := q.UpsertConceptsBase(ctx, arg)
		if err != nil {
			return err
		}
		for _, o := range out {
			ids[o.Code] = o.ID
			inserted[o.Code] = o.Inserted
			countChange(res, tableConcepts, o.Inserted, o.Changed)
		}
		return nil
	})
	if err != nil {
		return nil, nil, fmt.Errorf("upsert concepts: %w", err)
	}
	return ids, inserted, nil
}

// applyParents sets parent_id for every concept. A concept inserted in this run
// starts with a NULL parent, so setting its parent is part of its insert and is
// not counted as an update.
func applyParents(ctx context.Context, q *db.Queries, p *plan, conceptIDs map[string]int64, inserted map[string]bool, res *Result) error {
	var updated int
	err := batches(len(p.concepts), func(lo, hi int) error {
		rows := p.concepts[lo:hi]
		arg := db.SetConceptParentsParams{
			Ids:       make([]int64, 0, len(rows)),
			ParentIds: make([]int64, 0, len(rows)),
		}
		for _, r := range rows {
			arg.Ids = append(arg.Ids, conceptIDs[r.code])
			var parent int64 // 0 means no parent
			if r.parentCode != nil {
				parent = conceptIDs[*r.parentCode]
				if inserted[r.code] {
					updated-- // changed by this call, but counted as an insert
				}
			}
			arg.ParentIds = append(arg.ParentIds, parent)
		}
		n, err := q.SetConceptParents(ctx, arg)
		updated += int(n)
		return err
	})
	if err != nil {
		return fmt.Errorf("set concept parents: %w", err)
	}
	res.add(tableConcepts, 0, updated, 0)
	return nil
}

func applyTags(ctx context.Context, q *db.Queries, p *plan, res *Result) (map[string]int64, error) {
	ids := make(map[string]int64, len(p.tags))
	err := batches(len(p.tags), func(lo, hi int) error {
		out, err := q.UpsertTags(ctx, p.tags[lo:hi])
		if err != nil {
			return err
		}
		for _, o := range out {
			ids[o.Name] = o.ID
			countChange(res, tableTags, o.Inserted, o.Changed)
		}
		return nil
	})
	if err != nil {
		return nil, fmt.Errorf("upsert tags: %w", err)
	}
	return ids, nil
}

func applyObjectives(ctx context.Context, q *db.Queries, p *plan, conceptIDs map[string]int64, scope []int64, res *Result) error {
	keepIDs := make([]int64, 0, len(p.objectives))
	keepPos := make([]int32, 0, len(p.objectives))
	for _, o := range p.objectives {
		keepIDs = append(keepIDs, conceptIDs[o.conceptCode])
		keepPos = append(keepPos, int32(o.position))
	}
	err := batches(len(p.objectives), func(lo, hi int) error {
		rows := p.objectives[lo:hi]
		texts := make([]string, 0, len(rows))
		for _, r := range rows {
			texts = append(texts, r.text)
		}
		updated, err := q.UpdateObjectives(ctx, db.UpdateObjectivesParams{
			ConceptIds: keepIDs[lo:hi], Positions: keepPos[lo:hi], Objectives: texts,
		})
		if err != nil {
			return err
		}
		inserted, err := q.InsertObjectives(ctx, db.InsertObjectivesParams{
			ConceptIds: keepIDs[lo:hi], Positions: keepPos[lo:hi], Objectives: texts,
		})
		res.add(tableObjectives, int(inserted), int(updated), 0)
		return err
	})
	if err != nil {
		return fmt.Errorf("write objectives: %w", err)
	}
	n, err := q.DeleteStaleObjectives(ctx, db.DeleteStaleObjectivesParams{
		ScopeConceptIds: scope, KeepConceptIds: keepIDs, KeepPositions: keepPos,
	})
	if err != nil {
		return fmt.Errorf("delete stale objectives: %w", err)
	}
	res.add(tableObjectives, 0, 0, int(n))
	return nil
}

// pairIDs translates the concept side of pairs to IDs, and the other side with
// otherID.
func pairIDs(pairs []pairRow, conceptIDs map[string]int64, otherID map[string]int64) (left, right []int64) {
	left = make([]int64, 0, len(pairs))
	right = make([]int64, 0, len(pairs))
	for _, r := range pairs {
		left = append(left, conceptIDs[r.conceptCode])
		right = append(right, otherID[r.otherCode])
	}
	return left, right
}

func applyPrerequisites(ctx context.Context, q *db.Queries, p *plan, conceptIDs map[string]int64, scope []int64, res *Result) error {
	left, right := pairIDs(p.prereqs, conceptIDs, conceptIDs)
	err := batches(len(left), func(lo, hi int) error {
		n, err := q.InsertPrerequisites(ctx, db.InsertPrerequisitesParams{
			ConceptIds: left[lo:hi], PrerequisiteIds: right[lo:hi],
		})
		res.add(tablePrereqs, int(n), 0, 0)
		return err
	})
	if err != nil {
		return fmt.Errorf("insert prerequisites: %w", err)
	}
	n, err := q.DeleteStalePrerequisites(ctx, db.DeleteStalePrerequisitesParams{
		ScopeConceptIds: scope, KeepConceptIds: left, KeepPrerequisiteIds: right,
	})
	if err != nil {
		return fmt.Errorf("delete stale prerequisites: %w", err)
	}
	res.add(tablePrereqs, 0, 0, int(n))
	return nil
}

func applyRelated(ctx context.Context, q *db.Queries, p *plan, conceptIDs map[string]int64, scope []int64, res *Result) error {
	left, right := pairIDs(p.related, conceptIDs, conceptIDs)
	err := batches(len(left), func(lo, hi int) error {
		n, err := q.InsertRelated(ctx, db.InsertRelatedParams{
			ConceptIds: left[lo:hi], RelatedIds: right[lo:hi],
		})
		res.add(tableRelated, int(n), 0, 0)
		return err
	})
	if err != nil {
		return fmt.Errorf("insert related concepts: %w", err)
	}
	n, err := q.DeleteStaleRelated(ctx, db.DeleteStaleRelatedParams{
		ScopeConceptIds: scope, KeepConceptIds: left, KeepRelatedIds: right,
	})
	if err != nil {
		return fmt.Errorf("delete stale related concepts: %w", err)
	}
	res.add(tableRelated, 0, 0, int(n))
	return nil
}

func applyConceptTags(ctx context.Context, q *db.Queries, p *plan, conceptIDs, tagIDs map[string]int64, scope []int64, res *Result) error {
	left, right := pairIDs(p.conceptTag, conceptIDs, tagIDs)
	err := batches(len(left), func(lo, hi int) error {
		n, err := q.InsertConceptTags(ctx, db.InsertConceptTagsParams{
			ConceptIds: left[lo:hi], TagIds: right[lo:hi],
		})
		res.add(tableConceptTags, int(n), 0, 0)
		return err
	})
	if err != nil {
		return fmt.Errorf("insert concept tags: %w", err)
	}
	n, err := q.DeleteStaleConceptTags(ctx, db.DeleteStaleConceptTagsParams{
		ScopeConceptIds: scope, KeepConceptIds: left, KeepTagIds: right,
	})
	if err != nil {
		return fmt.Errorf("delete stale concept tags: %w", err)
	}
	res.add(tableConceptTags, 0, 0, int(n))
	return nil
}

func applyMappings(ctx context.Context, q *db.Queries, p *plan, conceptIDs, constructIDs map[string]int64, res *Result) error {
	kept := make([]int64, 0, len(p.mappings))
	err := batches(len(p.mappings), func(lo, hi int) error {
		rows := p.mappings[lo:hi]
		n := len(rows)
		arg := db.UpsertMappingsParams{
			SkillIds:            make([]int64, 0, n),
			SourceLanguages:     make([]string, 0, n),
			TargetLanguages:     make([]string, 0, n),
			SourceConstructIds:  make([]int64, 0, n),
			TargetConstructIds:  make([]int64, 0, n),
			ScoresPurpose:       make([]float64, 0, n),
			ScoresSyntax:        make([]float64, 0, n),
			ScoresSemantics:     make([]float64, 0, n),
			ScoresBehaviour:     make([]float64, 0, n),
			ScoresMemory:        make([]float64, 0, n),
			ScoresTypeSystem:    make([]float64, 0, n),
			ScoresRuntime:       make([]float64, 0, n),
			OverallSimilarities: make([]float64, 0, n),
			Relationships:       make([]string, 0, n),
			LearningActions:     make([]string, 0, n),
		}
		for _, r := range rows {
			arg.SkillIds = append(arg.SkillIds, conceptIDs[r.conceptCode])
			arg.SourceLanguages = append(arg.SourceLanguages, r.srcLang)
			arg.TargetLanguages = append(arg.TargetLanguages, r.tgtLang)
			arg.SourceConstructIds = append(arg.SourceConstructIds, constructID(constructIDs, r.srcCode))
			arg.TargetConstructIds = append(arg.TargetConstructIds, constructID(constructIDs, r.tgtCode))
			arg.ScoresPurpose = append(arg.ScoresPurpose, r.scores.Purpose)
			arg.ScoresSyntax = append(arg.ScoresSyntax, r.scores.Syntax)
			arg.ScoresSemantics = append(arg.ScoresSemantics, r.scores.Semantics)
			arg.ScoresBehaviour = append(arg.ScoresBehaviour, r.scores.Behaviour)
			arg.ScoresMemory = append(arg.ScoresMemory, r.scores.Memory)
			arg.ScoresTypeSystem = append(arg.ScoresTypeSystem, r.scores.TypeSystem)
			arg.ScoresRuntime = append(arg.ScoresRuntime, r.scores.Runtime)
			arg.OverallSimilarities = append(arg.OverallSimilarities, r.overall)
			arg.Relationships = append(arg.Relationships, r.relationship)
			arg.LearningActions = append(arg.LearningActions, r.action)
		}
		out, err := q.UpsertMappings(ctx, arg)
		if err != nil {
			return err
		}
		for _, o := range out {
			kept = append(kept, o.ID)
			countChange(res, tableMappings, o.Inserted, o.Changed)
		}
		return nil
	})
	if err != nil {
		return fmt.Errorf("upsert mappings: %w", err)
	}
	n, err := q.DeleteStaleMappings(ctx, kept)
	if err != nil {
		return fmt.Errorf("delete stale mappings: %w", err)
	}
	res.add(tableMappings, 0, 0, int(n))
	return nil
}

// constructID returns the ID for a construct code, or 0 (no value) for nil.
func constructID(ids map[string]int64, code *string) int64 {
	if code == nil {
		return 0
	}
	return ids[*code]
}

func applySnippets(ctx context.Context, q *db.Queries, p *plan, conceptIDs map[string]int64, scope []int64, res *Result) error {
	keepIDs := make([]int64, 0, len(p.snippets))
	keepLangs := make([]string, 0, len(p.snippets))
	for _, r := range p.snippets {
		keepIDs = append(keepIDs, conceptIDs[r.conceptCode])
		keepLangs = append(keepLangs, r.language)
	}
	err := batches(len(p.snippets), func(lo, hi int) error {
		rows := p.snippets[lo:hi]
		arg := db.UpsertConceptSnippetsParams{
			ConceptIds:   keepIDs[lo:hi],
			Languages:    keepLangs[lo:hi],
			Codes:        make([]string, 0, len(rows)),
			Descriptions: make([]string, 0, len(rows)),
		}
		for _, r := range rows {
			arg.Codes = append(arg.Codes, r.code)
			arg.Descriptions = append(arg.Descriptions, r.description)
		}
		changed, err := q.UpsertConceptSnippets(ctx, arg)
		if err != nil {
			return err
		}
		for _, c := range changed {
			countChange(res, tableSnippets, c.Inserted, true)
		}
		return nil
	})
	if err != nil {
		return fmt.Errorf("upsert snippets: %w", err)
	}
	n, err := q.DeleteStaleConceptSnippets(ctx, db.DeleteStaleConceptSnippetsParams{
		ScopeConceptIds: scope, KeepConceptIds: keepIDs, KeepLanguages: keepLangs,
	})
	if err != nil {
		return fmt.Errorf("delete stale snippets: %w", err)
	}
	res.add(tableSnippets, 0, 0, int(n))
	return nil
}
