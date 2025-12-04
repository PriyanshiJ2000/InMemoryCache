package service

import (
	"context"
	"inMemoryCache/domain"
	"inMemoryCache/repository"
	"inMemoryCache/strategy"
	"time"
)

type CacheService interface {
	Get(ctx context.Context, key string) (interface{}, error)
	Set(ctx context.Context, key string, value interface{}) error
	SetWithTTL(ctx context.Context, key string, value interface{}, ttl time.Duration) error
	Len() int
	Clear(ctx context.Context) error
	Delete(ctx context.Context, key string) error
}

type cacheService struct {
	config     *domain.CacheConfig
	repository repository.CacheRepository
	strategy   strategy.EvictionStrategy
}

func NewCacheService(config *domain.CacheConfig, repository repository.CacheRepository, strategy strategy.EvictionStrategy) CacheService {
	return &cacheService{
		config:     config,
		repository: repository,
		strategy:   strategy,
	}
}

func (s *cacheService) Get(ctx context.Context, key string) (interface{}, error) {
	// Input validation
	if key == "" {
		return nil, domain.ErrInvalidKey
	}

	entry, err := s.repository.Get(ctx, key)
	if err != nil {
		return nil, err
	}

	// Check expiration BEFORE returning
	if entry.IsExpired() {
		s.Delete(ctx, key) // Use Delete to clean both repo and strategy
		return nil, domain.ErrKeyExpired
	}

	s.strategy.OnGet(ctx, key)
	return entry.Value, nil
}

func (s *cacheService) Set(ctx context.Context, key string, value interface{}) error {
	return s.SetWithTTL(ctx, key, value, s.config.DefaultTTL)
}

func (s *cacheService) SetWithTTL(ctx context.Context, key string, value interface{}, ttl time.Duration) error {
	// Input validation
	if key == "" {
		return domain.ErrInvalidKey
	}
	if value == nil {
		return domain.ErrNilValue
	}

	entry := &domain.CacheEntry{
		Key:       key,
		Value:     value,
		ExpiresAt: time.Now().Add(ttl),
		CreatedAt: time.Now(),
		Size:      calculateSize(value),
	}

	err := s.repository.Set(ctx, key, entry)
	if err != nil {
		return err
	}

	s.strategy.OnSet(ctx, key, entry.ExpiresAt)

	// Evict if over capacity
	if s.strategy.Len() > s.config.MaxEntries {
		victim, ok := s.strategy.Victim()
		if ok {
			s.repository.Delete(ctx, victim)
			s.strategy.OnDelete(ctx, victim)
		}
	}

	return nil
}

func (s *cacheService) Len() int {
	return s.strategy.Len()
}

func (s *cacheService) Clear(ctx context.Context) error {
	s.strategy.OnClear()
	return s.repository.Clear(ctx)
}

func (s *cacheService) Delete(ctx context.Context, key string) error {
	if key == "" {
		return domain.ErrInvalidKey
	}
	s.strategy.OnDelete(ctx, key)
	return s.repository.Delete(ctx, key)
}

// calculateSize estimates the size of a value without panicking
func calculateSize(value interface{}) int {
	switch v := value.(type) {
	case string:
		return len(v)
	case []byte:
		return len(v)
	case int, int8, int16, int32, int64:
		return 8
	case uint, uint8, uint16, uint32, uint64:
		return 8
	case float32, float64:
		return 8
	case bool:
		return 1
	default:
		return 0 // Unknown type, could use reflection for more accuracy
	}
}
