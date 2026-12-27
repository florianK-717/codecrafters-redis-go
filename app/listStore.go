package main

import (
	"sync"
)

// Store is the key-value storage shared by all connections.
// Every connection runs in its own goroutine, so access is
// guarded by a mutex.
type ListStore struct {
	mu    sync.RWMutex
	data  map[string][]string
	queue map[string][]chan string
}

func NewListStore() *ListStore {
	return &ListStore{data: make(map[string][]string), queue: make(map[string][]chan string)}
}

func (s *ListStore) LLen(key string) int {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return len(s.data[key])
}

func (s *ListStore) RPush(key string, values ...string) int {
	s.mu.Lock()
	defer s.mu.Unlock()

	valuesCountToAdd := len(values)
	channels, ok := s.queue[key]
	if ok {
		for _, channel := range channels {
			channel <- values[0]
			values = values[1:]
			s.queue[key] = channels[1:]
			if len(values) == 0 {
				break
			}
		}
	}
	appendedList := append(s.data[key], values...)
	s.data[key] = appendedList
	return len(s.data[key]) + valuesCountToAdd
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

	return s.pop(key, count)

}

func (s *ListStore) BLPop(key string) string {
	s.mu.Lock()

	removeValues, ok := s.pop(key, 1)

	if !ok {
		channel := make(chan string, 1)
		s.queue[key] = append(s.queue[key], channel)
		s.mu.Unlock()
		return <-channel
	}
	s.mu.Unlock()
	return removeValues[0]
}

func (s *ListStore) pop(key string, count int) ([]string, bool) {
	list, ok := s.data[key]
	if !ok {
		return []string{}, false
	}

	count = min(count, len(list))
	removed := make([]string, count)
	copy(removed, list)

	listAfterRemoval := list[count:]

	if len(listAfterRemoval) == 0 {
		delete(s.data, key)
	} else {
		s.data[key] = listAfterRemoval
	}

	return removed, true
}
