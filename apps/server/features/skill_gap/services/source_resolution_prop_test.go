package services

import (
	"context"
	"fmt"
	"reflect"
	"sort"
	"testing"

	"pgregory.net/rapid"

	"github.com/edwindijas/go-beyond-your-stack/apps/server/features/skill_gap/internal/testdb"
	"github.com/edwindijas/go-beyond-your-stack/apps/server/features/skill_gap/repositories"
)

var (
	srpSlugs  = []string{"go", "python", "java", "c++", "c#"}
	srpLevels = []repositories.Level{
		repositories.LevelBasic, repositories.LevelIntermediate, repositories.LevelAdvanced,
	}
)

type srpSkill struct {
	// Parent is the index of an earlier skill, or -1.
	Parent int
	// Slug is empty when the skill has no language slug.
	Slug string
}

type srpUserSkill struct {
	Skill int
	Level repositories.Level
}

func srpGenTree() *rapid.Generator[[]srpSkill] {
	return rapid.Custom(func(t *rapid.T) []srpSkill {
		n := rapid.IntRange(0, 12).Draw(t, "skills")
		out := make([]srpSkill, n)
		for i := range out {
			out[i].Parent = -1
			if i > 0 && rapid.Bool().Draw(t, "hasParent") {
				out[i].Parent = rapid.IntRange(0, i-1).Draw(t, "parent")
			}
			if rapid.Bool().Draw(t, "hasSlug") {
				out[i].Slug = rapid.SampledFrom(srpSlugs).Draw(t, "slug")
			}
		}
		return out
	})
}

func srpGenUserSkills(n int) *rapid.Generator[[]srpUserSkill] {
	if n == 0 {
		return rapid.Just([]srpUserSkill(nil))
	}
	return rapid.Custom(func(t *rapid.T) []srpUserSkill {
		var out []srpUserSkill
		for i := 0; i < n; i++ {
			if rapid.Bool().Draw(t, "owned") {
				out = append(out, srpUserSkill{
					Skill: i,
					Level: rapid.SampledFrom(srpLevels).Draw(t, "level"),
				})
			}
		}
		return out
	})
}

// srpReference computes the expected sources: every slug reachable from a user
// skill or one of its ancestors, with the highest level among the user skills
// reaching it, and the lowest skill id among the slug-bearing skills that
// achieve that level.
func srpReference(skills []srpSkill, ids []int64, owned []srpUserSkill) []repositories.SourceLanguage {
	best := map[string]repositories.SourceLanguage{}
	for _, u := range owned {
		for i := u.Skill; i >= 0; i = skills[i].Parent {
			slug := skills[i].Slug
			if slug == "" {
				continue
			}
			cand := repositories.SourceLanguage{
				Slug: slug, Level: u.Level, SkillID: ids[i], SkillName: fmt.Sprintf("s%d", i),
			}
			cur, ok := best[slug]
			if !ok || cand.Level.Rank() > cur.Level.Rank() ||
				(cand.Level.Rank() == cur.Level.Rank() && cand.SkillID < cur.SkillID) {
				best[slug] = cand
			}
		}
	}
	out := make([]repositories.SourceLanguage, 0, len(best))
	for _, v := range best {
		out = append(out, v)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Slug < out[j].Slug })
	return out
}

// TestProperty_SourceResolution checks Property 2: ListSourceSkills plus
// resolveSources equals a reference closure over the skill tree.
//
// **Validates: Requirements 3.1, 3.2, 3.3, 3.4**
func TestProperty_SourceResolution(t *testing.T) {
	pool := testdb.New(t) // skips without TEST_DATABASE_URL
	ctx := context.Background()

	rapid.Check(t, func(rt *rapid.T) {
		skills := srpGenTree().Draw(rt, "tree")
		owned := srpGenUserSkills(len(skills)).Draw(rt, "userSkills")

		tx, err := pool.Begin(ctx)
		if err != nil {
			rt.Fatalf("begin: %v", err)
		}
		defer func() { _ = tx.Rollback(ctx) }()

		// Allow several skills to share a slug so the id tie-break is exercised.
		// The change is transactional and rolled back with the iteration.
		if _, err := tx.Exec(ctx, `DROP INDEX skills_language_slug_uidx`); err != nil {
			rt.Fatalf("drop slug index: %v", err)
		}

		var userID string
		if err := tx.QueryRow(ctx, `INSERT INTO users (first_name, last_name, email, password_hash)
			VALUES ('A', 'B', gen_random_uuid()::text || '@example.com', 'x') RETURNING id::text`).Scan(&userID); err != nil {
			rt.Fatalf("insert user: %v", err)
		}

		ids := make([]int64, len(skills))
		for i, s := range skills {
			var parent *int64
			if s.Parent >= 0 {
				parent = &ids[s.Parent]
			}
			var slug *string
			if s.Slug != "" {
				slug = &skills[i].Slug
			}
			if err := tx.QueryRow(ctx, `INSERT INTO skills (name, parent_id, language_slug)
				VALUES ($1, $2, $3) RETURNING id`, fmt.Sprintf("s%d", i), parent, slug).Scan(&ids[i]); err != nil {
				rt.Fatalf("insert skill: %v", err)
			}
		}
		for _, u := range owned {
			if _, err := tx.Exec(ctx, `INSERT INTO user_skills (user_id, skill_id, skill_level)
				VALUES ($1::uuid, $2, $3)`, userID, ids[u.Skill], string(u.Level)); err != nil {
				rt.Fatalf("insert user skill: %v", err)
			}
		}

		rows, err := repositories.New(tx).ListSourceSkills(ctx, userID)
		if err != nil {
			rt.Fatalf("ListSourceSkills: %v", err)
		}
		got := resolveSources(rows)
		want := srpReference(skills, ids, owned)
		if len(got) == 0 && len(want) == 0 {
			return
		}
		if !reflect.DeepEqual(got, want) {
			rt.Fatalf("source resolution differs\nrows: %+v\ngot:  %+v\nwant: %+v", rows, got, want)
		}
	})
}
