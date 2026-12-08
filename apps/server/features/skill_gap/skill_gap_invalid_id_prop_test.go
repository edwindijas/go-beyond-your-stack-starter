package skillgap_test

import (
	"context"
	"net/http"
	"net/url"
	"strconv"
	"testing"

	"pgregory.net/rapid"

	"github.com/edwindijas/go-beyond-your-stack/apps/server/features/skill_gap/repositories"
)

// iidCountingRepo counts every call that reaches the wrapped repository.
type iidCountingRepo struct {
	repositories.Repository
	calls int
}

func (c *iidCountingRepo) GetSkill(ctx context.Context, id int64) (repositories.SkillRef, error) {
	c.calls++
	return c.Repository.GetSkill(ctx, id)
}

func (c *iidCountingRepo) ListSourceSkills(ctx context.Context, userID string) ([]repositories.SourceSkill, error) {
	c.calls++
	return c.Repository.ListSourceSkills(ctx, userID)
}

func (c *iidCountingRepo) ListConceptCandidates(ctx context.Context, in repositories.CandidateInput) ([]repositories.ConceptRow, error) {
	c.calls++
	return c.Repository.ListConceptCandidates(ctx, in)
}

// iidIsPositiveInt reports whether s is accepted as a positive integer id.
func iidIsPositiveInt(s string) bool {
	n, err := strconv.ParseInt(s, 10, 64)
	return err == nil && n > 0
}

// iidInvalidID generates strings that are not positive decimal integers:
// arbitrary text, zero, negatives, decimals, signs and whitespace mixes.
func iidInvalidID() *rapid.Generator[string] {
	return rapid.OneOf(
		rapid.String(),
		rapid.StringMatching(`[ \t+\-.,eE0-9a-zA-Z%&=?#/]{0,12}`),
		rapid.Map(rapid.Int64Range(-1<<62, 0), func(n int64) string { return strconv.FormatInt(n, 10) }),
		rapid.Map(rapid.Int64Range(1, 1<<40), func(n int64) string { return strconv.FormatInt(n, 10) + ".5" }),
	).Filter(func(s string) bool { return !iidIsPositiveInt(s) })
}

// Feature: skill-gap-analysis, Property 1: Invalid target ids are rejected.
//
// **Validates: Requirements 2.4**
func TestPropInvalidTargetIDRejected(t *testing.T) {
	rapid.Check(t, func(t *rapid.T) {
		id := iidInvalidID().Draw(t, "target_skill_id")
		repo := &iidCountingRepo{Repository: newRepo()}

		rec := serve(repo, http.MethodGet, path+"?target_skill_id="+url.QueryEscape(id), "a")

		if rec.Code != http.StatusUnprocessableEntity {
			t.Fatalf("id %q: want 422, got %d: %s", id, rec.Code, rec.Body)
		}
		if repo.calls != 0 {
			t.Fatalf("id %q: repository called %d times", id, repo.calls)
		}
	})
}
