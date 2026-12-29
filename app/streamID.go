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
	ms                         uint64
	seq                        uint64
	autoGenerateSequenceNumber bool
}

// ParseStreamID parses an ID of the form "<ms>-<seq>".
func ParseStreamID(s string) (StreamID, error) {
	msPart, seqPart, ok := strings.Cut(s, "-")
	if !ok {
		return StreamID{}, ErrInvalidStreamID
	}
	streamID := StreamID{}
	ms, err := strconv.ParseUint(msPart, 10, 64)
	if err != nil {
		return StreamID{}, ErrInvalidStreamID
	} else {
		streamID.ms = ms
	}

	seq, err := strconv.ParseUint(seqPart, 10, 64)
	if err != nil {
		if seqPart == "*" {
			streamID.autoGenerateSequenceNumber = true
		} else {
			return StreamID{}, ErrInvalidStreamID
		}
	} else {
		streamID.seq = seq
	}
	return streamID, nil
}

// Compare returns -1 if id is before other, 0 if they are equal and +1
// if id is after other.
func (id StreamID) Compare(other StreamID) int {
	return cmp.Or(cmp.Compare(id.ms, other.ms), cmp.Compare(id.seq, other.seq))
}

func (id StreamID) String() string {
	return fmt.Sprintf("%d-%d", id.ms, id.seq)
}
