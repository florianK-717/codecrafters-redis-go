package main

import (
	"errors"
	"sync"
	"time"
)

type ValueType string

const (
	StringValue    ValueType = "string"
	ListValue      ValueType = "list"
	SetValue       ValueType = "set"
	ZSetValue      ValueType = "zset"
	VectorSetValue ValueType = "vectorset"
	HashValue      ValueType = "hash"
	StreamValue    ValueType = "stream"
	NoneValue      ValueType = "none"
)

// ErrWrongType is returned when a command is used on a key that holds
// another type, e.g. GET on a list.
var ErrWrongType = errors.New("WRONGTYPE Operation against a key holding the wrong kind of value")

// Store is the key-value storage shared by all connections.
// Every connection runs in its own goroutine, so access is
// guarded by a mutex. The list commands are in listStore.go,
// the stream commands in streamStore.go.
type Store struct {
	mu   sync.RWMutex
	data map[string]StoreValue
	// queue holds the clients waiting in BLPop, per key, oldest first.
	queue map[string][]chan string
}

// StoreValue is a stored value together with its expiry time.
// A zero expiry (time.Time{}) means the value never expires.
// valueType decides which field is used: value for strings,
// list for lists, stream for streams.
type StoreValue struct {
	value     string
	list      []string
	stream    []StreamEntry
	expiry    time.Time
	valueType ValueType
}

func (v StoreValue) isExpired(now time.Time) bool {
	return !v.expiry.IsZero() && !now.Before(v.expiry)
}

func NewStore() *Store {
	return &Store{data: make(map[string]StoreValue), queue: make(map[string][]chan string)}
}

// Set stores value under key and replaces any previous value,
// whatever its type. Pass time.Time{} as expiry for a value
// that never expires.
func (s *Store) Set(key, value string, expiry time.Time, valueType ValueType) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.data[key] = StoreValue{value: value, expiry: expiry, valueType: valueType}
}

// Get returns the value for key. Expired values are treated as missing
// and removed from the store.
func (s *Store) Get(key string) (string, bool, error) {
	now := time.Now()

	s.mu.RLock()
	entry, ok := s.data[key]
	s.mu.RUnlock()

	if !ok {
		return "", false, nil
	}
	if entry.isExpired(now) {
		s.deleteIfExpired(key, now)
		return "", false, nil
	}
	if entry.valueType != StringValue {
		return "", false, ErrWrongType
	}
	return entry.value, true, nil
}

func (s *Store) GetType(key string) ValueType {
	now := time.Now()

	s.mu.RLock()
	entry, ok := s.data[key]
	s.mu.RUnlock()

	if !ok {
		return NoneValue
	}
	if entry.isExpired(now) {
		s.deleteIfExpired(key, now)
		return NoneValue
	}
	return entry.valueType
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
