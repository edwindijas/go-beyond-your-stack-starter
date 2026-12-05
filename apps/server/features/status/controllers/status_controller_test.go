package controllers_test

import (
	"context"
	"net/http/httptest"
	"testing"
	"time"

	"pgregory.net/rapid"

	"github.com/edwindijas/go-beyond-your-stack/apps/server/features/status/controllers"
)

type ctxKey string

// ctxCapturingStub records the context passed to GetStatus.
type ctxCapturingStub struct {
	got context.Context
}

func (s *ctxCapturingStub) GetStatus(ctx context.Context) (string, error) {
	s.got = ctx
	return "ok", nil
}

// Feature: go-feature-based-backend-init, Property 1: Controller forwards the request's context to the service
//
// **Validates: Requirements 3.4**
func TestPropControllerForwardsContext(t *testing.T) {
	rapid.Check(t, func(t *rapid.T) {
		ctx := context.Background()

		nValues := rapid.IntRange(0, 5).Draw(t, "nValues")
		for i := 0; i < nValues; i++ {
			k := ctxKey(rapid.StringMatching(`[a-z]{1,8}`).Draw(t, "key"))
			v := rapid.String().Draw(t, "value")
			ctx = context.WithValue(ctx, k, v)
		}

		if rapid.Bool().Draw(t, "withDeadline") {
			d := time.Duration(rapid.IntRange(1, 3600).Draw(t, "deadlineSec")) * time.Second
			var cancel context.CancelFunc
			ctx, cancel = context.WithTimeout(ctx, d)
			defer cancel()
		}

		if rapid.Bool().Draw(t, "withCancel") {
			var cancel context.CancelFunc
			ctx, cancel = context.WithCancel(ctx)
			defer cancel()
		}

		stub := &ctxCapturingStub{}
		ctrl := controllers.NewStatusController(stub)

		req := httptest.NewRequest("GET", "/api/status", nil).WithContext(ctx)
		ctrl.GetStatus(httptest.NewRecorder(), req)

		if stub.got != req.Context() {
			t.Fatalf("service received a different context than r.Context()")
		}
	})
}
