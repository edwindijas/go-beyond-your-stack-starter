package skills_test

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"pgregory.net/rapid"

	"github.com/edwindijas/go-beyond-your-stack/apps/server/features/skills"
	"github.com/edwindijas/go-beyond-your-stack/apps/server/features/skills/internal/fakerepo"
)

type deletePropEnvelope struct {
	Success bool            `json:"success"`
	Data    json.RawMessage `json:"data"`
}

func deletePropDo(t *rapid.T, h http.Handler, method, path string, body []byte) (int, deletePropEnvelope) {
	req := httptest.NewRequest(method, path, bytes.NewReader(body))
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	var env deletePropEnvelope
	if err := json.Unmarshal(rec.Body.Bytes(), &env); err != nil {
		t.Fatalf("%s %s: invalid JSON response %q: %v", method, path, rec.Body.String(), err)
	}
	return rec.Code, env
}

// Feature: skills-routes, Property 9: Delete removes the skill
// **Validates: Requirements 6.1, 6.2**
func TestDeleteRemovesSkill(t *testing.T) {
	rapid.Check(t, func(t *rapid.T) {
		mux := http.NewServeMux()
		skills.RegisterRoutes(fakerepo.New())(mux)

		name := rapid.StringMatching(`[a-zA-Z0-9]([a-zA-Z0-9 ]{0,50}[a-zA-Z0-9])?`).Draw(t, "name")
		body, err := json.Marshal(map[string]any{"name": name})
		if err != nil {
			t.Fatal(err)
		}
		code, created := deletePropDo(t, mux, http.MethodPost, "/api/skills", body)
		if code != http.StatusCreated && code != http.StatusOK {
			t.Fatalf("create: status %d", code)
		}
		var skill struct {
			ID int64 `json:"id"`
		}
		if err := json.Unmarshal(created.Data, &skill); err != nil {
			t.Fatalf("decode created skill: %v", err)
		}
		path := fmt.Sprintf("/api/skills/%d", skill.ID)

		code, del := deletePropDo(t, mux, http.MethodDelete, path, nil)
		if code != http.StatusOK {
			t.Fatalf("delete: status %d, want 200", code)
		}
		if !del.Success {
			t.Fatalf("delete: success = false")
		}
		if string(bytes.TrimSpace(del.Data)) != "null" {
			t.Fatalf("delete: data = %s, want null", del.Data)
		}

		code, _ = deletePropDo(t, mux, http.MethodGet, path, nil)
		if code != http.StatusNotFound {
			t.Fatalf("get after delete: status %d, want 404", code)
		}
	})
}
