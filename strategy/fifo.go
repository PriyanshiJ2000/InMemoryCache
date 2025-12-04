package strategy

import (
	"container/list"
	"context"
	"sync"
	"time"
)

// FIFOEvictionStrategy implements First-In-First-Out eviction
// The oldest inserted key is evicted first, regardless of access patterns
// Time Complexity: O(1) for all operations
type FIFOEvictionStrategy struct {
	mu        sync.Mutex
	order     *list.List               // Insertion order (oldest at back)
	positions map[string]*list.Element // key -> element for O(1) removal
}

func NewFIFOEvictionStrategy() *FIFOEvictionStrategy {
	return &FIFOEvictionStrategy{
		order:     list.New(),
		positions: make(map[string]*list.Element),
	}
}

// OnGet is a no-op for FIFO - access patterns don't affect eviction order
func (s *FIFOEvictionStrategy) OnGet(ctx context.Context, key string) {
	// FIFO ignores access patterns - intentionally empty
}

// OnSet adds a new key or updates an existing key
// For FIFO, updates don't change the insertion order
func (s *FIFOEvictionStrategy) OnSet(ctx context.Context, key string, expiresAt time.Time) {
	s.mu.Lock()
	defer s.mu.Unlock()

	// If key already exists, don't change its position (FIFO behavior)
	if _, exists := s.positions[key]; exists {
		return
	}

	// New key - add to front (newest)
	elem := s.order.PushFront(key)
	s.positions[key] = elem
}

// OnDelete removes a key from tracking
func (s *FIFOEvictionStrategy) OnDelete(ctx context.Context, key string) {
	s.mu.Lock()
	defer s.mu.Unlock()

	if elem, exists := s.positions[key]; exists {
		s.order.Remove(elem)
		delete(s.positions, key)
	}
}

// Victim returns the oldest inserted key (first in)
func (s *FIFOEvictionStrategy) Victim() (key string, ok bool) {
	s.mu.Lock()
	defer s.mu.Unlock()

	if s.order.Len() == 0 {
		return "", false
	}

	// Back of list is the oldest (first inserted)
	return s.order.Back().Value.(string), true
}

// Len returns the number of tracked keys
func (s *FIFOEvictionStrategy) Len() int {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.order.Len()
}

// OnClear resets all tracking state
func (s *FIFOEvictionStrategy) OnClear() {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.order.Init()
	s.positions = make(map[string]*list.Element)
}
