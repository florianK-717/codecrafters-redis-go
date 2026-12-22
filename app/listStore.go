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

func (s *ListStore) AppendOrCreate(key string, value string) int {

	s.mu.Lock()
	entry, ok := s.data[key]

	if !ok {
		s.data[key] = []string{value}
		return 1

	}

	s.data[key] = append(entry, value)

	s.mu.Unlock()

	return len(s.data[key])
}
