package strategy

import (
	"container/list"
	"context"
	"sync"
	"time"
)

type LRUEvictionStrategy struct {
	order     *list.List
	mu        sync.Mutex
	positions map[string]*list.Element
}

func NewLRUEvictionStrategy() *LRUEvictionStrategy {
	return &LRUEvictionStrategy{
		order:     list.New(),
		positions: make(map[string]*list.Element),
		mu:        sync.Mutex{},
	}
}

func (s *LRUEvictionStrategy) OnGet(ctx context.Context, key string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	elem, ok := s.positions[key]
	if !ok {
		return
	}
	s.order.MoveToFront(elem)
}

func (s *LRUEvictionStrategy) OnSet(ctx context.Context, key string, expiresAt time.Time) {
	s.mu.Lock()
	defer s.mu.Unlock()
	elem, ok := s.positions[key]
	if ok {
		s.order.Remove(elem)
	}
	s.order.PushFront(key)
	s.positions[key] = s.order.Front()
}

func (s *LRUEvictionStrategy) OnDelete(ctx context.Context, key string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	elem, ok := s.positions[key]
	if ok {
		s.order.Remove(elem)
	}
	delete(s.positions, key)
}

func (s *LRUEvictionStrategy) Victim() (key string, ok bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.order.Len() == 0 {
		return "", false
	}
	return s.order.Back().Value.(string), true
}

func (s *LRUEvictionStrategy) Len() int {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.order.Len()
}

func (s *LRUEvictionStrategy) OnClear() {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.order.Init()
	s.positions = make(map[string]*list.Element)
}
