package repository

import (
	"context"
	"hash/fnv"
	"inMemoryCache/domain"
	"sync"
)

// shardedCacheRepository implements CacheRepository with sharding for better concurrency
// Each shard has its own mutex, reducing lock contention
type shardedCacheRepository struct {
	shardCount uint32
	shardMask  uint32   // For fast modulo when shardCount is power of 2
	shards     []*shard // Using slice for O(1) access (faster than map)
}

// NewShardedCacheRepository creates a new sharded cache repository
func NewShardedCacheRepository(shardCount int) *shardedCacheRepository {
	if shardCount <= 0 {
		shardCount = 16
	}

	// Round up to power of 2 for fast modulo using bitwise AND
	count := nextPowerOf2(uint32(shardCount))

	shards := make([]*shard, count)
	for i := uint32(0); i < count; i++ {
		shards[i] = newShard()
	}

	return &shardedCacheRepository{
		shardCount: count,
		shardMask:  count - 1, // For fast modulo: hash & mask
		shards:     shards,
	}
}

// nextPowerOf2 returns the next power of 2 >= n
func nextPowerOf2(n uint32) uint32 {
	if n == 0 {
		return 1
	}
	n--
	n |= n >> 1
	n |= n >> 2
	n |= n >> 4
	n |= n >> 8
	n |= n >> 16
	return n + 1
}

// getShard returns the shard for a given key using FNV-1a hash
func (r *shardedCacheRepository) getShard(key string) *shard {
	h := fnv.New32a()
	h.Write([]byte(key))
	// Fast modulo using bitwise AND (works when shardCount is power of 2)
	return r.shards[h.Sum32()&r.shardMask]
}

func (r *shardedCacheRepository) Get(ctx context.Context, key string) (*domain.CacheEntry, error) {
	return r.getShard(key).Get(ctx, key)
}

func (r *shardedCacheRepository) Set(ctx context.Context, key string, entry *domain.CacheEntry) error {
	return r.getShard(key).Set(ctx, key, entry)
}

func (r *shardedCacheRepository) Delete(ctx context.Context, key string) error {
	return r.getShard(key).Delete(ctx, key)
}

func (r *shardedCacheRepository) Has(ctx context.Context, key string) bool {
	return r.getShard(key).Has(ctx, key)
}

func (r *shardedCacheRepository) Len() int {
	total := 0
	for _, shard := range r.shards {
		total += shard.Len()
	}
	return total
}

func (r *shardedCacheRepository) Clear(ctx context.Context) error {
	for _, shard := range r.shards {
		shard.Clear(ctx)
	}
	return nil
}

// shard represents a single partition of the cache
type shard struct {
	entries map[string]*domain.CacheEntry
	mu      sync.RWMutex
}

func newShard() *shard {
	return &shard{
		entries: make(map[string]*domain.CacheEntry),
	}
}

func (s *shard) Get(ctx context.Context, key string) (*domain.CacheEntry, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	entry, exists := s.entries[key]
	if !exists {
		return nil, domain.ErrKeyNotFound
	}
	return entry, nil
}

func (s *shard) Set(ctx context.Context, key string, entry *domain.CacheEntry) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.entries[key] = entry
	return nil
}

func (s *shard) Delete(ctx context.Context, key string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	delete(s.entries, key)
	return nil
}

func (s *shard) Has(ctx context.Context, key string) bool {
	s.mu.RLock()
	defer s.mu.RUnlock()
	_, exists := s.entries[key]
	return exists
}

func (s *shard) Len() int {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return len(s.entries)
}

func (s *shard) Clear(ctx context.Context) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.entries = make(map[string]*domain.CacheEntry)
	return nil
}
