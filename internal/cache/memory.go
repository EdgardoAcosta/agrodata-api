package cache

import (
	"context"
	"errors"
	"sync"
	"time"
)

var (
	ErrKeyNotFound = errors.New("key not found")
)

// cacheItem represents an item stored in memory with expiration.
type cacheItem struct {
	value      interface{}
	expiration time.Time
}

// isExpired checks if the item has expired.
func (i *cacheItem) isExpired() bool {
	return time.Now().After(i.expiration)
}

// MemoryCache implements Cache interface using in-memory storage.
// Suitable for development and single-instance deployments.
type MemoryCache struct {
	items map[string]*cacheItem
	mu    sync.RWMutex
	done  chan struct{}
}

// NewMemoryCache creates a new in-memory cache.
func NewMemoryCache() *MemoryCache {
	mc := &MemoryCache{
		items: make(map[string]*cacheItem),
		done:  make(chan struct{}),
	}

	// Start cleanup goroutine
	go mc.cleanup()

	return mc
}

// Set stores a value with expiration.
func (mc *MemoryCache) Set(ctx context.Context, key string, value interface{}, expiration time.Duration) error {
	mc.mu.Lock()
	defer mc.mu.Unlock()

	mc.items[key] = &cacheItem{
		value:      value,
		expiration: time.Now().Add(expiration),
	}

	return nil
}

// Get retrieves a value by key.
func (mc *MemoryCache) Get(ctx context.Context, key string) (interface{}, error) {
	mc.mu.RLock()
	defer mc.mu.RUnlock()

	item, exists := mc.items[key]
	if !exists {
		return nil, ErrKeyNotFound
	}

	if item.isExpired() {
		return nil, ErrKeyNotFound
	}

	return item.value, nil
}

// Delete removes a value by key.
func (mc *MemoryCache) Delete(ctx context.Context, key string) error {
	mc.mu.Lock()
	defer mc.mu.Unlock()

	delete(mc.items, key)
	return nil
}

// Exists checks if a key exists and is not expired.
func (mc *MemoryCache) Exists(ctx context.Context, key string) (bool, error) {
	mc.mu.RLock()
	defer mc.mu.RUnlock()

	item, exists := mc.items[key]
	if !exists {
		return false, nil
	}

	if item.isExpired() {
		return false, nil
	}

	return true, nil
}

// Close stops the cleanup goroutine.
func (mc *MemoryCache) Close() error {
	close(mc.done)
	return nil
}

// cleanup periodically removes expired items.
func (mc *MemoryCache) cleanup() {
	ticker := time.NewTicker(5 * time.Minute)
	defer ticker.Stop()

	for {
		select {
		case <-ticker.C:
			mc.mu.Lock()
			for key, item := range mc.items {
				if item.isExpired() {
					delete(mc.items, key)
				}
			}
			mc.mu.Unlock()
		case <-mc.done:
			return
		}
	}
}
