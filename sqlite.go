package main

import (
	"context"
	"database/sql"
	"errors"

	_ "github.com/mattn/go-sqlite3"
)

// SQLiteStore keeps links in a SQLite database.
type SQLiteStore struct {
	db *sql.DB
}

// NewSQLiteStore opens the database at path, creating it if needed.
func NewSQLiteStore(path string) (*SQLiteStore, error) {
	db, err := sql.Open("sqlite3", path)
	if err != nil {
		return nil, err
	}
	if _, err := db.Exec("CREATE TABLE IF NOT EXISTS links (code TEXT PRIMARY KEY, url TEXT NOT NULL)"); err != nil {
		return nil, errors.Join(err, db.Close())
	}
	return &SQLiteStore{db: db}, nil
}

// Put saves a link.
func (s *SQLiteStore) Put(ctx context.Context, code, url string) error {
	_, err := s.db.ExecContext(ctx, "INSERT OR REPLACE INTO links (code, url) VALUES (?, ?)", code, url)
	return err
}

// Get returns the link for a code.
func (s *SQLiteStore) Get(ctx context.Context, code string) (string, error) {
	var url string
	err := s.db.QueryRowContext(ctx, "SELECT url FROM links WHERE code = ?", code).Scan(&url)
	if errors.Is(err, sql.ErrNoRows) {
		return "", ErrNotFound
	}
	return url, err
}

// Close closes the database.
func (s *SQLiteStore) Close() error {
	return s.db.Close()
}
