package middleware

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strconv"
	"testing"
	"time"

	"pgregory.net/rapid"
)

// fakeClock is a manually advanced clock for limiter tests.
type fakeClock struct{ t time.Time }

func (c *fakeClock) Now() time.Time          { return c.t }
func (c *fakeClock) Advance(d time.Duration) { c.t = c.t.Add(d) }

// Feature: user-auth-and-skills, Property 17: Rate limiter bucket behavior
//
// **Validates: Requirements 15.1, 15.2, 15.3, 15.4**
func TestRateLimiterBucketBehaviorProperty(t *testing.T) {
	rapid.Check(t, func(t *rapid.T) {
		rate := float64(rapid.IntRange(1, 10).Draw(t, "rate"))
		burst := rapid.IntRange(1, 20).Draw(t, "burst")
		extra := rapid.IntRange(1, 20).Draw(t, "extra")
		n := burst + extra
		ipA := "192.0.2." + strconv.Itoa(rapid.IntRange(1, 100).Draw(t, "a"))
		ipB := "198.51.100." + strconv.Itoa(rapid.IntRange(1, 100).Draw(t, "b"))

		clock := &fakeClock{t: time.Unix(1_700_000_000, 0)}
		lim := NewTokenBucketLimiter(rate, burst, time.Hour, clock.Now)

		calls := 0
		handler := RateLimit(lim, ClientIP(false))(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			calls++
			w.WriteHeader(http.StatusOK)
		}))
		do := func(ip string) *httptest.ResponseRecorder {
			req := httptest.NewRequest(http.MethodGet, "/", nil)
			req.RemoteAddr = ip + ":12345"
			rec := httptest.NewRecorder()
			handler.ServeHTTP(rec, req)
			return rec
		}

		// n requests at one instant: exactly min(n, burst) succeed.
		for i := 0; i < n; i++ {
			rec := do(ipA)
			if i < burst {
				if rec.Code != http.StatusOK {
					t.Fatalf("request %d of burst %d: status %d, want 200", i, burst, rec.Code)
				}
				continue
			}
			if rec.Code != http.StatusTooManyRequests {
				t.Fatalf("request %d beyond burst %d: status %d, want 429", i, burst, rec.Code)
			}
			secs, err := strconv.Atoi(rec.Header().Get("Retry-After"))
			if err != nil || secs < 1 {
				t.Fatalf("Retry-After = %q, want positive integer", rec.Header().Get("Retry-After"))
			}
			var env struct {
				Success bool `json:"success"`
			}
			if err := json.Unmarshal(rec.Body.Bytes(), &env); err != nil || env.Success {
				t.Fatalf("body %q is not a failure envelope (err=%v)", rec.Body.String(), err)
			}
		}
		if calls != burst {
			t.Fatalf("next called %d times, want %d", calls, burst)
		}

		// Direct limiter denial reports a positive retry-after.
		if ok, retry := lim.Allow(ipA); ok || retry <= 0 {
			t.Fatalf("Allow after exhaustion = (%v, %v), want (false, >0)", ok, retry)
		}

		// A different address has its own full bucket.
		before := calls
		for i := 0; i < burst; i++ {
			if rec := do(ipB); rec.Code != http.StatusOK {
				t.Fatalf("other IP request %d: status %d, want 200", i, rec.Code)
			}
		}
		if calls != before+burst {
			t.Fatalf("other IP next calls = %d, want %d", calls-before, burst)
		}

		// Waiting the retry-after duration lets one request through.
		_, retry := lim.Allow(ipA)
		clock.Advance(retry + time.Millisecond)
		if ok, _ := lim.Allow(ipA); !ok {
			t.Fatalf("Allow denied after waiting retry-after %v", retry)
		}

		// After a full refill interval the whole burst is available again.
		clock.Advance(time.Duration(float64(burst)/rate*float64(time.Second)) + time.Second)
		for i := 0; i < burst; i++ {
			if rec := do(ipA); rec.Code != http.StatusOK {
				t.Fatalf("after refill request %d: status %d, want 200", i, rec.Code)
			}
		}
		if rec := do(ipA); rec.Code != http.StatusTooManyRequests {
			t.Fatalf("request beyond burst after refill: status %d, want 429", rec.Code)
		}
	})
}
