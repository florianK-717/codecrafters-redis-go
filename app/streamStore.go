package main

import (
	"errors"
	"strconv"
	"strings"
	"time"
)

// StreamEntry is one entry of a stream. fields holds the field names and
// values alternately (field, value, field, value, ...), so their order
// and repeated fields are kept, as in Redis.
var ErrCloudNotParseEntryID = errors.New("Cloud not parse stream entry id")
var ErrIdNotGreaterThanPreviousEntry = errors.New("ERR The ID specified in XADD is equal or smaller than the target stream top item")
var ErrIdNotGreaterThanZeroEntry = errors.New("ERR The ID specified in XADD must be greater than 0-0")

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

	err = s.validateId(entry.id, stream)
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

func (s *Store) validateId(id string, stream []StreamEntry) error {
	splitId := strings.Split(id, "-")

	idTime, err := strconv.Atoi(splitId[0])
	if err != nil {
		return ErrCloudNotParseEntryID
	}
	idSequenceNumber, err := strconv.Atoi(splitId[1])
	if err != nil {
		return ErrCloudNotParseEntryID
	}
	if len(splitId) != 2 {
		return ErrCloudNotParseEntryID
	}

	if idTime <= 0 && idSequenceNumber <= 0 {
		return ErrIdNotGreaterThanZeroEntry
	}

	if len(stream) == 0 {
		if idTime > 0 || idSequenceNumber > 0 {
			return nil
		}
	}

	splitIdLastEntry := strings.Split(stream[len(stream)-1].id, "-")

	idTimeLastEntry, err := strconv.Atoi(splitIdLastEntry[0])
	if err != nil {
		return ErrCloudNotParseEntryID
	}

	idSequenceNumberLastEntry, err := strconv.Atoi(splitIdLastEntry[1])
	if err != nil {
		return ErrCloudNotParseEntryID
	}

	if len(splitIdLastEntry) != 2 {
		return ErrCloudNotParseEntryID
	}

	if idTime > idTimeLastEntry {
		return nil
	}

	if idTime == idTimeLastEntry && idSequenceNumber > idSequenceNumberLastEntry {
		return nil
	}

	return ErrIdNotGreaterThanPreviousEntry
}
