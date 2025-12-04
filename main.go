// main.go
package main

import (
	"context"
	"fmt"
	"inMemoryCache/domain"
	"inMemoryCache/repository"
	"inMemoryCache/service"
	"inMemoryCache/strategy"
	"sync"
	"time"
)

func main() {
	fmt.Println("========================================")
	fmt.Println("   In-Memory Cache Demo")
	fmt.Println("========================================")

	// Demo 1: Basic Operations with LRU
	fmt.Println("\n📦 Demo 1: Basic Operations (LRU)")
	fmt.Println("----------------------------------------")
	demoBasicOperations()

	// Demo 2: TTL Expiration
	fmt.Println("\n⏰ Demo 2: TTL Expiration")
	fmt.Println("----------------------------------------")
	demoTTLExpiration()

	// Demo 3: Eviction when cache is full
	fmt.Println("\n🗑️  Demo 3: LRU Eviction")
	fmt.Println("----------------------------------------")
	demoEviction()

	// Demo 4: LFU Eviction
	fmt.Println("\n📊 Demo 4: LFU Eviction")
	fmt.Println("----------------------------------------")
	demoLFUEviction()

	// Demo 5: FIFO Eviction
	fmt.Println("\n📋 Demo 5: FIFO Eviction")
	fmt.Println("----------------------------------------")
	demoFIFOEviction()

	// Demo 6: Concurrent Access
	fmt.Println("\n🚀 Demo 6: Concurrent Access (Sharding)")
	fmt.Println("----------------------------------------")
	demoConcurrentAccess()

	fmt.Println("\n========================================")
	fmt.Println("   All demos completed!")
	fmt.Println("========================================")
}

// createCache is a helper to create cache with given config
func createCache(config *domain.CacheConfig) service.CacheService {
	repo := repository.NewShardedCacheRepository(config.ShardCount)
	strat := strategy.NewStrategyFactory().CreateStrategy(config)
	return service.NewCacheService(config, repo, strat)
}

func demoBasicOperations() {
	config := &domain.CacheConfig{
		ShardCount:     16,
		MaxEntries:     100,
		MaxSize:        10000,
		DefaultTTL:     5 * time.Minute,
		EvictionPolicy: domain.EvictionPolicyLRU,
	}
	cache := createCache(config)
	ctx := context.Background()

	// Set and Get
	cache.Set(ctx, "user:1", "Alice")
	cache.Set(ctx, "user:2", "Bob")
	cache.Set(ctx, "user:3", "Charlie")

	val, err := cache.Get(ctx, "user:1")
	if err != nil {
		fmt.Printf("❌ Error: %v\n", err)
	} else {
		fmt.Printf("✅ Get user:1 = %v\n", val)
	}

	fmt.Printf("📊 Cache size: %d\n", cache.Len())

	// Delete
	cache.Delete(ctx, "user:2")
	fmt.Println("🗑️  Deleted user:2")

	_, err = cache.Get(ctx, "user:2")
	if err != nil {
		fmt.Printf("✅ user:2 not found (expected): %v\n", err)
	}

	fmt.Printf("📊 Cache size after delete: %d\n", cache.Len())

	// Clear
	cache.Clear(ctx)
	fmt.Printf("🧹 Cache cleared. Size: %d\n", cache.Len())
}

func demoTTLExpiration() {
	config := &domain.CacheConfig{
		ShardCount:     4,
		MaxEntries:     100,
		MaxSize:        1000,
		DefaultTTL:     5 * time.Minute,
		EvictionPolicy: domain.EvictionPolicyLRU,
	}
	cache := createCache(config)
	ctx := context.Background()

	// Set with short TTL
	cache.SetWithTTL(ctx, "session:abc", "token_12345", 2*time.Second)
	fmt.Println("✅ Set session:abc with 2s TTL")

	// Immediate get should work
	val, err := cache.Get(ctx, "session:abc")
	if err != nil {
		fmt.Printf("❌ Error: %v\n", err)
	} else {
		fmt.Printf("✅ Immediate Get: %v\n", val)
	}

	// Wait for expiration
	fmt.Println("⏳ Waiting 2.5 seconds for TTL expiration...")
	time.Sleep(2500 * time.Millisecond)

	// Get after expiration - this depends on your Get implementation
	// If it checks expiration, it will return error
	val, err = cache.Get(ctx, "session:abc")
	if err != nil {
		fmt.Printf("✅ After TTL: key expired or not found (expected)\n")
	} else {
		// Entry might still exist but be expired
		fmt.Printf("⚠️  Entry still accessible: %v (cleanup pending)\n", val)
	}
}

func demoEviction() {
	// Small cache to trigger eviction
	config := &domain.CacheConfig{
		ShardCount:     1, // Single shard for predictable eviction
		MaxEntries:     3, // Only 3 entries allowed
		MaxSize:        100,
		DefaultTTL:     5 * time.Minute,
		EvictionPolicy: domain.EvictionPolicyLRU,
	}
	cache := createCache(config)
	ctx := context.Background()

	// Add 3 entries (fills cache)
	cache.Set(ctx, "key1", "value1")
	cache.Set(ctx, "key2", "value2")
	cache.Set(ctx, "key3", "value3")
	fmt.Printf("✅ Added 3 keys. Cache size: %d\n", cache.Len())

	// Access key1 to make it recently used
	cache.Get(ctx, "key1")
	fmt.Println("👆 Accessed key1 (now most recently used)")

	// Add 4th entry - should evict key2 (least recently used)
	cache.Set(ctx, "key4", "value4")
	fmt.Println("✅ Added key4 (should trigger eviction)")
	fmt.Printf("📊 Cache size: %d\n", cache.Len())

	// Check which key was evicted
	keys := []string{"key1", "key2", "key3", "key4"}
	for _, k := range keys {
		_, err := cache.Get(ctx, k)
		if err != nil {
			fmt.Printf("🗑️  %s was evicted (LRU)\n", k)
		} else {
			fmt.Printf("✅ %s still exists\n", k)
		}
	}
}

func demoLFUEviction() {
	config := &domain.CacheConfig{
		ShardCount:     1,
		MaxEntries:     3,
		MaxSize:        100,
		DefaultTTL:     5 * time.Minute,
		EvictionPolicy: domain.EvictionPolicyLFU,
	}
	cache := createCache(config)
	ctx := context.Background()

	// Add 3 entries
	cache.Set(ctx, "popular", "value1")
	cache.Set(ctx, "medium", "value2")
	cache.Set(ctx, "rare", "value3")
	fmt.Println("✅ Added: popular, medium, rare")

	// Access 'popular' many times
	for i := 0; i < 5; i++ {
		cache.Get(ctx, "popular")
	}
	fmt.Println("👆 Accessed 'popular' 5 times")

	// Access 'medium' a few times
	for i := 0; i < 2; i++ {
		cache.Get(ctx, "medium")
	}
	fmt.Println("👆 Accessed 'medium' 2 times")

	// 'rare' accessed only once (on Set)
	fmt.Println("👆 'rare' accessed 1 time (Set only)")

	// Add new entry - should evict 'rare' (least frequently used)
	cache.Set(ctx, "newkey", "newvalue")
	fmt.Println("✅ Added 'newkey' (should trigger eviction)")

	// Check which key was evicted
	keys := []string{"popular", "medium", "rare", "newkey"}
	for _, k := range keys {
		_, err := cache.Get(ctx, k)
		if err != nil {
			fmt.Printf("🗑️  '%s' was evicted (LFU)\n", k)
		} else {
			fmt.Printf("✅ '%s' still exists\n", k)
		}
	}
}

func demoFIFOEviction() {
	config := &domain.CacheConfig{
		ShardCount:     1,
		MaxEntries:     3,
		MaxSize:        100,
		DefaultTTL:     5 * time.Minute,
		EvictionPolicy: domain.EvictionPolicyFIFO,
	}
	cache := createCache(config)
	ctx := context.Background()

	// Add 3 entries in order
	cache.Set(ctx, "first", "value1")
	cache.Set(ctx, "second", "value2")
	cache.Set(ctx, "third", "value3")
	fmt.Println("✅ Added in order: first, second, third")

	// Access 'first' many times (should NOT affect FIFO order)
	for i := 0; i < 10; i++ {
		cache.Get(ctx, "first")
	}
	fmt.Println("👆 Accessed 'first' 10 times (should NOT matter for FIFO)")

	// Add new entry - should evict 'first' (first in)
	cache.Set(ctx, "fourth", "value4")
	fmt.Println("✅ Added 'fourth' (should trigger eviction)")

	// Check which key was evicted
	keys := []string{"first", "second", "third", "fourth"}
	for _, k := range keys {
		_, err := cache.Get(ctx, k)
		if err != nil {
			fmt.Printf("🗑️  '%s' was evicted (FIFO - first in)\n", k)
		} else {
			fmt.Printf("✅ '%s' still exists\n", k)
		}
	}
}

func demoConcurrentAccess() {
	config := &domain.CacheConfig{
		ShardCount:     16, // 16 shards for parallel access
		MaxEntries:     10000,
		MaxSize:        100000,
		DefaultTTL:     5 * time.Minute,
		EvictionPolicy: domain.EvictionPolicyLRU,
	}
	cache := createCache(config)
	ctx := context.Background()

	var wg sync.WaitGroup
	numGoroutines := 100
	opsPerGoroutine := 1000

	start := time.Now()

	// Launch concurrent writers
	for i := 0; i < numGoroutines; i++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			for j := 0; j < opsPerGoroutine; j++ {
				key := fmt.Sprintf("key:%d:%d", id, j%100)
				cache.Set(ctx, key, fmt.Sprintf("value:%d", j))
			}
		}(i)
	}

	// Launch concurrent readers
	for i := 0; i < numGoroutines; i++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			for j := 0; j < opsPerGoroutine; j++ {
				key := fmt.Sprintf("key:%d:%d", id, j%100)
				cache.Get(ctx, key)
			}
		}(i)
	}

	wg.Wait()
	elapsed := time.Since(start)

	totalOps := numGoroutines * opsPerGoroutine * 2 // writes + reads
	opsPerSec := float64(totalOps) / elapsed.Seconds()

	fmt.Printf("✅ Completed %d operations\n", totalOps)
	fmt.Printf("⏱️  Time: %v\n", elapsed)
	fmt.Printf("🚀 Throughput: %.0f ops/sec\n", opsPerSec)
	fmt.Printf("📊 Final cache size: %d\n", cache.Len())
}
