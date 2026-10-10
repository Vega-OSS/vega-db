package gc

import (
	"bytes"
	"sort"
)

const (
	// DefaultIndexBlockBytes is the default sparse index block granularity (4 KB),
	// matching Nezha's memory-vs-latency sweet spot.
	DefaultIndexBlockBytes = 4 * 1024
)

// SparseEntry records the minimum key and byte offset of a block in SortedFile.
type SparseEntry struct {
	MinKey []byte
	Offset int64
}

// SparseIndexBuilder constructs a SparseIndex while writing SortedFile sequentially.
type SparseIndexBuilder struct {
	entries    []SparseEntry
	blockBytes int64
	sinceLast  int64
	started    bool
}

// NewSparseIndexBuilder creates a builder with the given block size in bytes.
func NewSparseIndexBuilder(blockBytes int64) *SparseIndexBuilder {
	if blockBytes <= 0 {
		blockBytes = DefaultIndexBlockBytes
	}
	return &SparseIndexBuilder{blockBytes: blockBytes}
}

// Observe records a newly written entry at offset with encoded byte length size.
func (b *SparseIndexBuilder) Observe(key []byte, offset, size int64) {
	if !b.started || b.sinceLast >= b.blockBytes {
		kCopy := make([]byte, len(key))
		copy(kCopy, key)
		b.entries = append(b.entries, SparseEntry{
			MinKey: kCopy,
			Offset: offset,
		})
		b.sinceLast = 0
		b.started = true
	}
	b.sinceLast += size
}

// Build returns the completed sparse index slice.
func (b *SparseIndexBuilder) Build() []SparseEntry {
	return b.entries
}

// BlockRange returns the [start, end) byte range in SortedFile that may contain key.
// Returns ok=false if key is smaller than the first key in the file.
func BlockRange(entries []SparseEntry, fileSize int64, key []byte) (start, end int64, ok bool) {
	n := len(entries)
	if n == 0 {
		return 0, 0, false
	}
	i := sort.Search(n, func(j int) bool {
		return bytes.Compare(entries[j].MinKey, key) > 0
	}) - 1
	if i < 0 {
		return 0, 0, false
	}
	start = entries[i].Offset
	end = fileSize
	if i+1 < n {
		end = entries[i+1].Offset
	}
	return start, end, true
}

// FirstBlockAtOrAfter returns the starting offset of the first block that may
// contain keys >= startKey.
func FirstBlockAtOrAfter(entries []SparseEntry, fileSize int64, startKey []byte) (int64, bool) {
	if len(entries) == 0 {
		return 0, false
	}
	if len(startKey) == 0 {
		return entries[0].Offset, true
	}
	if start, _, ok := BlockRange(entries, fileSize, startKey); ok {
		return start, true
	}
	return entries[0].Offset, true
}
