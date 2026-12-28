package main

import "time"

func (s *Store) StreamAdd(key string, value map[string]string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	stream, err := s.getStream(key)

	if err != nil {
		return err
	}

	stream = append(stream, value)
	s.setStream(key, stream)

	return nil
}

func (s *Store) getStream(key string) ([]map[string]string, error) {
	entry, ok := s.data[key]
	if !ok || entry.isExpired(time.Now()) {
		return nil, nil
	}
	if entry.valueType != StreamValue {
		return nil, ErrWrongType
	}
	return entry.stream, nil
}

func (s *Store) setStream(key string, list []map[string]string) {
	if len(list) == 0 {
		delete(s.data, key)
		return
	}
	s.data[key] = StoreValue{stream: list, valueType: StreamValue}
}
