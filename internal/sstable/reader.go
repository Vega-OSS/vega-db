package sstable

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"os"
	"sort"

	"github.com/Vega-DB/vega/internal/bloom"
	"github.com/Vega-DB/vega/internal/encoding"
)

// Table is an immutable, read-only SSTable handle supporting concurrent Get
// and sorted range iteration.
type Table struct {
	file     *os.File
	path     string
	fileSize int64
	index    []IndexEntry
	bloom    *bloom.Filter
}

type kvPair struct {
	key []byte
	val []byte
}

// Open opens an SSTable file, validates its footer, and loads its index and Bloom filter.
func Open(path string) (*Table, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, fmt.Errorf("sstable: open %s: %w", path, err)
	}
	info, err := f.Stat()
	if err != nil {
		_ = f.Close()
		return nil, fmt.Errorf("sstable: stat %s: %w", path, err)
	}
	if info.Size() < FooterSize {
		_ = f.Close()
		return nil, ErrInvalidMagic
	}

	var ftrBuf [FooterSize]byte
	if _, err := f.ReadAt(ftrBuf[:], info.Size()-FooterSize); err != nil {
		_ = f.Close()
		return nil, fmt.Errorf("sstable: read footer: %w", err)
	}
	footer, err := DecodeFooter(ftrBuf[:])
	if err != nil {
		_ = f.Close()
		return nil, err
	}

	// Load and verify Index Block
	indexRaw, err := readVerifiedBlock(f, footer.Index)
	if err != nil {
		_ = f.Close()
		return nil, fmt.Errorf("sstable: index block: %w", err)
	}
	index, err := decodeIndexBlock(indexRaw)
	if err != nil {
		_ = f.Close()
		return nil, err
	}

	// Load and verify Bloom Block
	bloomRaw, err := readVerifiedBlock(f, footer.Bloom)
	if err != nil {
		_ = f.Close()
		return nil, fmt.Errorf("sstable: bloom block: %w", err)
	}
	bf, err := bloom.UnmarshalBinary(bloomRaw)
	if err != nil {
		_ = f.Close()
		return nil, fmt.Errorf("sstable: unmarshal bloom: %w", err)
	}

	return &Table{
		file:     f,
		path:     path,
		fileSize: info.Size(),
		index:    index,
		bloom:    bf,
	}, nil
}

func readVerifiedBlock(f *os.File, h BlockHandle) ([]byte, error) {
	if h.Size < 4 {
		return nil, ErrCorruptBlock
	}
	buf := make([]byte, h.Size)
	if _, err := f.ReadAt(buf, int64(h.Offset)); err != nil {
		return nil, err
	}
	payload := buf[:h.Size-4]
	expectedCRC := binary.BigEndian.Uint32(buf[h.Size-4:])
	if err := encoding.VerifyChecksum(payload, expectedCRC); err != nil {
		return nil, ErrCorruptBlock
	}
	return payload, nil
}

func decodeIndexBlock(data []byte) ([]IndexEntry, error) {
	if len(data) < 4 {
		return nil, ErrCorruptBlock
	}
	count := int(binary.BigEndian.Uint32(data[0:4]))
	pos := 4
	entries := make([]IndexEntry, 0, count)
	for i := 0; i < count; i++ {
		if pos+4 > len(data) {
			return nil, ErrCorruptBlock
		}
		kLen := int(binary.BigEndian.Uint32(data[pos : pos+4]))
		pos += 4
		if pos+kLen+16 > len(data) {
			return nil, ErrCorruptBlock
		}
		key := make([]byte, kLen)
		copy(key, data[pos:pos+kLen])
		pos += kLen
		offset := binary.BigEndian.Uint64(data[pos : pos+8])
		size := binary.BigEndian.Uint64(data[pos+8 : pos+16])
		pos += 16
		entries = append(entries, IndexEntry{
			MaxKey: key,
			Handle: BlockHandle{Offset: offset, Size: size},
		})
	}
	return entries, nil
}

func decodeDataBlock(payload []byte) ([]kvPair, error) {
	var pairs []kvPair
	pos := 0
	for pos < len(payload) {
		k, v, n, err := encoding.DecodeEntry(payload[pos:])
		if err != nil {
			return nil, err
		}
		kCopy := make([]byte, len(k))
		copy(kCopy, k)
		vCopy := make([]byte, len(v))
		copy(vCopy, v)
		pairs = append(pairs, kvPair{key: kCopy, val: vCopy})
		pos += n
	}
	return pairs, nil
}

// Get searches for key in the SSTable. Uses the Bloom filter first to avoid
// unnecessary disk I/O for non-existent keys.
func (t *Table) Get(key []byte) ([]byte, bool, error) {
	if len(t.index) == 0 {
		return nil, false, nil
	}
	if !t.bloom.MayContain(key) {
		return nil, false, nil
	}

	blockIdx := sort.Search(len(t.index), func(i int) bool {
		return bytes.Compare(t.index[i].MaxKey, key) >= 0
	})
	if blockIdx >= len(t.index) {
		return nil, false, nil
	}

	payload, err := readVerifiedBlock(t.file, t.index[blockIdx].Handle)
	if err != nil {
		return nil, false, err
	}
	pairs, err := decodeDataBlock(payload)
	if err != nil {
		return nil, false, err
	}
	idx := sort.Search(len(pairs), func(i int) bool {
		return bytes.Compare(pairs[i].key, key) >= 0
	})
	if idx < len(pairs) && bytes.Equal(pairs[idx].key, key) {
		return pairs[idx].val, true, nil
	}
	return nil, false, nil
}

// Path returns the SSTable file path.
func (t *Table) Path() string { return t.path }

// FileSize returns the SSTable byte size on disk.
func (t *Table) FileSize() int64 { return t.fileSize }

// MaxKey returns the largest key stored in the SSTable, or nil if empty.
func (t *Table) MaxKey() []byte {
	if len(t.index) == 0 {
		return nil
	}
	return t.index[len(t.index)-1].MaxKey
}

// Close closes the underlying file handle.
func (t *Table) Close() error {
	return t.file.Close()
}

// Iterator provides sorted sequential access over all entries in a Table.
type Iterator struct {
	table    *Table
	blockIdx int
	pairs    []kvPair
	pairIdx  int
	err      error
}

// NewIterator returns a new SSTable Iterator positioned before the first entry.
func (t *Table) NewIterator() *Iterator {
	return &Iterator{table: t, blockIdx: -1, pairIdx: -1}
}

func (it *Iterator) loadBlock(idx int) bool {
	if idx < 0 || idx >= len(it.table.index) {
		it.pairs = nil
		it.pairIdx = -1
		return false
	}
	payload, err := readVerifiedBlock(it.table.file, it.table.index[idx].Handle)
	if err != nil {
		it.err = err
		it.pairs = nil
		return false
	}
	pairs, err := decodeDataBlock(payload)
	if err != nil {
		it.err = err
		it.pairs = nil
		return false
	}
	it.blockIdx = idx
	it.pairs = pairs
	it.pairIdx = 0
	return len(pairs) > 0
}

// SeekToFirst positions the iterator at the smallest key in the table.
func (it *Iterator) SeekToFirst() {
	it.err = nil
	it.loadBlock(0)
}

// Seek positions the iterator at the first key >= target.
func (it *Iterator) Seek(target []byte) {
	it.err = nil
	if len(it.table.index) == 0 {
		it.pairs = nil
		return
	}
	bIdx := sort.Search(len(it.table.index), func(i int) bool {
		return bytes.Compare(it.table.index[i].MaxKey, target) >= 0
	})
	if bIdx >= len(it.table.index) {
		it.pairs = nil
		return
	}
	if !it.loadBlock(bIdx) {
		return
	}
	pIdx := sort.Search(len(it.pairs), func(i int) bool {
		return bytes.Compare(it.pairs[i].key, target) >= 0
	})
	if pIdx >= len(it.pairs) {
		it.loadBlock(bIdx + 1)
		return
	}
	it.pairIdx = pIdx
}

// Valid reports whether the iterator is positioned at a valid entry.
func (it *Iterator) Valid() bool {
	return it.err == nil && it.pairs != nil && it.pairIdx >= 0 && it.pairIdx < len(it.pairs)
}

// Next advances the iterator to the next entry.
func (it *Iterator) Next() {
	if !it.Valid() {
		return
	}
	it.pairIdx++
	if it.pairIdx >= len(it.pairs) {
		it.loadBlock(it.blockIdx + 1)
	}
}

// Key returns the current entry's key.
func (it *Iterator) Key() []byte {
	if !it.Valid() {
		return nil
	}
	return it.pairs[it.pairIdx].key
}

// Value returns the current entry's value.
func (it *Iterator) Value() []byte {
	if !it.Valid() {
		return nil
	}
	return it.pairs[it.pairIdx].val
}

// Err returns any I/O or checksum error encountered during iteration.
func (it *Iterator) Err() error {
	return it.err
}
