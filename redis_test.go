//go:build integration

package main

import (
	"errors"
	"os"
	"testing"
)

func TestRedisStore(t *testing.T) {
	addr := os.Getenv("REDIS_ADDR")
	if addr == "" {
		t.Fatal("REDIS_ADDR is not set")
	}
	store := NewRedisStore(addr)
	if err := store.Put(t.Context(), "abc", "https://example.com"); err != nil {
		t.Fatal(err)
	}
	if got, err := store.Get(t.Context(), "abc"); err != nil || got != "https://example.com" {
		t.Fatalf("got %q, %v", got, err)
	}
	if _, err := store.Get(t.Context(), "missing"); !errors.Is(err, ErrNotFound) {
		t.Fatalf("missing code: got %v, want ErrNotFound", err)
	}
}
