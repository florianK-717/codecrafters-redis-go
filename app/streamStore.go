package main

import "time"

// StreamEntry is one entry of a stream. fields holds the field names and
// values alternately (field, value, field, value, ...), so their order
// and repeated fields are kept, as in Redis.
type StreamEntry struct {
	id     string
	fields []string
}

// StreamAdd appends entry to the stream at key and creates the stream if
// it does not exist yet.
func (s *Store) StreamAdd(key string, entry StreamEntry) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	stream, err := s.getStream(key)
	if err != nil {
		return err
	}

	s.setStream(key, append(stream, entry))
	return nil
}

// getStream returns the stream at key, or nil if the key is missing or
// expired. The caller must hold s.mu.
func (s *Store) getStream(key string) ([]StreamEntry, error) {
	entry, ok := s.data[key]
	if !ok || entry.isExpired(time.Now()) {
		return nil, nil
	}
	if entry.valueType != StreamValue {
		return nil, ErrWrongType
	}
	return entry.stream, nil
}

// setStream stores stream under key. The caller must hold s.mu for
// writing.
func (s *Store) setStream(key string, stream []StreamEntry) {
	s.data[key] = StoreValue{stream: stream, valueType: StreamValue}
}
