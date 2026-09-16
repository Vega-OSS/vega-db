package vlog

import (
	"encoding/binary"
	"errors"
	"io"

	"github.com/Vega-DB/vega/internal/encoding"
)

const (
	// RecordHeaderSize is [CRC32:4][SeqID:8][Flags:1][KeyLen:4][ValLen:4] = 21 bytes.
	RecordHeaderSize = 21
	// PointerSize is the fixed binary size of a ValueLog Pointer: [FileID:8][Offset:8][Size:4][SeqID:8] = 28 bytes.
	PointerSize = 28
)

const (
	// FlagPut marks a key-value insertion record.
	FlagPut uint8 = 1
	// FlagDelete marks a tombstone deletion record.
	FlagDelete uint8 = 2
)

var (
	// ErrCorruptRecord is returned when a ValueLog record fails CRC32 verification.
	ErrCorruptRecord = errors.New("vlog: corrupt record checksum")
	// ErrInvalidPointer is returned when decoding a malformed ValueLog pointer.
	ErrInvalidPointer = errors.New("vlog: invalid pointer bytes")
	// ErrInvalidFlags is returned when a record has unknown flags.
	ErrInvalidFlags = errors.New("vlog: invalid record flags")
)

// Pointer identifies the exact location of a value record in a ValueLog file.
type Pointer struct {
	FileID uint64
	Offset int64
	Size   uint32
	SeqID  uint64
}

// Encode serializes Pointer into a 28-byte slice.
func (p Pointer) Encode() []byte {
	buf := make([]byte, PointerSize)
	binary.BigEndian.PutUint64(buf[0:8], p.FileID)
	binary.BigEndian.PutUint64(buf[8:16], uint64(p.Offset))
	binary.BigEndian.PutUint32(buf[16:20], p.Size)
	binary.BigEndian.PutUint64(buf[20:28], p.SeqID)
	return buf
}

// DecodePointer deserializes a 28-byte slice into a Pointer.
func DecodePointer(buf []byte) (Pointer, error) {
	if len(buf) != PointerSize {
		return Pointer{}, ErrInvalidPointer
	}
	return Pointer{
		FileID: binary.BigEndian.Uint64(buf[0:8]),
		Offset: int64(binary.BigEndian.Uint64(buf[8:16])),
		Size:   binary.BigEndian.Uint32(buf[16:20]),
		SeqID:  binary.BigEndian.Uint64(buf[20:28]),
	}, nil
}

// Record represents a single entry persisted in the ValueLog.
type Record struct {
	SeqID uint64
	Flags uint8
	Key   []byte
	Value []byte
}

// Encode serializes a ValueLog record with a leading CRC32 checksum.
func (r Record) Encode() []byte {
	total := RecordHeaderSize + len(r.Key) + len(r.Value)
	buf := make([]byte, total)
	binary.BigEndian.PutUint64(buf[4:12], r.SeqID)
	buf[12] = r.Flags
	binary.BigEndian.PutUint32(buf[13:17], uint32(len(r.Key)))
	binary.BigEndian.PutUint32(buf[17:21], uint32(len(r.Value)))
	copy(buf[21:], r.Key)
	copy(buf[21+len(r.Key):], r.Value)
	crc := encoding.Checksum(buf[4:])
	binary.BigEndian.PutUint32(buf[0:4], crc)
	return buf
}

// DecodeRecord decodes and verifies a serialized ValueLog record from raw bytes.
func DecodeRecord(raw []byte) (Record, error) {
	if len(raw) < RecordHeaderSize {
		return Record{}, io.ErrUnexpectedEOF
	}
	expectedCRC := binary.BigEndian.Uint32(raw[0:4])
	if err := encoding.VerifyChecksum(raw[4:], expectedCRC); err != nil {
		return Record{}, ErrCorruptRecord
	}
	seqID := binary.BigEndian.Uint64(raw[4:12])
	flags := raw[12]
	if flags != FlagPut && flags != FlagDelete {
		return Record{}, ErrInvalidFlags
	}
	keyLen := binary.BigEndian.Uint32(raw[13:17])
	valLen := binary.BigEndian.Uint32(raw[17:21])
	expectedTotal := RecordHeaderSize + int(keyLen) + int(valLen)
	if len(raw) < expectedTotal {
		return Record{}, io.ErrUnexpectedEOF
	}
	key := make([]byte, keyLen)
	copy(key, raw[RecordHeaderSize:RecordHeaderSize+int(keyLen)])
	var val []byte
	if valLen > 0 {
		val = make([]byte, valLen)
		copy(val, raw[RecordHeaderSize+int(keyLen):expectedTotal])
	}
	return Record{
		SeqID: seqID,
		Flags: flags,
		Key:   key,
		Value: val,
	}, nil
}

// ReadRecord reads and verifies one ValueLog record from rd.
func ReadRecord(rd io.Reader) (Record, int64, error) {
	var hdr [RecordHeaderSize]byte
	n, err := io.ReadFull(rd, hdr[:])
	if err != nil {
		if err == io.EOF && n == 0 {
			return Record{}, 0, io.EOF
		}
		return Record{}, 0, io.ErrUnexpectedEOF
	}

	expectedCRC := binary.BigEndian.Uint32(hdr[0:4])
	seqID := binary.BigEndian.Uint64(hdr[4:12])
	flags := hdr[12]
	if flags != FlagPut && flags != FlagDelete {
		return Record{}, 0, ErrInvalidFlags
	}
	keyLen := binary.BigEndian.Uint32(hdr[13:17])
	valLen := binary.BigEndian.Uint32(hdr[17:21])

	payload := make([]byte, int(keyLen)+int(valLen))
	if len(payload) > 0 {
		if _, err := io.ReadFull(rd, payload); err != nil {
			return Record{}, 0, io.ErrUnexpectedEOF
		}
	}

	checkBuf := make([]byte, (RecordHeaderSize-4)+len(payload))
	copy(checkBuf, hdr[4:])
	copy(checkBuf[RecordHeaderSize-4:], payload)
	if err := encoding.VerifyChecksum(checkBuf, expectedCRC); err != nil {
		return Record{}, 0, ErrCorruptRecord
	}

	key := make([]byte, keyLen)
	copy(key, payload[:keyLen])
	var val []byte
	if valLen > 0 {
		val = make([]byte, valLen)
		copy(val, payload[keyLen:])
	}

	return Record{
		SeqID: seqID,
		Flags: flags,
		Key:   key,
		Value: val,
	}, int64(RecordHeaderSize) + int64(len(payload)), nil
}
