package wal

import (
	"encoding/binary"
	"errors"
	"io"

	"github.com/Vega-DB/vega/internal/encoding"
)

const (
	// RecordHeaderSize is [CRC32:4][SeqID:8][Type:1][KeyLen:4][ValLen:4] = 21 bytes.
	RecordHeaderSize = 21
)

// RecordType identifies the mutation kind stored in a WAL record.
type RecordType uint8

const (
	// RecordPut represents a key-value insertion or update.
	RecordPut RecordType = 1
	// RecordDelete represents a tombstone deletion.
	RecordDelete RecordType = 2
)

var (
	// ErrCorruptRecord is returned when a WAL record fails CRC verification.
	ErrCorruptRecord = errors.New("wal: corrupt record checksum")
	// ErrInvalidRecordType is returned when an unknown record type is encountered.
	ErrInvalidRecordType = errors.New("wal: invalid record type")
)

// Record represents a single mutation persisted in the WAL.
type Record struct {
	SeqID uint64
	Type  RecordType
	Key   []byte
	Value []byte
}

// Encode serializes a WAL record into a freshly allocated byte slice.
func (r Record) Encode() []byte {
	total := RecordHeaderSize + len(r.Key) + len(r.Value)
	buf := make([]byte, total)
	binary.BigEndian.PutUint64(buf[4:12], r.SeqID)
	buf[12] = byte(r.Type)
	binary.BigEndian.PutUint32(buf[13:17], uint32(len(r.Key)))
	binary.BigEndian.PutUint32(buf[17:21], uint32(len(r.Value)))
	copy(buf[21:], r.Key)
	copy(buf[21+len(r.Key):], r.Value)
	crc := encoding.Checksum(buf[4:])
	binary.BigEndian.PutUint32(buf[0:4], crc)
	return buf
}

// ReadRecord reads and validates a single WAL record from rd.
// Returns io.EOF if rd is cleanly at EOF before reading any header byte,
// or io.ErrUnexpectedEOF if a partial record is encountered at the tail.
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
	recType := RecordType(hdr[12])
	if recType != RecordPut && recType != RecordDelete {
		return Record{}, 0, ErrInvalidRecordType
	}
	keyLen := binary.BigEndian.Uint32(hdr[13:17])
	valLen := binary.BigEndian.Uint32(hdr[17:21])

	payload := make([]byte, int(keyLen)+int(valLen))
	if len(payload) > 0 {
		if _, err := io.ReadFull(rd, payload); err != nil {
			return Record{}, 0, io.ErrUnexpectedEOF
		}
	}

	// Verify CRC over [SeqID..Value]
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
		Type:  recType,
		Key:   key,
		Value: val,
	}, int64(RecordHeaderSize) + int64(len(payload)), nil
}
