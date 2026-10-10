package lsm

import (
	"encoding/binary"
	"errors"

	"github.com/Vega-DB/vega/internal/vlog"
)

const (
	// TagInline stores the raw value directly inside the LSM index.
	TagInline uint8 = 1
	// TagPointer stores a 28-byte vlog.Pointer referencing the ValueLog.
	TagPointer uint8 = 2
	// TagTombstone marks a key as deleted at a specific SeqID.
	TagTombstone uint8 = 3
)

var (
	// ErrInvalidValueEncoding is returned when an LSM entry value is malformed.
	ErrInvalidValueEncoding = errors.New("lsm: invalid encoded value")
)

// DecodedValue represents the value metadata stored for a key in the LSM tree.
type DecodedValue struct {
	Tag     uint8
	SeqID   uint64
	Inline  []byte
	Pointer vlog.Pointer
}

// EncodeInline encodes a small value inline with its SeqID.
func EncodeInline(seqID uint64, val []byte) []byte {
	buf := make([]byte, 9+len(val))
	buf[0] = TagInline
	binary.BigEndian.PutUint64(buf[1:9], seqID)
	copy(buf[9:], val)
	return buf
}

// EncodePointer encodes a ValueLog pointer with its SeqID.
func EncodePointer(seqID uint64, ptr vlog.Pointer) []byte {
	buf := make([]byte, 9+vlog.PointerSize)
	buf[0] = TagPointer
	binary.BigEndian.PutUint64(buf[1:9], seqID)
	copy(buf[9:], ptr.Encode())
	return buf
}

// EncodeTombstone encodes a deletion marker with its SeqID.
func EncodeTombstone(seqID uint64) []byte {
	buf := make([]byte, 9)
	buf[0] = TagTombstone
	binary.BigEndian.PutUint64(buf[1:9], seqID)
	return buf
}

// DecodeValue parses an encoded LSM entry value.
func DecodeValue(raw []byte) (DecodedValue, error) {
	if len(raw) < 9 {
		return DecodedValue{}, ErrInvalidValueEncoding
	}
	tag := raw[0]
	seqID := binary.BigEndian.Uint64(raw[1:9])
	payload := raw[9:]

	switch tag {
	case TagInline:
		cp := make([]byte, len(payload))
		copy(cp, payload)
		return DecodedValue{Tag: tag, SeqID: seqID, Inline: cp}, nil
	case TagPointer:
		ptr, err := vlog.DecodePointer(payload)
		if err != nil {
			return DecodedValue{}, err
		}
		return DecodedValue{Tag: tag, SeqID: seqID, Pointer: ptr}, nil
	case TagTombstone:
		return DecodedValue{Tag: tag, SeqID: seqID}, nil
	default:
		return DecodedValue{}, ErrInvalidValueEncoding
	}
}
