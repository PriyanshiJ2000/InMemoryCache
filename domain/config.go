package domain

import (
	"errors"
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

func (c *CacheConfig) Validate() error {
	if c.ShardCount <= 0 {
		c.ShardCount = 16
	}
	if c.MaxSize <= 0 {
		return errors.New("max size must be greater than 0")
	}
	return nil
}

func DefaultConfig() *CacheConfig {
	return &CacheConfig{
		ShardCount:      16,
		MaxSize:         10000,
		DefaultTTL:      5 * time.Minute,
		CleanupInterval: 1 * time.Minute,
		EvictionPolicy:  EvictionPolicyLRU,
	}
}
