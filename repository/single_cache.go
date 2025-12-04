// repository/cache.go
package repository

import (
	"context"
	"errors"
	"inMemoryCache/domain"
	"sync"
)

type cacheRepository struct {
	entries map[string]*domain.CacheEntry
	mu      sync.RWMutex
}

func NewCacheRepository() CacheRepository {
	return &cacheRepository{
		entries: make(map[string]*domain.CacheEntry),
	}
}

func (r *cacheRepository) Get(ctx context.Context, key string) (*domain.CacheEntry, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	entry, exists := r.entries[key]
	if !exists {
		return nil, errors.New("key not found")
	}
	return entry, nil
}

func (r *cacheRepository) Set(ctx context.Context, key string, entry *domain.CacheEntry) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.entries[key] = entry
	return nil
}

func (r *cacheRepository) Delete(ctx context.Context, key string) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	delete(r.entries, key)
	return nil
}

func (r *cacheRepository) Has(ctx context.Context, key string) bool {
	r.mu.RLock()
	defer r.mu.RUnlock()
	_, exists := r.entries[key]
	return exists
}

func (r *cacheRepository) Len() int {
	r.mu.RLock()
	defer r.mu.RUnlock()
	return len(r.entries)
}

func (r *cacheRepository) Clear(ctx context.Context) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.entries = make(map[string]*domain.CacheEntry)
	return nil
}
