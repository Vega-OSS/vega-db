package gc

import (
	"bufio"
	"bytes"
	"fmt"
	"io"
	"os"

	"github.com/Vega-DB/vega/internal/vlog"
)

// SortedFile represents a compacted, key-sorted ValueLog file with an in-memory
// 4KB-block SparseIndex and bounded InlineCache.
type SortedFile struct {
	Path     string
	FileSize int64
	Sparse   []SparseEntry
	Cache    *InlineCache
}

// SortedWriter streams sorted records into a new SortedFile while building
// its SparseIndex and warming InlineCache for small values.
type SortedWriter struct {
	file            *os.File
	bw              *bufio.Writer
	path            string
	offset          int64
	sparse          *SparseIndexBuilder
	cache           *InlineCache
	inlineThreshold int
	lastKey         []byte
}

// NewSortedWriter creates a SortedWriter writing to path.
func NewSortedWriter(path string, blockBytes int64, cacheBytes int64, inlineThreshold int) (*SortedWriter, error) {
	f, err := os.OpenFile(path, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o644)
	if err != nil {
		return nil, fmt.Errorf("gc: create sorted file %s: %w", path, err)
	}
	return &SortedWriter{
		file:            f,
		bw:              bufio.NewWriterSize(f, 256*1024),
		path:            path,
		sparse:          NewSparseIndexBuilder(blockBytes),
		cache:           NewInlineCache(cacheBytes),
		inlineThreshold: inlineThreshold,
	}, nil
}

// Write appends a record in strictly ascending key order.
func (w *SortedWriter) Write(seqID uint64, key, value []byte) error {
	if w.lastKey != nil && bytes.Compare(key, w.lastKey) <= 0 {
		return fmt.Errorf("gc: sorted file keys out of order: %q <= %q", key, w.lastKey)
	}
	rec := vlog.Record{
		SeqID: seqID,
		Flags: vlog.FlagPut,
		Key:   key,
		Value: value,
	}
	enc := rec.Encode()
	n, err := w.bw.Write(enc)
	if err != nil {
		return fmt.Errorf("gc: write sorted entry: %w", err)
	}
	w.sparse.Observe(key, w.offset, int64(n))
	w.offset += int64(n)
	w.lastKey = append(w.lastKey[:0], key...)

	if w.inlineThreshold > 0 && len(value) <= w.inlineThreshold {
		w.cache.Put(string(key), value)
	}
	return nil
}

// Finish flushes, fsyncs, and closes the SortedWriter, returning a ready SortedFile.
func (w *SortedWriter) Finish() (*SortedFile, error) {
	if err := w.bw.Flush(); err != nil {
		_ = w.file.Close()
		return nil, fmt.Errorf("gc: flush sorted file: %w", err)
	}
	if err := w.file.Sync(); err != nil {
		_ = w.file.Close()
		return nil, fmt.Errorf("gc: sync sorted file: %w", err)
	}
	if err := w.file.Close(); err != nil {
		return nil, fmt.Errorf("gc: close sorted file: %w", err)
	}
	return &SortedFile{
		Path:     w.path,
		FileSize: w.offset,
		Sparse:   w.sparse.Build(),
		Cache:    w.cache,
	}, nil
}

// Abort closes and removes an incomplete SortedFile.
func (w *SortedWriter) Abort() {
	_ = w.file.Close()
	_ = os.Remove(w.path)
}

// OpenSortedFile scans an existing SortedFile on disk to rebuild its SparseIndex.
func OpenSortedFile(path string, blockBytes int64, cacheBytes int64) (*SortedFile, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, fmt.Errorf("gc: open sorted file %s: %w", path, err)
	}
	defer f.Close()

	builder := NewSparseIndexBuilder(blockBytes)
	rd := bufio.NewReaderSize(f, 512*1024)
	var offset int64
	for {
		rec, n, err := vlog.ReadRecord(rd)
		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, fmt.Errorf("gc: rebuild sparse index at %d: %w", offset, err)
		}
		builder.Observe(rec.Key, offset, n)
		offset += n
	}
	return &SortedFile{
		Path:     path,
		FileSize: offset,
		Sparse:   builder.Build(),
		Cache:    NewInlineCache(cacheBytes),
	}, nil
}

// Get looks up key in SortedFile using InlineCache first, then binary-searching
// SparseIndex and scanning the single matching block.
func (sf *SortedFile) Get(key []byte) ([]byte, bool, error) {
	if sf == nil {
		return nil, false, nil
	}
	if val, ok := sf.Cache.Get(string(key)); ok {
		return val, true, nil
	}
	start, end, ok := BlockRange(sf.Sparse, sf.FileSize, key)
	if !ok {
		return nil, false, nil
	}

	f, err := os.Open(sf.Path)
	if err != nil {
		return nil, false, err
	}
	defer f.Close()

	if _, err := f.Seek(start, io.SeekStart); err != nil {
		return nil, false, err
	}
	rd := bufio.NewReaderSize(io.LimitReader(f, end-start), 64*1024)
	for {
		rec, _, err := vlog.ReadRecord(rd)
		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, false, err
		}
		cmp := bytes.Compare(rec.Key, key)
		if cmp == 0 {
			return rec.Value, true, nil
		}
		if cmp > 0 {
			break
		}
	}
	return nil, false, nil
}

// Scan returns all entries in [startKey, endKey] sequentially from SortedFile.
func (sf *SortedFile) Scan(startKey, endKey []byte) ([]vlog.Record, error) {
	if sf == nil {
		return nil, nil
	}
	startOff, ok := FirstBlockAtOrAfter(sf.Sparse, sf.FileSize, startKey)
	if !ok {
		return nil, nil
	}

	f, err := os.Open(sf.Path)
	if err != nil {
		return nil, err
	}
	defer f.Close()

	if _, err := f.Seek(startOff, io.SeekStart); err != nil {
		return nil, err
	}
	rd := bufio.NewReaderSize(f, 256*1024)
	var out []vlog.Record
	for {
		rec, _, err := vlog.ReadRecord(rd)
		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, err
		}
		if len(startKey) > 0 && bytes.Compare(rec.Key, startKey) < 0 {
			continue
		}
		if len(endKey) > 0 && bytes.Compare(rec.Key, endKey) > 0 {
			break
		}
		out = append(out, rec)
	}
	return out, nil
}

// ScanAll streams all records in SortedFile in ascending key order.
func (sf *SortedFile) ScanAll(fn func(rec vlog.Record) error) error {
	if sf == nil {
		return nil
	}
	f, err := os.Open(sf.Path)
	if err != nil {
		return err
	}
	defer f.Close()

	rd := bufio.NewReaderSize(f, 512*1024)
	for {
		rec, _, err := vlog.ReadRecord(rd)
		if err == io.EOF {
			break
		}
		if err != nil {
			return err
		}
		if err := fn(rec); err != nil {
			return err
		}
	}
	return nil
}
