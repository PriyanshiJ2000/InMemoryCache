package strategy

import (
	"container/heap"
	"context"
	"sync"
	"time"
)

type ttlHeapEntry struct {
	key       string
	expiresAt time.Time
	index     int
}

type ttlHeap []*ttlHeapEntry

func (h ttlHeap) Len() int           { return len(h) }
func (h ttlHeap) Less(i, j int) bool { return h[i].expiresAt.Before(h[j].expiresAt) }
func (h ttlHeap) Swap(i, j int) {
	h[i], h[j] = h[j], h[i]
	h[i].index = i
	h[j].index = j
}

func (h *ttlHeap) Push(x interface{}) {
	*h = append(*h, x.(*ttlHeapEntry))
}
func (h *ttlHeap) Pop() interface{} {
	old := *h
	n := len(old)
	item := old[n-1]
	old[n-1] = nil
	item.index = -1
	*h = old[0 : n-1]
	return item
}

type TTLEvictionStrategy struct {
	mu        sync.Mutex
	heap      ttlHeap
	positions map[string]*ttlHeapEntry
}

func NewTTLEvictionStrategy() *TTLEvictionStrategy {
	s := &TTLEvictionStrategy{
		heap:      make(ttlHeap, 0),
		positions: make(map[string]*ttlHeapEntry),
		mu:        sync.Mutex{},
	}
	heap.Init(&s.heap)
	return s
}

func (s *TTLEvictionStrategy) OnGet(ctx context.Context, key string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	now := time.Now()
	for len(s.heap) > 0 && now.After(s.heap[0].expiresAt) {
		entry := heap.Pop(&s.heap).(*ttlHeapEntry)
		delete(s.positions, entry.key)
	}
}

func (s *TTLEvictionStrategy) OnSet(ctx context.Context, key string, expiresAt time.Time) {
	s.mu.Lock()
	defer s.mu.Unlock()
	entry, ok := s.positions[key]
	if ok {
		entry.expiresAt = expiresAt
		heap.Fix(&s.heap, entry.index)
	} else {
		entry = &ttlHeapEntry{key: key, expiresAt: expiresAt, index: len(s.heap)}
		s.positions[key] = entry
		heap.Push(&s.heap, entry)
	}
}

func (s *TTLEvictionStrategy) OnDelete(ctx context.Context, key string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	entry, ok := s.positions[key]
	if ok {
		heap.Remove(&s.heap, entry.index)
		delete(s.positions, key)
	}
}

func (s *TTLEvictionStrategy) Victim() (key string, ok bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if len(s.heap) == 0 {
		return "", false
	}
	return s.heap[0].key, true
}

func (s *TTLEvictionStrategy) Len() int {
	s.mu.Lock()
	defer s.mu.Unlock()
	return len(s.heap)
}

func (s *TTLEvictionStrategy) OnClear() {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.heap = make(ttlHeap, 0)
	s.positions = make(map[string]*ttlHeapEntry)
}
