package repository

import (
	"context"
	"inMemoryCache/domain"
)

type CacheRepository interface {
	Get(ctx context.Context, key string) (*domain.CacheEntry, error)
	Set(ctx context.Context, key string, entry *domain.CacheEntry) error
	Delete(ctx context.Context, key string) error
	Has(ctx context.Context, key string) bool
	Len() int
	Clear(ctx context.Context) error
}
