package main

import (
	"sync"
	"time"
)

// Store is the key-value storage shared by all connections.
// Every connection runs in its own goroutine, so access is
// guarded by a mutex.
type Store struct {
	mu   sync.RWMutex
	data map[string]StoreValue
}

// StoreValue is a stored value together with its expiry time.
// A zero expiry (time.Time{}) means the value never expires.
type StoreValue struct {
	value  string
	expiry time.Time
}

func (v StoreValue) isExpired(now time.Time) bool {
	return !v.expiry.IsZero() && !now.Before(v.expiry)
}

func NewStore() *Store {
	return &Store{data: make(map[string]StoreValue)}
}

// Set stores value under key. Pass time.Time{} as expiry for a value
// that never expires.
func (s *Store) Set(key, value string, expiry time.Time) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.data[key] = StoreValue{value: value, expiry: expiry}
}

// Get returns the value for key. Expired values are treated as missing
// and removed from the store.
func (s *Store) Get(key string) (string, bool) {
	now := time.Now()

	s.mu.RLock()
	entry, ok := s.data[key]
	s.mu.RUnlock()

	if !ok {
		return "", false
	}
	if entry.isExpired(now) {
		s.deleteIfExpired(key, now)
		return "", false
	}
	return entry.value, true
}

// deleteIfExpired removes key only if it is still expired. Another
// connection may have set a new value between RUnlock and Lock.
func (s *Store) deleteIfExpired(key string, now time.Time) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if entry, ok := s.data[key]; ok && entry.isExpired(now) {
		delete(s.data, key)
	}
}
