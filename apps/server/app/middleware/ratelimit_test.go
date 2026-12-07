package middleware

import (
	"net/http"
	"net/http/httptest"
	"strconv"
	"testing"
	"time"
)

// Validates: Requirements 15.5
func TestTokenBucketLimiter_EvictsIdleBucketsPastThreshold(t *testing.T) {
	now := time.Unix(1_700_000_000, 0)
	l := NewTokenBucketLimiter(1, 1, time.Minute, func() time.Time { return now })

	for i := 0; i < evictThreshold+1; i++ {
		l.Allow("old-" + strconv.Itoa(i))
	}
	if got := len(l.buckets); got != evictThreshold+1 {
		t.Fatalf("buckets = %d, want %d", got, evictThreshold+1)
	}

	// Past idleTTL, the next Allow evicts all idle buckets and adds one.
	now = now.Add(2 * time.Minute)
	l.Allow("fresh")
	if got := len(l.buckets); got != 1 {
		t.Fatalf("buckets after eviction = %d, want 1", got)
	}
}

// Validates: Requirements 15.5
func TestTokenBucketLimiter_NoEvictionAtOrBelowThreshold(t *testing.T) {
	now := time.Unix(1_700_000_000, 0)
	l := NewTokenBucketLimiter(1, 1, time.Minute, func() time.Time { return now })

	for i := 0; i < evictThreshold; i++ {
		l.Allow("old-" + strconv.Itoa(i))
	}
	now = now.Add(2 * time.Minute)
	l.Allow("fresh")
	if got := len(l.buckets); got != evictThreshold+1 {
		t.Fatalf("buckets = %d, want %d (lazy eviction only past threshold)", got, evictThreshold+1)
	}
}

// Validates: Requirements 15.5
func TestTokenBucketLimiter_KeepsRecentBucketsDuringEviction(t *testing.T) {
	now := time.Unix(1_700_000_000, 0)
	l := NewTokenBucketLimiter(1, 1, time.Minute, func() time.Time { return now })

	for i := 0; i < evictThreshold; i++ {
		l.Allow("old-" + strconv.Itoa(i))
	}
	now = now.Add(2 * time.Minute)
	l.Allow("recent") // 1025th bucket, not idle
	now = now.Add(10 * time.Second)
	l.Allow("trigger") // map > threshold: evicts the old ones only

	if _, ok := l.buckets["recent"]; !ok {
		t.Fatal("recent bucket was evicted")
	}
	if _, ok := l.buckets["old-0"]; ok {
		t.Fatal("idle bucket was not evicted")
	}
}

// Validates: Requirements 15.6
func TestClientIP(t *testing.T) {
	tests := []struct {
		name  string
		trust bool
		xff   string
		want  string
	}{
		{"default ignores XFF", false, "9.9.9.9", "1.2.3.4"},
		{"trusted uses XFF", true, "9.9.9.9", "9.9.9.9"},
		{"trusted uses last entry", true, "6.6.6.6, 9.9.9.9", "9.9.9.9"},
		{"trusted empty header falls back", true, "", "1.2.3.4"},
		{"trusted invalid header falls back", true, "not-an-ip", "1.2.3.4"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			r := httptest.NewRequest(http.MethodGet, "/", nil)
			r.RemoteAddr = "1.2.3.4:5678"
			if tc.xff != "" {
				r.Header.Set("X-Forwarded-For", tc.xff)
			}
			if got := ClientIP(tc.trust)(r); got != tc.want {
				t.Fatalf("ClientIP = %q, want %q", got, tc.want)
			}
		})
	}
}
