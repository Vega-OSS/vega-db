package sstable

import (
	"encoding/binary"
	"errors"
)

const (
	// MagicNumber identifies a valid Vega SSTable file ("VEGASST1").
	MagicNumber uint64 = 0x5645474153535431
	// FooterSize is 40 bytes: [IndexOffset:8][IndexSize:8][BloomOffset:8][BloomSize:8][Magic:8].
	FooterSize = 40
	// DefaultBlockSize is the target uncompressed data block size (4 KB).
	DefaultBlockSize = 4 * 1024
)

var (
	// ErrInvalidMagic is returned when an SSTable footer has an unexpected magic number.
	ErrInvalidMagic = errors.New("sstable: invalid magic number")
	// ErrCorruptBlock is returned when a block fails CRC32 verification.
	ErrCorruptBlock = errors.New("sstable: corrupt block checksum")
	// ErrKeysNotSorted is returned when Builder.Add receives an out-of-order key.
	ErrKeysNotSorted = errors.New("sstable: keys must be added in strictly ascending order")
)

// BlockHandle locates a block within an SSTable file.
type BlockHandle struct {
	Offset uint64
	Size   uint64
}

// IndexEntry maps the maximum key in a data block to its BlockHandle.
type IndexEntry struct {
	MaxKey []byte
	Handle BlockHandle
}

// Footer is stored at the last 40 bytes of every SSTable file.
type Footer struct {
	Index BlockHandle
	Bloom BlockHandle
	Magic uint64
}

// Encode serializes Footer into a 40-byte slice.
func (f Footer) Encode() []byte {
	buf := make([]byte, FooterSize)
	binary.BigEndian.PutUint64(buf[0:8], f.Index.Offset)
	binary.BigEndian.PutUint64(buf[8:16], f.Index.Size)
	binary.BigEndian.PutUint64(buf[16:24], f.Bloom.Offset)
	binary.BigEndian.PutUint64(buf[24:32], f.Bloom.Size)
	binary.BigEndian.PutUint64(buf[32:40], f.Magic)
	return buf
}

// DecodeFooter parses a 40-byte Footer and validates its magic number.
func DecodeFooter(buf []byte) (Footer, error) {
	if len(buf) != FooterSize {
		return Footer{}, ErrInvalidMagic
	}
	magic := binary.BigEndian.Uint64(buf[32:40])
	if magic != MagicNumber {
		return Footer{}, ErrInvalidMagic
	}
	return Footer{
		Index: BlockHandle{
			Offset: binary.BigEndian.Uint64(buf[0:8]),
			Size:   binary.BigEndian.Uint64(buf[8:16]),
		},
		Bloom: BlockHandle{
			Offset: binary.BigEndian.Uint64(buf[16:24]),
			Size:   binary.BigEndian.Uint64(buf[24:32]),
		},
		Magic: magic,
	}, nil
}
