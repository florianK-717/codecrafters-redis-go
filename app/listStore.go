package main

import (
	"slices"
	"sync"
	"time"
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

	length := len(s.data[key]) + len(values)

	for len(values) > 0 && len(s.queue[key]) > 0 {
		channel := s.queue[key][0]
		s.queue[key] = s.queue[key][1:]
		channel <- values[0]
		values = values[1:]
	}

	if len(s.queue[key]) == 0 {
		delete(s.queue, key)
	}
	if len(values) > 0 {
		s.data[key] = append(s.data[key], values...)
	}
	return length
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

func (s *ListStore) BLPop(key string, timeout time.Duration) (string, bool) {
	s.mu.Lock()
	if removed, ok := s.pop(key, 1); ok {
		s.mu.Unlock()
		return removed[0], true
	}
	channel := make(chan string, 1)
	s.queue[key] = append(s.queue[key], channel)
	s.mu.Unlock()

	var expired <-chan time.Time // nil: blockiert für immer
	if timeout > 0 {
		timer := time.NewTimer(timeout)
		defer timer.Stop()
		expired = timer.C
	}

	select {
	case value := <-channel:
		return value, true
	case <-expired:
		return s.cancelWait(key, channel)
	}
}

func (s *ListStore) cancelWait(key string, channel chan string) (string, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()

	i := slices.Index(s.queue[key], channel)
	if i == -1 {
		// RPush war schneller, das Element liegt schon im Puffer.
		return <-channel, true
	}
	s.queue[key] = slices.Delete(s.queue[key], i, i+1)
	if len(s.queue[key]) == 0 {
		delete(s.queue, key)
	}
	return "", false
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
