package domain

import "time"

type CacheEntry struct {
	Key          string
	Value        interface{}
	ExpiresAt    time.Time
	LastAccessed time.Time
	CreatedAt    time.Time
	Size         int
}

func (e *CacheEntry) IsExpired() bool {
	if e.ExpiresAt.IsZero() {
		return false
	}
	return time.Now().After(e.ExpiresAt)
}

func (e *CacheEntry) TTL() time.Duration {
	if e.ExpiresAt.IsZero() {
		return -1
	}
	remaining := time.Until(e.ExpiresAt)
	if remaining < 0 {
		return 0
	}
	return remaining
}

func (e *CacheEntry) SetSize(value interface{}) {
	e.Size = len(value.(string))
}

func (e *CacheEntry) GetKey() string {
	return e.Key
}

func (e *CacheEntry) GetValue() interface{} {
	return e.Value
}

func (e *CacheEntry) GetExpiresAt() time.Time {
	return e.ExpiresAt
}

func (e *CacheEntry) GetSize() int {
	return e.Size
}

func (e *CacheEntry) GetCreatedAt() time.Time {
	return e.CreatedAt
}

func (e *CacheEntry) GetLastAccessed() time.Time {
	return e.LastAccessed
}
