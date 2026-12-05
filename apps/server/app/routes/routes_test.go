package routes

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"pgregory.net/rapid"
)

const stubPath = "/api/stub"

// stubRegistrar registers a stand-in route so the router is tested without
// importing any feature package.
func stubRegistrar(mux *http.ServeMux) {
	mux.HandleFunc("GET "+stubPath, func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
	})
}

type envelope struct {
	Success bool   `json:"success"`
	Message string `json:"message"`
	Data    any    `json:"data"`
}

func decode(t testing.TB, rec *httptest.ResponseRecorder) envelope {
	t.Helper()
	var env envelope
	if err := json.NewDecoder(rec.Body).Decode(&env); err != nil {
		t.Fatalf("decode body: %v", err)
	}
	return env
}

// Feature: go-feature-based-backend-init, Property 7: Unregistered paths always yield a 404 envelope
//
// **Validates: Requirements 6.7**
func TestProperty_UnregisteredPathsYield404Envelope(t *testing.T) {
	h := NewRouter(stubRegistrar)
	pathGen := rapid.StringMatching(`/[a-zA-Z0-9_.~-]{1,10}(/[a-zA-Z0-9_.~-]{1,10}){0,3}`).
		Filter(func(p string) bool {
			// Skip dot segments, which ServeMux cleans and redirects.
			for _, seg := range splitSegments(p) {
				if seg == "." || seg == ".." {
					return false
				}
			}
			return p != stubPath
		})

	rapid.Check(t, func(rt *rapid.T) {
		path := pathGen.Draw(rt, "path")
		req := httptest.NewRequest(http.MethodGet, path, nil)
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)

		if rec.Code != http.StatusNotFound {
			rt.Fatalf("path %q: status = %d, want 404", path, rec.Code)
		}
		var env envelope
		if err := json.Unmarshal(rec.Body.Bytes(), &env); err != nil {
			rt.Fatalf("path %q: decode body: %v", path, err)
		}
		if env.Success || env.Message != "Route not found" {
			rt.Fatalf("path %q: envelope = %+v", path, env)
		}
	})
}

func splitSegments(p string) []string {
	var segs []string
	start := 1
	for i := 1; i <= len(p); i++ {
		if i == len(p) || p[i] == '/' {
			segs = append(segs, p[start:i])
			start = i + 1
		}
	}
	return segs
}

// **Validates: Requirements 6.7, 9.3**
func TestRouter_UnknownRouteReturns404Envelope(t *testing.T) {
	h := NewRouter(stubRegistrar)
	req := httptest.NewRequest(http.MethodGet, "/does/not/exist", nil)
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)

	if rec.Code != http.StatusNotFound {
		t.Fatalf("status = %d, want 404", rec.Code)
	}
	if ct := rec.Header().Get("Content-Type"); ct != "application/json; charset=utf-8" {
		t.Errorf("Content-Type = %q", ct)
	}
	env := decode(t, rec)
	if env.Success {
		t.Error("success = true, want false")
	}
	if env.Message != "Route not found" {
		t.Errorf("message = %q, want %q", env.Message, "Route not found")
	}
	if env.Data != nil {
		t.Errorf("data = %v, want null", env.Data)
	}
}

// Registered routes take precedence over the 404 fallback.
func TestRouter_RegisteredRouteIsReachable(t *testing.T) {
	h := NewRouter(stubRegistrar)
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, stubPath, nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", rec.Code)
	}
}
