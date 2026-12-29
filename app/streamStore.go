package main

import (
	"errors"
	"time"
)

var (
	ErrStreamIDTooSmall = errors.New("ERR The ID specified in XADD is equal or smaller than the target stream top item")
	ErrStreamIDZero     = errors.New("ERR The ID specified in XADD must be greater than 0-0")
)

// StreamEntry is one entry of a stream. fields holds the field names and
// values alternately (field, value, field, value, ...), so their order
// and repeated fields are kept, as in Redis.
type StreamEntry struct {
	id     StreamID
	fields []string
}

// StreamAdd appends entry to the stream at key and creates the stream if
// it does not exist yet. The ID must be greater than the last one.
func (s *Store) StreamAdd(key string, spec StreamIDSpec, fields []string) (StreamID, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	stream, err := s.getStream(key)
	if err != nil {
		return StreamID{}, err
	}

	id := resolveID(spec, stream)
	if err := validateNextID(id, stream); err != nil {
		return StreamID{}, err
	}

	s.setStream(key, append(stream, StreamEntry{id: id, fields: fields}))
	return id, nil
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

func resolveID(spec StreamIDSpec, stream []StreamEntry) StreamID {
	id := spec.id

	if !spec.autoSeq {
		return id
	}

	if spec.autoMs {
		id.ms = uint64(time.Now().UnixMilli())
	}

	if len(stream) > 0 {
		if last := stream[len(stream)-1].id; last.ms == id.ms {
			return StreamID{ms: last.ms, seq: last.seq + 1}
		}
	}

	if id.ms == 0 {
		return StreamID{ms: id.ms, seq: 1}
	}

	return StreamID{ms: id.ms, seq: 0}
}

// validateNextID checks that id may be appended to stream: it must be
// greater than 0-0 and greater than the ID of the last entry.
func validateNextID(id StreamID, stream []StreamEntry) error {
	if id == (StreamID{}) {
		return ErrStreamIDZero
	}

	if len(stream) > 0 && id.Compare(stream[len(stream)-1].id) <= 0 {
		return ErrStreamIDTooSmall
	}
	return nil
}
