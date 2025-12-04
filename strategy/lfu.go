package strategy

import (
	"container/list"
	"context"
	"sync"
	"time"
)

// LFUEvictionStrategy implements Least Frequently Used eviction
// Time Complexity: O(1) for all operations
// Data structures:
//   - keyFreq: maps key -> current frequency
//   - freqKeys: maps frequency -> doubly linked list of keys (for FIFO within same frequency)
//   - positions: maps key -> list.Element for O(1) removal
//   - minFreq: tracks minimum frequency for O(1) victim selection
type LFUEvictionStrategy struct {
	mu        sync.Mutex
	positions map[string]*list.Element // key -> element in frequency list
	freqKeys  map[int]*list.List       // frequency -> list of keys (oldest at back)
	keyFreq   map[string]int           // key -> current frequency
	minFreq   int                      // minimum frequency for O(1) victim lookup
}

func NewLFUEvictionStrategy() *LFUEvictionStrategy {
	return &LFUEvictionStrategy{
		positions: make(map[string]*list.Element),
		freqKeys:  make(map[int]*list.List),
		keyFreq:   make(map[string]int),
		minFreq:   0,
	}
}

// OnGet increments the frequency of a key when accessed
func (s *LFUEvictionStrategy) OnGet(ctx context.Context, key string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.incrementFreq(key)
}

// OnSet handles insertion of a new key or update of existing key
func (s *LFUEvictionStrategy) OnSet(ctx context.Context, key string, expiresAt time.Time) {
	s.mu.Lock()
	defer s.mu.Unlock()

	// If key already exists, just increment its frequency
	if _, exists := s.positions[key]; exists {
		s.incrementFreq(key)
		return
	}

	// New key - start at frequency 1
	s.keyFreq[key] = 1
	s.minFreq = 1 // New key always has the lowest possible frequency

	// Create frequency bucket if needed
	if s.freqKeys[1] == nil {
		s.freqKeys[1] = list.New()
	}

	// Add to front of frequency 1 list (newest)
	elem := s.freqKeys[1].PushFront(key)
	s.positions[key] = elem
}

// OnDelete removes a key from tracking
func (s *LFUEvictionStrategy) OnDelete(ctx context.Context, key string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.removeKey(key)
}

// Victim returns the least frequently used key
// On frequency tie, returns the oldest key (FIFO within bucket - back of list)
func (s *LFUEvictionStrategy) Victim() (key string, ok bool) {
	s.mu.Lock()
	defer s.mu.Unlock()

	if len(s.positions) == 0 {
		return "", false
	}

	// Find actual minimum frequency (in case minFreq is stale)
	s.findMinFreq()

	bucket := s.freqKeys[s.minFreq]
	if bucket == nil || bucket.Len() == 0 {
		return "", false
	}

	// Return back of list (oldest in this frequency bucket)
	return bucket.Back().Value.(string), true
}

// Len returns the number of tracked keys
func (s *LFUEvictionStrategy) Len() int {
	s.mu.Lock()
	defer s.mu.Unlock()
	return len(s.positions)
}

// OnClear resets all tracking state
func (s *LFUEvictionStrategy) OnClear() {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.positions = make(map[string]*list.Element)
	s.freqKeys = make(map[int]*list.List)
	s.keyFreq = make(map[string]int)
	s.minFreq = 0
}

// incrementFreq moves a key from frequency f to f+1 (must hold lock)
func (s *LFUEvictionStrategy) incrementFreq(key string) {
	freq, exists := s.keyFreq[key]
	if !exists {
		return
	}

	elem, exists := s.positions[key]
	if !exists {
		return
	}

	// Remove from current frequency bucket
	bucket := s.freqKeys[freq]
	if bucket != nil {
		bucket.Remove(elem)
		// Clean up empty bucket
		if bucket.Len() == 0 {
			delete(s.freqKeys, freq)
			// Update minFreq if we emptied it
			if s.minFreq == freq {
				s.minFreq = freq + 1
			}
		}
	}

	// Move to next frequency bucket
	newFreq := freq + 1
	s.keyFreq[key] = newFreq

	if s.freqKeys[newFreq] == nil {
		s.freqKeys[newFreq] = list.New()
	}

	// Add to front (newest in this frequency)
	newElem := s.freqKeys[newFreq].PushFront(key)
	s.positions[key] = newElem
}

// removeKey removes a key from all tracking structures (must hold lock)
func (s *LFUEvictionStrategy) removeKey(key string) {
	freq, exists := s.keyFreq[key]
	if !exists {
		return
	}

	elem, exists := s.positions[key]
	if !exists {
		return
	}

	// Remove from frequency bucket
	bucket := s.freqKeys[freq]
	if bucket != nil {
		bucket.Remove(elem)
		// Clean up empty bucket
		if bucket.Len() == 0 {
			delete(s.freqKeys, freq)
		}
	}

	// Remove from maps
	delete(s.positions, key)
	delete(s.keyFreq, key)
}

// findMinFreq finds the actual minimum frequency (must hold lock)
// Called before victim selection to handle edge cases
func (s *LFUEvictionStrategy) findMinFreq() {
	// If current minFreq bucket exists and is non-empty, we're good
	if bucket, exists := s.freqKeys[s.minFreq]; exists && bucket.Len() > 0 {
		return
	}

	// Search for new minimum starting from 1
	for freq := 1; freq <= len(s.positions)+1; freq++ {
		if bucket, exists := s.freqKeys[freq]; exists && bucket.Len() > 0 {
			s.minFreq = freq
			return
		}
	}
}
