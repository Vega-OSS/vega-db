package sstable

import (
	"bufio"
	"bytes"
	"encoding/binary"
	"fmt"
	"os"

	"github.com/Vega-DB/vega/internal/bloom"
	"github.com/Vega-DB/vega/internal/encoding"
)

// Builder writes sorted key-value entries into an immutable SSTable file.
type Builder struct {
	file       *os.File
	bw         *bufio.Writer
	path       string
	blockBuf   []byte
	blockSize  int
	offset     uint64
	lastKey    []byte
	index      []IndexEntry
	bloom      *bloom.Filter
	entryCount uint64
	finished   bool
}

// NewBuilder creates a new SSTable builder writing to path.
func NewBuilder(path string, expectedKeys uint64, fpRate float64) (*Builder, error) {
	f, err := os.OpenFile(path, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o644)
	if err != nil {
		return nil, fmt.Errorf("sstable: create %s: %w", path, err)
	}
	if expectedKeys == 0 {
		expectedKeys = 256
	}
	return &Builder{
		file:      f,
		bw:        bufio.NewWriterSize(f, 64*1024),
		path:      path,
		blockSize: DefaultBlockSize,
		bloom:     bloom.New(expectedKeys, fpRate),
	}, nil
}

// Add appends a sorted key-value entry to the SSTable.
func (b *Builder) Add(key, value []byte) error {
	if b.lastKey != nil && bytes.Compare(key, b.lastKey) <= 0 {
		return ErrKeysNotSorted
	}
	b.bloom.Add(key)

	enc := encoding.EncodeEntry(key, value)
	b.blockBuf = append(b.blockBuf, enc...)
	b.lastKey = append(b.lastKey[:0], key...)
	b.entryCount++

	if len(b.blockBuf) >= b.blockSize {
		if err := b.flushBlock(); err != nil {
			return err
		}
	}
	return nil
}

func (b *Builder) flushBlock() error {
	if len(b.blockBuf) == 0 {
		return nil
	}
	crc := encoding.Checksum(b.blockBuf)
	var crcBuf [4]byte
	binary.BigEndian.PutUint32(crcBuf[:], crc)

	if _, err := b.bw.Write(b.blockBuf); err != nil {
		return fmt.Errorf("sstable: write block: %w", err)
	}
	if _, err := b.bw.Write(crcBuf[:]); err != nil {
		return fmt.Errorf("sstable: write block crc: %w", err)
	}

	written := uint64(len(b.blockBuf) + 4)
	maxKeyCopy := make([]byte, len(b.lastKey))
	copy(maxKeyCopy, b.lastKey)

	b.index = append(b.index, IndexEntry{
		MaxKey: maxKeyCopy,
		Handle: BlockHandle{
			Offset: b.offset,
			Size:   written,
		},
	})
	b.offset += written
	b.blockBuf = b.blockBuf[:0]
	return nil
}

// Finish flushes any remaining data block, writes the index block, bloom block,
// and footer, syncs to disk, and closes the file.
func (b *Builder) Finish() error {
	if b.finished {
		return nil
	}
	b.finished = true

	if err := b.flushBlock(); err != nil {
		_ = b.file.Close()
		return err
	}

	// Write Index Block: [count:4][entries...][crc:4]
	indexOffset := b.offset
	var indexBuf []byte
	var cntBuf [4]byte
	binary.BigEndian.PutUint32(cntBuf[:], uint32(len(b.index)))
	indexBuf = append(indexBuf, cntBuf[:]...)
	for _, ie := range b.index {
		var lenBuf [4]byte
		binary.BigEndian.PutUint32(lenBuf[:], uint32(len(ie.MaxKey)))
		indexBuf = append(indexBuf, lenBuf[:]...)
		indexBuf = append(indexBuf, ie.MaxKey...)
		var hBuf [16]byte
		binary.BigEndian.PutUint64(hBuf[0:8], ie.Handle.Offset)
		binary.BigEndian.PutUint64(hBuf[8:16], ie.Handle.Size)
		indexBuf = append(indexBuf, hBuf[:]...)
	}
	indexCRC := encoding.Checksum(indexBuf)
	var crcBuf [4]byte
	binary.BigEndian.PutUint32(crcBuf[:], indexCRC)
	indexBuf = append(indexBuf, crcBuf[:]...)

	if _, err := b.bw.Write(indexBuf); err != nil {
		_ = b.file.Close()
		return fmt.Errorf("sstable: write index: %w", err)
	}
	indexSize := uint64(len(indexBuf))
	b.offset += indexSize

	// Write Bloom Block: [bloomBytes...][crc:4]
	bloomOffset := b.offset
	bloomBytes, err := b.bloom.MarshalBinary()
	if err != nil {
		_ = b.file.Close()
		return err
	}
	bloomCRC := encoding.Checksum(bloomBytes)
	binary.BigEndian.PutUint32(crcBuf[:], bloomCRC)
	if _, err := b.bw.Write(bloomBytes); err != nil {
		_ = b.file.Close()
		return fmt.Errorf("sstable: write bloom: %w", err)
	}
	if _, err := b.bw.Write(crcBuf[:]); err != nil {
		_ = b.file.Close()
		return fmt.Errorf("sstable: write bloom crc: %w", err)
	}
	bloomSize := uint64(len(bloomBytes) + 4)
	b.offset += bloomSize

	// Write Footer
	footer := Footer{
		Index: BlockHandle{Offset: indexOffset, Size: indexSize},
		Bloom: BlockHandle{Offset: bloomOffset, Size: bloomSize},
		Magic: MagicNumber,
	}
	if _, err := b.bw.Write(footer.Encode()); err != nil {
		_ = b.file.Close()
		return fmt.Errorf("sstable: write footer: %w", err)
	}

	if err := b.bw.Flush(); err != nil {
		_ = b.file.Close()
		return fmt.Errorf("sstable: flush: %w", err)
	}
	if err := b.file.Sync(); err != nil {
		_ = b.file.Close()
		return fmt.Errorf("sstable: sync: %w", err)
	}
	return b.file.Close()
}

// Abort closes and removes a partially written SSTable on error.
func (b *Builder) Abort() {
	if !b.finished {
		b.finished = true
		_ = b.file.Close()
		_ = os.Remove(b.path)
	}
}

// EntryCount returns the number of keys added so far.
func (b *Builder) EntryCount() uint64 {
	return b.entryCount
}
