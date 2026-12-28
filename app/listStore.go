package main

import (
	"slices"
	"time"
)

// getList returns the list at key, or nil if the key is missing or
// expired. The caller must hold s.mu.
func (s *Store) getList(key string) ([]string, error) {
	entry, ok := s.data[key]
	if !ok || entry.isExpired(time.Now()) {
		return nil, nil
	}
	if entry.valueType != ListValue {
		return nil, ErrWrongType
	}
	return entry.list, nil
}

// setList stores list under key. An empty list removes the key, as in
// Redis. The caller must hold s.mu for writing.
func (s *Store) setList(key string, list []string) {
	if len(list) == 0 {
		delete(s.data, key)
		return
	}
	s.data[key] = StoreValue{list: list, valueType: ListValue}
}

func (s *Store) LLen(key string) (int, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	list, err := s.getList(key)
	return len(list), err
}

func (s *Store) RPush(key string, values ...string) (int, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	list, err := s.getList(key)
	if err != nil {
		return 0, err
	}
	length := len(list) + len(values)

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
		s.setList(key, append(list, values...))
	}
	return length, nil
}

// LPush prepends the values one after another, as in Redis, so the last
// value ends up first in the list. It returns the new length.
func (s *Store) LPush(key string, values ...string) (int, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	oldList, err := s.getList(key)
	if err != nil {
		return 0, err
	}
	list := make([]string, 0, len(values)+len(oldList))
	for i := len(values) - 1; i >= 0; i-- {
		list = append(list, values[i])
	}
	list = append(list, oldList...)
	s.setList(key, list)
	return len(list), nil
}

// LRange returns a copy of the elements from start to stop of the list
// at key. Both indices are inclusive, as in Redis. A missing key or an
// empty range gives an empty slice.
func (s *Store) LRange(key string, start, stop int) ([]string, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	list, err := s.getList(key)
	if err != nil {
		return nil, err
	}
	if start >= len(list) {
		return []string{}, nil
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
		return []string{}, nil
	}
	// Copy, so the caller never reads the stored slice after the lock
	// is released.
	result := make([]string, stop-start+1)
	copy(result, list[start:stop+1])
	return result, nil
}

func (s *Store) LPop(key string, count int) ([]string, bool, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	return s.pop(key, count)

}

func (s *Store) BLPop(key string, timeout time.Duration) (string, bool, error) {
	s.mu.Lock()
	removed, ok, err := s.pop(key, 1)
	if err != nil {
		s.mu.Unlock()
		return "", false, err
	}
	if ok {
		s.mu.Unlock()
		return removed[0], true, nil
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
		return value, true, nil
	case <-expired:
		value, ok := s.cancelWait(key, channel)
		return value, ok, nil
	}
}

func (s *Store) cancelWait(key string, channel chan string) (string, bool) {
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

// pop removes up to count elements from the front of the list. The
// caller must hold s.mu for writing.
func (s *Store) pop(key string, count int) ([]string, bool, error) {
	list, err := s.getList(key)
	if err != nil {
		return nil, false, err
	}
	if len(list) == 0 {
		return nil, false, nil
	}

	count = min(count, len(list))
	removed := make([]string, count)
	copy(removed, list)

	s.setList(key, list[count:])
	return removed, true, nil
}
