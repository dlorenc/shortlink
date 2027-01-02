package main

import (
	"errors"
	"path/filepath"
	"testing"
)

func TestSQLiteStore(t *testing.T) {
	store, err := NewSQLiteStore(filepath.Join(t.TempDir(), "links.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = store.Close() }()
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
