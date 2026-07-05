package storages

import (
	"context"
	"sync"
	"time"
)

type MemoryStorage struct {
	mu          sync.Mutex
	counters    map[string]*counterEntry
	blocked     map[string]time.Time
	tokenLimits map[string]int
}

type counterEntry struct {
	count     int
	expiresAt time.Time
}

func NewMemoryStorage() *MemoryStorage {
	return &MemoryStorage{
		counters:    make(map[string]*counterEntry),
		blocked:     make(map[string]time.Time),
		tokenLimits: make(map[string]int),
	}
}

func (ms *MemoryStorage) Increment(ctx context.Context, key string, window time.Duration) (int, error) {
	ms.mu.Lock()
	defer ms.mu.Unlock()

	now := time.Now()
	e, ok := ms.counters[key]
	if !ok || now.After(e.expiresAt) {
		ms.counters[key] = &counterEntry{count: 1, expiresAt: now.Add(window)}
		return 1, nil
	}

	e.count++
	return e.count, nil
}

func (ms *MemoryStorage) Block(ctx context.Context, key string, duration time.Duration) error {
	ms.mu.Lock()
	defer ms.mu.Unlock()

	ms.blocked[key] = time.Now().Add(duration)
	return nil
}

func (ms *MemoryStorage) IsBlocked(ctx context.Context, key string) (bool, error) {
	ms.mu.Lock()
	defer ms.mu.Unlock()

	until, ok := ms.blocked[key]
	if !ok {
		return false, nil
	}
	if time.Now().After(until) {
		delete(ms.blocked, key)
		return false, nil
	}
	return true, nil
}

func (ms *MemoryStorage) GetMaxReqToken(ctx context.Context, key string, defaultValue int) int {
	ms.mu.Lock()
	defer ms.mu.Unlock()

	if v, ok := ms.tokenLimits[key]; ok {
		return v
	}
	return defaultValue
}

func (ms *MemoryStorage) SetMaxReqToken(key string, limit int) {
	ms.mu.Lock()
	defer ms.mu.Unlock()

	ms.tokenLimits[key] = limit
}
