package middleware

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"pgregory.net/rapid"
)

type recoveryPropCustomPanic struct {
	Code int
	Text string
}

// Feature: go-feature-based-backend-init, Property 9: Recovery middleware converts any panic into a 500 envelope
// Validates: Requirements 7.3
func TestPropRecoveryConvertsPanicTo500Envelope(t *testing.T) {
	rapid.Check(t, func(t *rapid.T) {
		// Non-empty text so the logged panic value is searchable in the log output.
		text := rapid.StringMatching(`[a-zA-Z0-9]{1,20}`).Draw(t, "text")
		var panicVal any
		switch rapid.IntRange(0, 3).Draw(t, "kind") {
		case 0:
			panicVal = text
		case 1:
			panicVal = errors.New(text)
		case 2:
			panicVal = rapid.Int().Draw(t, "int")
		default:
			panicVal = recoveryPropCustomPanic{Code: rapid.Int().Draw(t, "code"), Text: text}
		}

		var buf bytes.Buffer
		origOut, origFlags := log.Writer(), log.Flags()
		log.SetOutput(&buf)
		defer func() {
			log.SetOutput(origOut)
			log.SetFlags(origFlags)
		}()

		inner := http.HandlerFunc(func(http.ResponseWriter, *http.Request) {
			panic(panicVal)
		})
		rec := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodGet, "/", nil)

		Recovery(inner).ServeHTTP(rec, req)

		if rec.Code != http.StatusInternalServerError {
			t.Fatalf("status = %d, want 500", rec.Code)
		}
		var env struct {
			Success *bool `json:"success"`
		}
		if err := json.Unmarshal(rec.Body.Bytes(), &env); err != nil {
			t.Fatalf("body %q is not JSON: %v", rec.Body.String(), err)
		}
		if env.Success == nil || *env.Success {
			t.Fatalf("envelope success = %v, want false", env.Success)
		}
		if want := fmt.Sprintf("%v", panicVal); !strings.Contains(buf.String(), want) {
			t.Fatalf("log output %q does not contain panic value %q", buf.String(), want)
		}
	})
}
