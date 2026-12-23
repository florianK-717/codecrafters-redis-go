package main

import (
	"sync"
)

// Store is the key-value storage shared by all connections.
// Every connection runs in its own goroutine, so access is
// guarded by a mutex.
type ListStore struct {
	mu   sync.RWMutex
	data map[string][]string
}

func NewListStore() *ListStore {
	return &ListStore{data: make(map[string][]string)}
}

func (s *ListStore) RPush(key string, values ...string) int {
	s.mu.Lock()
	defer s.mu.Unlock()
	appendedList := append(s.data[key], values...)
	s.data[key] = appendedList
	return len(appendedList)
}

func (s *ListStore) LPush(key string, values ...string) int {
	s.mu.Lock()
	defer s.mu.Unlock()

	for i := len(values) - 1; i >= 0; i-- {
		s.data[key] = append([]string{values[i]}, s.data[key]...)
	}

	return len(s.data[key])
}

// LRange returns a copy of the elements from start to stop of the list
// at key. Both indices are inclusive, as in Redis. A missing key or an
// empty range gives an empty slice.
func (s *ListStore) LRange(key string, start, stop int) []string {
	s.mu.RLock()
	defer s.mu.RUnlock()

	list := s.data[key]
	if start >= len(list) {
		return []string{}
	}
	if stop >= len(list) {
		stop = len(list) - 1
	}
	if stop < 0 {
		stop = len(list) + stop
		if stop < 0 {
			stop = 0
		}
	}

	if start < 0 {
		start = len(list) + start
		if start < 0 {
			start = 0
		}
	}

	if start > stop {
		return []string{}
	}
	// Copy, so the caller never reads the stored slice after the lock
	// is released.
	result := make([]string, stop-start+1)
	copy(result, list[start:stop+1])
	return result
}
