package strategy

import (
	"context"
	"inMemoryCache/domain"
	"time"
)

type EvictionStrategy interface {
	OnGet(ctx context.Context, key string)
	OnSet(ctx context.Context, key string, expiresAt time.Time)
	OnDelete(ctx context.Context, key string)
	Victim() (key string, ok bool)
	Len() int
	OnClear()
}

type StrategyFactory struct {
}

func NewStrategyFactory() *StrategyFactory {
	return &StrategyFactory{}
}

func (f *StrategyFactory) CreateStrategy(config *domain.CacheConfig) EvictionStrategy {
	switch config.EvictionPolicy {
	case domain.EvictionPolicyLRU:
		return NewLRUEvictionStrategy()
	case domain.EvictionPolicyLFU:
		return NewLFUEvictionStrategy()
	case domain.EvictionPolicyTTL:
		return NewTTLEvictionStrategy()
	}
	return nil
}
