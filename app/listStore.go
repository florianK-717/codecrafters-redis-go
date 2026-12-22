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

func (s *ListStore) AppendOrCreate(key string, values ...string) int {
	s.mu.Lock()
	defer s.mu.Unlock()
	appendedList := append(s.data[key], values...)
	s.data[key] = appendedList
	return len(appendedList)
}
