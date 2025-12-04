package strategy

import (
	"context"
	"inMemoryCache/domain"
	"time"
)

// EvictionStrategy defines the interface for all eviction policies
type EvictionStrategy interface {
	// OnGet is called when a key is accessed (read)
	OnGet(ctx context.Context, key string)

	// OnSet is called when a key is inserted or updated
	OnSet(ctx context.Context, key string, expiresAt time.Time)

	// OnDelete is called when a key is removed
	OnDelete(ctx context.Context, key string)

	// Victim returns the key that should be evicted next
	// Does NOT remove the key - caller must call OnDelete after actual deletion
	Victim() (key string, ok bool)

	// Len returns the number of tracked keys
	Len() int

	// OnClear resets all tracking state
	OnClear()
}

// StrategyFactory creates eviction strategies based on configuration
type StrategyFactory struct{}

func NewStrategyFactory() *StrategyFactory {
	return &StrategyFactory{}
}

// CreateStrategy creates the appropriate eviction strategy based on config
// Returns LRU as default if policy is unknown (never returns nil)
func (f *StrategyFactory) CreateStrategy(config *domain.CacheConfig) EvictionStrategy {
	switch config.EvictionPolicy {
	case domain.EvictionPolicyLRU:
		return NewLRUEvictionStrategy()
	case domain.EvictionPolicyLFU:
		return NewLFUEvictionStrategy()
	case domain.EvictionPolicyFIFO:
		return NewFIFOEvictionStrategy()
	case domain.EvictionPolicyTTL:
		return NewTTLEvictionStrategy()
	default:
		// Default to LRU to prevent nil pointer panic
		return NewLRUEvictionStrategy()
	}
}
