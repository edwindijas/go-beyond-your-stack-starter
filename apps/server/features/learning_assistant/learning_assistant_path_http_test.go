package learningassistant_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	learningassistant "github.com/edwindijas/go-beyond-your-stack/apps/server/features/learning_assistant"
	"github.com/edwindijas/go-beyond-your-stack/apps/server/features/learning_assistant/services"
	"github.com/edwindijas/go-beyond-your-stack/apps/server/internal/llm"
	"github.com/edwindijas/go-beyond-your-stack/apps/server/internal/llm/prompts"
)

type pathSource struct {
	err  error
	seen int64
}

func (p *pathSource) PathContext(_ context.Context, id int64) (services.PathContext, error) {
	p.seen = id
	return services.PathContext{SkillName: "C#", Covered: 1, Total: 1}, p.err
}

func pathRequest(t *testing.T, src *pathSource, g *generator, method, url, body string) *httptest.ResponseRecorder {
	t.Helper()
	lib, err := prompts.Default()
	if err != nil {
		t.Fatal(err)
	}
	mux := http.NewServeMux()
	learningassistant.RegisterRoutes(learningassistant.Deps{Verifier: verifier{}, Tasks: &tasks{}, Paths: src, LLM: g, Prompts: lib})(mux)
	req := httptest.NewRequest(method, url, strings.NewReader(body))
	req.Header.Set("Authorization", "Bearer good")
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	return rec
}

func TestPathChat(t *testing.T) {
	const url = "/api/v1/learning-paths/7/assistant/chat"
	src, g := &pathSource{}, &generator{reply: "Hello"}
	rec := pathRequest(t, src, g, http.MethodPost, url, `{"messages":[]}`)
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), `"Hello"`) || src.seen != 7 {
		t.Fatalf("code %d body %s seen %d", rec.Code, rec.Body, src.seen)
	}
	if !strings.Contains(g.got.System, "Target skill: C#") {
		t.Error("the prompt lacks the server-side path data")
	}
	if rec := pathRequest(t, src, g, http.MethodGet, url, ``); rec.Code != http.StatusMethodNotAllowed {
		t.Errorf("GET = %d", rec.Code)
	}
	if rec := pathRequest(t, src, g, http.MethodPost, "/api/v1/learning-paths/x/assistant/chat", `{}`); rec.Code != http.StatusUnprocessableEntity {
		t.Errorf("bad id = %d", rec.Code)
	}
	if rec := pathRequest(t, &pathSource{err: services.ErrPathNotFound}, g, http.MethodPost, url, `{}`); rec.Code != http.StatusNotFound {
		t.Errorf("unknown = %d", rec.Code)
	}
	if rec := pathRequest(t, src, &generator{err: llm.ErrProvider}, http.MethodPost, url, `{}`); rec.Code != http.StatusBadGateway {
		t.Errorf("llm failure = %d", rec.Code)
	}
}
