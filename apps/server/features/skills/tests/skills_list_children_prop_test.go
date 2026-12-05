package skills_test

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"slices"
	"testing"

	"pgregory.net/rapid"

	"github.com/edwindijas/go-beyond-your-stack/apps/server/features/skills"
	"github.com/edwindijas/go-beyond-your-stack/apps/server/features/skills/internal/fakerepo"
)

type listChildrenEnvelope struct {
	Success bool `json:"success"`
	Data    []struct {
		ID       int64  `json:"id"`
		ParentID *int64 `json:"parent_id"`
	} `json:"data"`
}

// Feature: skills-routes, Property 6: Listing children returns exactly the direct children
// **Validates: Requirements 4.1, 4.2**
func TestListChildrenReturnsExactlyDirectChildrenProperty(t *testing.T) {
	rapid.Check(t, func(t *rapid.T) {
		repo := fakerepo.New()
		ctx := context.Background()

		parent, err := repo.Create(ctx, "parent", nil)
		if err != nil {
			t.Fatalf("create parent: %v", err)
		}

		nChildren := rapid.IntRange(0, 6).Draw(t, "children")
		var want []int64
		var grandchildCount int
		for i := 0; i < nChildren; i++ {
			child, err := repo.Create(ctx, fmt.Sprintf("child-%d", i), &parent.ID)
			if err != nil {
				t.Fatalf("create child: %v", err)
			}
			want = append(want, child.ID)
			nGrand := rapid.IntRange(0, 3).Draw(t, "grandchildren")
			for j := 0; j < nGrand; j++ {
				if _, err := repo.Create(ctx, fmt.Sprintf("grand-%d-%d", i, j), &child.ID); err != nil {
					t.Fatalf("create grandchild: %v", err)
				}
				grandchildCount++
			}
		}
		// An unrelated root with a child must never appear either.
		other, _ := repo.Create(ctx, "other", nil)
		_, _ = repo.Create(ctx, "other-child", &other.ID)

		mux := http.NewServeMux()
		skills.RegisterRoutes(repo)(mux)

		rec := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodGet, fmt.Sprintf("/api/skills/%d/children", parent.ID), nil)
		mux.ServeHTTP(rec, req)

		if rec.Code != http.StatusOK {
			t.Fatalf("status = %d, body = %s", rec.Code, rec.Body.String())
		}
		var env listChildrenEnvelope
		if err := json.Unmarshal(rec.Body.Bytes(), &env); err != nil {
			t.Fatalf("decode: %v", err)
		}
		if !env.Success {
			t.Fatalf("success = false")
		}
		if env.Data == nil {
			t.Fatalf("data must be an empty array, not null: %s", rec.Body.String())
		}
		var got []int64
		for _, s := range env.Data {
			if s.ParentID == nil || *s.ParentID != parent.ID {
				t.Fatalf("returned non-direct child %+v (grandchildren created: %d)", s, grandchildCount)
			}
			got = append(got, s.ID)
		}
		slices.Sort(got)
		slices.Sort(want)
		if !slices.Equal(got, want) {
			t.Fatalf("children ids = %v, want %v", got, want)
		}
	})
}
