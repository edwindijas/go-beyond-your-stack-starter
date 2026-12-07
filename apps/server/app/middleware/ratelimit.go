package middleware

import (
	"math"
	"net"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/edwindijas/go-beyond-your-stack/apps/server/shared/response"
)

// evictThreshold is the bucket count above which Allow scans for idle buckets.
const evictThreshold = 1024

// Limiter decides whether a request identified by key may proceed. When ok is
// false, retryAfter is how long the caller should wait before trying again.
type Limiter interface {
	Allow(key string) (ok bool, retryAfter time.Duration)
}

// RateLimit rejects requests with 429 and a Retry-After header (whole seconds,
// rounded up) when the limiter denies the key returned by clientIP. The next
// handler is not called for rejected requests.
func RateLimit(l Limiter, clientIP func(*http.Request) string) Middleware {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			ok, retryAfter := l.Allow(clientIP(r))
			if !ok {
				secs := int(math.Ceil(retryAfter.Seconds()))
				if secs < 1 {
					secs = 1
				}
				w.Header().Set("Retry-After", strconv.Itoa(secs))
				response.Write(w, http.StatusTooManyRequests, false, "Too many requests", nil)
				return
			}
			next.ServeHTTP(w, r)
		})
	}
}

// ClientIP returns a function that extracts the client IP from a request. It
// uses the connection's remote address. Only when trustProxy is true does it
// consult X-Forwarded-For, using the last entry (the one appended by the
// trusted proxy); an empty or invalid header falls back to the remote address.
func ClientIP(trustProxy bool) func(*http.Request) string {
	return func(r *http.Request) string {
		if trustProxy {
			if xff := r.Header.Get("X-Forwarded-For"); xff != "" {
				parts := strings.Split(xff, ",")
				last := strings.TrimSpace(parts[len(parts)-1])
				if ip := net.ParseIP(last); ip != nil {
					return ip.String()
				}
			}
		}
		host, _, err := net.SplitHostPort(r.RemoteAddr)
		if err != nil {
			return r.RemoteAddr
		}
		return host
	}
}

type bucket struct {
	tokens float64
	last   time.Time
}

// TokenBucketLimiter is an in-memory, per-key token bucket limiter. It is safe
// for concurrent use.
type TokenBucketLimiter struct {
	rate    float64 // tokens added per second
	burst   float64
	idleTTL time.Duration
	now     func() time.Time

	mu      sync.Mutex
	buckets map[string]*bucket
}

// NewTokenBucketLimiter creates a limiter that refills rate tokens per second
// up to burst. Buckets untouched for idleTTL are evicted lazily by Allow once
// the map grows past a threshold. A nil now uses time.Now.
func NewTokenBucketLimiter(rate float64, burst int, idleTTL time.Duration, now func() time.Time) *TokenBucketLimiter {
	if now == nil {
		now = time.Now
	}
	return &TokenBucketLimiter{
		rate:    rate,
		burst:   float64(burst),
		idleTTL: idleTTL,
		now:     now,
		buckets: make(map[string]*bucket),
	}
}

// Allow consumes one token for key. If none is available it returns false and
// the time until one token will be available.
func (l *TokenBucketLimiter) Allow(key string) (bool, time.Duration) {
	l.mu.Lock()
	defer l.mu.Unlock()

	now := l.now()
	if len(l.buckets) > evictThreshold {
		l.evictIdle(now)
	}

	b, ok := l.buckets[key]
	if !ok {
		b = &bucket{tokens: l.burst, last: now}
		l.buckets[key] = b
	} else if elapsed := now.Sub(b.last); elapsed > 0 {
		b.tokens = math.Min(l.burst, b.tokens+elapsed.Seconds()*l.rate)
		b.last = now
	}

	if b.tokens >= 1 {
		b.tokens--
		return true, 0
	}
	if l.rate <= 0 {
		return false, l.idleTTL
	}
	wait := time.Duration((1 - b.tokens) / l.rate * float64(time.Second))
	return false, wait
}

// evictIdle removes buckets not touched for idleTTL. Callers hold l.mu.
func (l *TokenBucketLimiter) evictIdle(now time.Time) {
	for k, b := range l.buckets {
		if now.Sub(b.last) >= l.idleTTL {
			delete(l.buckets, k)
		}
	}
}
