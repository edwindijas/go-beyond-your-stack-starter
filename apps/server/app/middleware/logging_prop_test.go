package middleware

import (
	"bytes"
	"fmt"
	"log"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"pgregory.net/rapid"
)

// Feature: go-feature-based-backend-init, Property 8: Logging middleware records method, path and resulting status
// Validates: Requirements 7.1
func TestPropLoggingRecordsMethodPathStatus(t *testing.T) {
	rapid.Check(t, func(t *rapid.T) {
		method := rapid.StringMatching(`[A-Z]{1,10}`).Draw(t, "method")
		path := "/" + rapid.StringMatching(`[a-zA-Z0-9_-]{0,12}(/[a-zA-Z0-9_-]{1,12}){0,4}`).Draw(t, "path")
		status := rapid.IntRange(200, 599).Draw(t, "status")

		var buf bytes.Buffer
		origOut, origFlags := log.Writer(), log.Flags()
		log.SetOutput(&buf)
		defer func() {
			log.SetOutput(origOut)
			log.SetFlags(origFlags)
		}()

		inner := http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			w.WriteHeader(status)
		})
		req := httptest.NewRequest(method, path, nil)
		rec := httptest.NewRecorder()
		Logging(inner).ServeHTTP(rec, req)

		want := fmt.Sprintf("%s %s %d ", method, req.URL.Path, status)
		if !strings.Contains(buf.String(), want) {
			t.Fatalf("log output %q does not contain %q", buf.String(), want)
		}
		if rec.Code != status {
			t.Fatalf("status = %d, want %d", rec.Code, status)
		}
	})
}
