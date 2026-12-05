package response

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"reflect"
	"testing"

	"pgregory.net/rapid"
)

// rtJSONValue draws an arbitrary JSON-serialisable value of bounded depth.
// Numbers are float64 so they match what encoding/json decodes into `any`.
func rtJSONValue(depth int) *rapid.Generator[any] {
	scalars := []*rapid.Generator[any]{
		rapid.Just[any](nil),
		rapid.Map(rapid.Bool(), func(b bool) any { return b }),
		rapid.Map(rapid.String(), func(s string) any { return s }),
		rapid.Map(rapid.Float64Range(-1e9, 1e9), func(f float64) any { return f }),
	}
	if depth <= 0 {
		return rapid.OneOf(scalars...)
	}
	inner := rtJSONValue(depth - 1)
	arr := rapid.Map(rapid.SliceOfN(inner, 0, 4), func(s []any) any {
		if s == nil {
			s = []any{}
		}
		return s
	})
	obj := rapid.Map(rapid.MapOfN(rapid.String(), inner, 0, 4), func(m map[string]any) any { return m })
	return rapid.OneOf(append(scalars, arr, obj)...)
}

// Feature: go-feature-based-backend-init, Property 5: Envelope encode/decode round-trip
// **Validates: Requirements 4.1, 4.6**
func TestProp_EnvelopeRoundTrip(t *testing.T) {
	rapid.Check(t, func(t *rapid.T) {
		success := rapid.Bool().Draw(t, "success")
		message := rapid.String().Draw(t, "message")
		data := rtJSONValue(3).Draw(t, "data")

		rec := httptest.NewRecorder()
		Write(rec, http.StatusOK, success, message, data)

		var got Envelope
		if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
			t.Fatalf("decode failed: %v (body %q)", err, rec.Body.String())
		}
		if got.Success != success {
			t.Fatalf("success: got %v want %v", got.Success, success)
		}
		if got.Message != message {
			t.Fatalf("message: got %q want %q", got.Message, message)
		}
		if !reflect.DeepEqual(got.Data, data) {
			t.Fatalf("data: got %#v want %#v", got.Data, data)
		}
	})
}
