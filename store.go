package main

import (
	"context"
	"errors"
	"sync"

	"github.com/redis/go-redis/v9"
)

// ErrNotFound means no link has that code.
var ErrNotFound = errors.New("link not found")

// Store keeps links by their short code.
type Store interface {
	Put(ctx context.Context, code, url string) error
	Get(ctx context.Context, code string) (string, error)
}

// MemoryStore keeps links in memory.
type MemoryStore struct {
	mu    sync.RWMutex
	links map[string]string
}

// NewMemoryStore returns an empty MemoryStore.
func NewMemoryStore() *MemoryStore {
	return &MemoryStore{links: map[string]string{}}
}

// Put saves a link.
func (s *MemoryStore) Put(_ context.Context, code, url string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.links[code] = url
	return nil
}

// Get returns the link for a code.
func (s *MemoryStore) Get(_ context.Context, code string) (string, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	url, ok := s.links[code]
	if !ok {
		return "", ErrNotFound
	}
	return url, nil
}

// RedisStore keeps links in Redis.
type RedisStore struct {
	client *redis.Client
}

// NewRedisStore returns a store on the Redis server at addr.
func NewRedisStore(addr string) *RedisStore {
	return &RedisStore{client: redis.NewClient(&redis.Options{Addr: addr})}
}

// Put saves a link.
func (s *RedisStore) Put(ctx context.Context, code, url string) error {
	return s.client.Set(ctx, "link:"+code, url, 0).Err()
}

// Get returns the link for a code.
func (s *RedisStore) Get(ctx context.Context, code string) (string, error) {
	url, err := s.client.Get(ctx, "link:"+code).Result()
	if errors.Is(err, redis.Nil) {
		return "", ErrNotFound
	}
	return url, err
}
