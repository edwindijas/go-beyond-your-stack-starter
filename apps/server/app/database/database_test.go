package database

import (
	"context"
	"os"
	"strings"
	"testing"
	"time"
)

func TestNewPool_UnreachableHost_ErrorOmitsURL(t *testing.T) {
	const secret = "s3cr3t-pw-xyz"
	// 192.0.2.0/24 (TEST-NET-1) is non-routable; the short context timeout bounds the wait.
	url := "postgres://someuser:" + secret + "@192.0.2.1:5432/somedb?sslmode=disable"

	ctx, cancel := context.WithTimeout(context.Background(), 300*time.Millisecond)
	defer cancel()

	pool, err := NewPool(ctx, url)
	if err == nil {
		pool.Close()
		t.Fatal("expected error for unreachable host, got nil")
	}
	if pool != nil {
		t.Error("expected nil pool on failure")
	}
	msg := err.Error()
	for _, leak := range []string{url, secret, "someuser", "192.0.2.1"} {
		if strings.Contains(msg, leak) {
			t.Errorf("error leaks %q: %s", leak, msg)
		}
	}
}

func TestNewPool_InvalidURL_ErrorOmitsURL(t *testing.T) {
	const secret = "s3cr3t-pw-xyz"
	url := "postgres://user:" + secret + "@host:notaport/db"

	pool, err := NewPool(context.Background(), url)
	if err == nil {
		pool.Close()
		t.Fatal("expected error for invalid URL, got nil")
	}
	if strings.Contains(err.Error(), secret) || strings.Contains(err.Error(), url) {
		t.Errorf("error leaks URL: %s", err)
	}
}

func TestNewPool_Success(t *testing.T) {
	url := os.Getenv("TEST_DATABASE_URL")
	if url == "" {
		url = os.Getenv("DATABASE_URL")
	}
	if url == "" {
		t.Skip("TEST_DATABASE_URL or DATABASE_URL not set; skipping database integration test")
	}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	pool, err := NewPool(ctx, url)
	if err != nil {
		t.Fatalf("NewPool: %v", err)
	}
	defer pool.Close()

	if err := pool.Ping(ctx); err != nil {
		t.Errorf("Ping after NewPool: %v", err)
	}
}
