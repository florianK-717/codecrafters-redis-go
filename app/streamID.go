package main

import (
	"cmp"
	"errors"
	"fmt"
	"strconv"
	"strings"
)

var ErrInvalidStreamID = errors.New("ERR Invalid stream ID specified as stream command argument")

// StreamID identifies a stream entry: a time in milliseconds and a
// sequence number. IDs are ordered by time first, then by sequence.
type StreamID struct {
	ms  uint64
	seq uint64
}

type StreamIDSpec struct {
	id      StreamID
	autoSeq bool
	autoMs  bool
}

// ParseStreamID parses an ID of the form "<ms>-<seq>".
func ParseStreamID(s string) (StreamID, error) {
	msPart, seqPart, ok := strings.Cut(s, "-")
	if !ok {
		return StreamID{}, ErrInvalidStreamID
	}
	ms, err := strconv.ParseUint(msPart, 10, 64)
	if err != nil {
		return StreamID{}, ErrInvalidStreamID
	}
	seq, err := strconv.ParseUint(seqPart, 10, 64)
	if err != nil {
		return StreamID{}, ErrInvalidStreamID
	}
	return StreamID{ms: ms, seq: seq}, nil
}

func ParseStreamIDSpec(s string) (StreamIDSpec, error) {
	msPart, seqPart, ok := strings.Cut(s, "-")
	streamIdSpec := StreamIDSpec{}
	streamID := StreamID{}

	if !ok {
		if s == "*" {
			streamIdSpec.autoMs = true
			streamIdSpec.autoSeq = true

			streamIdSpec.id = streamID
			return streamIdSpec, nil
		} else {
			return StreamIDSpec{}, ErrInvalidStreamID
		}
	}

	if seqPart == "*" {
		streamIdSpec.autoSeq = true
	} else {
		seq, err := strconv.ParseUint(seqPart, 10, 64)
		if err != nil {
			return StreamIDSpec{}, ErrInvalidStreamID
		}
		streamID.seq = seq
	}

	ms, err := strconv.ParseUint(msPart, 10, 64)
	if err != nil {
		return StreamIDSpec{}, ErrInvalidStreamID
	}
	streamID.ms = ms

	streamIdSpec.id = streamID
	return streamIdSpec, nil

}

// Compare returns -1 if id is before other, 0 if they are equal and +1
// if id is after other.
func (id StreamID) Compare(other StreamID) int {
	return cmp.Or(cmp.Compare(id.ms, other.ms), cmp.Compare(id.seq, other.seq))
}

func (id StreamID) String() string {
	return fmt.Sprintf("%d-%d", id.ms, id.seq)
}
