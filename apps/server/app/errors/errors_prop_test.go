package apperrors

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"pgregory.net/rapid"
)

type envelope struct {
	Success bool   `json:"success"`
	Message string `json:"message"`
	Data    any    `json:"data"`
}

func decode(t *rapid.T, rec *httptest.ResponseRecorder) envelope {
	var env envelope
	if err := json.Unmarshal(rec.Body.Bytes(), &env); err != nil {
		t.Fatalf("body is not a valid envelope: %v", err)
	}
	return env
}

// customErr is a non-AppError error type used to generate arbitrary errors.
type customErr struct{ msg string }

func (e *customErr) Error() string { return e.msg }

// Feature: go-feature-based-backend-init, Property 11: WriteError maps errors by type
// **Validates: Requirements 7.6, 7.7, 7.8, 3.6**
func TestPropWriteErrorMapsErrorsByType(t *testing.T) {
	t.Run("AppError uses its status and message", rapid.MakeCheck(func(t *rapid.T) {
		code := rapid.IntRange(200, 599).Draw(t, "code")
		msg := rapid.String().Draw(t, "message")
		var cause error
		if rapid.Bool().Draw(t, "hasCause") {
			cause = errors.New(rapid.String().Draw(t, "cause"))
		}
		var err error = New(code, msg, cause)
		if rapid.Bool().Draw(t, "wrapped") {
			err = fmt.Errorf("wrapped: %w", err)
		}

		rec := httptest.NewRecorder()
		WriteError(rec, err)

		if rec.Code != code {
			t.Fatalf("status = %d, want %d", rec.Code, code)
		}
		env := decode(t, rec)
		if env.Success {
			t.Fatalf("success = true, want false")
		}
		if env.Message != msg {
			t.Fatalf("message = %q, want %q", env.Message, msg)
		}
	}))

	t.Run("other errors map to 500 Internal server error", rapid.MakeCheck(func(t *rapid.T) {
		text := rapid.String().Draw(t, "errText")
		var err error
		switch rapid.IntRange(0, 2).Draw(t, "kind") {
		case 0:
			err = errors.New(text)
		case 1:
			err = &customErr{msg: text}
		default:
			err = fmt.Errorf("wrapped: %w", &customErr{msg: text})
		}

		rec := httptest.NewRecorder()
		WriteError(rec, err)

		if rec.Code != http.StatusInternalServerError {
			t.Fatalf("status = %d, want 500", rec.Code)
		}
		env := decode(t, rec)
		if env.Success {
			t.Fatalf("success = true, want false")
		}
		if env.Message != "Internal server error" {
			t.Fatalf("message = %q, want %q", env.Message, "Internal server error")
		}
	}))
}
