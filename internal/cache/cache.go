package cache

import (
	"context"
	"time"
)

// Cache defines the interface for cache operations.
// This abstraction allows switching between different cache implementations
// (in-memory, Redis, database, etc.) without changing business logic.
type Cache interface {
	// Set stores a value with an expiration time
	Set(ctx context.Context, key string, value interface{}, expiration time.Duration) error

	// Get retrieves a value by key
	Get(ctx context.Context, key string) (interface{}, error)

	// Delete removes a value by key
	Delete(ctx context.Context, key string) error

	// Exists checks if a key exists
	Exists(ctx context.Context, key string) (bool, error)

	// Close closes the cache connection
	Close() error
}

// Config holds cache configuration.
type Config struct {
	Driver     string // "memory", "redis", "database"
	RedisAddr  string
	RedisPass  string
	RedisDB    int
	DefaultTTL time.Duration
}
