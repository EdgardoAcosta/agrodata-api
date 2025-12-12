package cache

import (
	"fmt"
	"log"
)

// New creates a cache instance based on the configuration.
// Supports multiple cache drivers with easy extensibility.
func New(cfg Config) (Cache, error) {
	switch cfg.Driver {
	case "memory":
		log.Println("Using in-memory cache (development mode)")
		return NewMemoryCache(), nil

	case "redis":
		log.Printf("Connecting to Redis at %s", cfg.RedisAddr)
		cache, err := NewRedisCache(cfg.RedisAddr, cfg.RedisPass, cfg.RedisDB)
		if err != nil {
			return nil, fmt.Errorf("failed to connect to Redis: %w", err)
		}
		return cache, nil

	default:
		return nil, fmt.Errorf("unsupported cache driver: %s (supported: memory, redis)", cfg.Driver)
	}
}
