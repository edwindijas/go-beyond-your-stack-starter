// Package concepts is the root of the programming concepts feature. It exposes
// the feature's repository.
package concepts

import (
	"github.com/edwindijas/go-beyond-your-stack/apps/server/features/concepts/db"
	"github.com/edwindijas/go-beyond-your-stack/apps/server/features/concepts/repositories"
)

// NewRepository returns a ConceptsRepository backed by the given database
// handle. Pass a *pgxpool.Pool to enable ReplaceConcept, which needs to begin
// a transaction.
func NewRepository(db db.DBTX) repositories.ConceptsRepository {
	return repositories.NewConceptsRepository(db)
}
