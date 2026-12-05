package middleware

import (
	"net/http"
	"net/http/httptest"
	"reflect"
	"strconv"
	"testing"

	"pgregory.net/rapid"
)

// chainPropMarker returns a middleware that appends id to trace before calling next.
func chainPropMarker(id string, trace *[]string) Middleware {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			*trace = append(*trace, id)
			next.ServeHTTP(w, r)
		})
	}
}

// Feature: go-feature-based-backend-init, Property 10: Chain invokes middleware in the supplied order
// Validates: Requirements 7.4
func TestPropChainInvokesMiddlewareInSuppliedOrder(t *testing.T) {
	rapid.Check(t, func(t *rapid.T) {
		n := rapid.IntRange(0, 20).Draw(t, "n")

		var trace []string
		want := make([]string, n)
		mws := make([]Middleware, n)
		for i := 0; i < n; i++ {
			want[i] = "m" + strconv.Itoa(i)
			mws[i] = chainPropMarker(want[i], &trace)
		}

		h := Chain(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusOK)
		}), mws...)
		h.ServeHTTP(httptest.NewRecorder(), httptest.NewRequest(http.MethodGet, "/", nil))

		if len(want) == 0 && len(trace) == 0 {
			return
		}
		if !reflect.DeepEqual(trace, want) {
			t.Fatalf("trace = %v, want %v", trace, want)
		}
	})
}
