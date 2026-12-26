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

func (s *ListStore) LLen(key string) int {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return len(s.data[key])
}

func (s *ListStore) RPush(key string, values ...string) int {
	s.mu.Lock()
	defer s.mu.Unlock()
	appendedList := append(s.data[key], values...)
	s.data[key] = appendedList
	return len(appendedList)
}

// LPush prepends the values one after another, as in Redis, so the last
// value ends up first in the list. It returns the new length.
func (s *ListStore) LPush(key string, values ...string) int {
	s.mu.Lock()
	defer s.mu.Unlock()

	list := make([]string, 0, len(values)+len(s.data[key]))
	for i := len(values) - 1; i >= 0; i-- {
		list = append(list, values[i])
	}
	list = append(list, s.data[key]...)
	s.data[key] = list
	return len(list)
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

func (s *ListStore) LPop(key string, count int) ([]string, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()

	list, ok := s.data[key]
	if !ok {
		return []string{}, false
	}

	if count > len(list) {
		allEntriesRemoved := list
		s.data[key] = []string{}
		return allEntriesRemoved, true
	}

	entriesToRemove := list[:count]
	list = list[count:]
	s.data[key] = list
	return entriesToRemove, true

}
