package domain

import (
	"time"
)

type CacheConfig struct {
	ShardCount      int
	MaxEntries      int
	MaxSize         int
	MaxMemory       int
	DefaultTTL      time.Duration
	CleanupInterval time.Duration
	EvictionPolicy  EvictionPolicy
}

type EvictionPolicy string

const (
	EvictionPolicyLRU  EvictionPolicy = "lru"
	EvictionPolicyLFU  EvictionPolicy = "lfu"
	EvictionPolicyFIFO EvictionPolicy = "fifo"
	EvictionPolicyTTL  EvictionPolicy = "ttl"
)

// Validate checks if the configuration is valid
// It also sets sensible defaults for unset values
func (c *CacheConfig) Validate() error {
	if c.MaxSize <= 0 && c.MaxEntries <= 0 {
		return ErrInvalidConfig
	}

	// Set sensible defaults
	if c.ShardCount <= 0 {
		return ErrInvalidConfig
	}
	if c.MaxEntries <= 0 {
		c.MaxEntries = c.MaxSize
	}
	if c.DefaultTTL <= 0 {
		c.DefaultTTL = 5 * time.Minute
	}
	if c.CleanupInterval <= 0 {
		c.CleanupInterval = 1 * time.Minute
	}
	if c.EvictionPolicy == "" {
		c.EvictionPolicy = EvictionPolicyLRU
	}

	return nil
}

// IsValidEvictionPolicy checks if the eviction policy is valid
func (p EvictionPolicy) IsValid() bool {
	switch p {
	case EvictionPolicyLRU, EvictionPolicyLFU, EvictionPolicyFIFO, EvictionPolicyTTL:
		return true
	default:
		return false
	}
}

// DefaultConfig returns a configuration with sensible defaults
func DefaultConfig() *CacheConfig {
	return &CacheConfig{
		ShardCount:      16,
		MaxEntries:      10000,
		MaxSize:         10000,
		DefaultTTL:      5 * time.Minute,
		CleanupInterval: 1 * time.Minute,
		EvictionPolicy:  EvictionPolicyLRU,
	}
}
