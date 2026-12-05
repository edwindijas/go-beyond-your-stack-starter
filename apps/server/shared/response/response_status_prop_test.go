package response_test

import (
	"net/http/httptest"
	"testing"

	"pgregory.net/rapid"

	"github.com/edwindijas/go-beyond-your-stack/apps/server/shared/response"
)

// Feature: go-feature-based-backend-init, Property 4: Response_Helper writes the exact status code it is given
//
// **Validates: Requirements 4.3**
func TestPropStatusCodeFidelity(t *testing.T) {
	rapid.Check(t, func(t *rapid.T) {
		code := rapid.IntRange(100, 599).Draw(t, "statusCode")
		success := rapid.Bool().Draw(t, "success")
		message := rapid.String().Draw(t, "message")
		var data any
		if rapid.Bool().Draw(t, "hasData") {
			data = rapid.String().Draw(t, "data")
		}

		rec := httptest.NewRecorder()
		response.Write(rec, code, success, message, data)

		if rec.Code != code {
			t.Fatalf("status code = %d, want %d", rec.Code, code)
		}
	})
}
