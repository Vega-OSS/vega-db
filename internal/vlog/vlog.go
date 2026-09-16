package vlog

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"sync"
)

// ValueLog is an append-only value log file supporting concurrent pread lookups,
// torn-tail recovery, and SeqID-bounded truncation for speculative rollback.
type ValueLog struct {
	mu         sync.Mutex
	file       *os.File
	path       string
	fileID     uint64
	size       int64
	minSeqID   uint64
	maxSeqID   uint64
	syncAlways bool
	closed     bool
}

// Open opens or creates a ValueLog file at path. On open, any torn tail from an
// unclean shutdown is truncated and min/max SeqID metadata is recovered.
func Open(path string, fileID uint64, syncAlways bool) (*ValueLog, error) {
	f, err := os.OpenFile(path, os.O_CREATE|os.O_RDWR, 0o644)
	if err != nil {
		return nil, fmt.Errorf("vlog: open %s: %w", path, err)
	}

	vl := &ValueLog{
		file:       f,
		path:       path,
		fileID:     fileID,
		syncAlways: syncAlways,
	}

	if err := vl.recoverTailAndBounds(); err != nil {
		_ = f.Close()
		return nil, err
	}
	return vl, nil
}

func (vl *ValueLog) recoverTailAndBounds() error {
	if _, err := vl.file.Seek(0, io.SeekStart); err != nil {
		return fmt.Errorf("vlog: seek start: %w", err)
	}
	rd := bufio.NewReaderSize(vl.file, 64*1024)
	var validBytes int64

	for {
		rec, n, err := ReadRecord(rd)
		if err == io.EOF {
			break
		}
		if err == io.ErrUnexpectedEOF || err == ErrCorruptRecord || err == ErrInvalidFlags {
			if truncErr := vl.file.Truncate(validBytes); truncErr != nil {
				return fmt.Errorf("vlog: truncate torn tail at %d: %w", validBytes, truncErr)
			}
			_ = vl.file.Sync()
			break
		}
		if err != nil {
			return fmt.Errorf("vlog: recover read: %w", err)
		}
		if vl.minSeqID == 0 || rec.SeqID < vl.minSeqID {
			vl.minSeqID = rec.SeqID
		}
		if rec.SeqID > vl.maxSeqID {
			vl.maxSeqID = rec.SeqID
		}
		validBytes += n
	}

	vl.size = validBytes
	if _, err := vl.file.Seek(validBytes, io.SeekStart); err != nil {
		return fmt.Errorf("vlog: seek end: %w", err)
	}
	return nil
}

// Append writes a record to the end of the ValueLog and returns its Pointer.
func (vl *ValueLog) Append(seqID uint64, flags uint8, key, value []byte) (Pointer, error) {
	vl.mu.Lock()
	defer vl.mu.Unlock()
	if vl.closed {
		return Pointer{}, os.ErrClosed
	}

	rec := Record{
		SeqID: seqID,
		Flags: flags,
		Key:   key,
		Value: value,
	}
	encoded := rec.Encode()
	offset := vl.size

	n, err := vl.file.WriteAt(encoded, offset)
	if err != nil {
		return Pointer{}, fmt.Errorf("vlog: write at %d: %w", offset, err)
	}
	vl.size += int64(n)
	if vl.minSeqID == 0 || seqID < vl.minSeqID {
		vl.minSeqID = seqID
	}
	if seqID > vl.maxSeqID {
		vl.maxSeqID = seqID
	}

	if vl.syncAlways {
		if err := vl.file.Sync(); err != nil {
			return Pointer{}, fmt.Errorf("vlog: sync: %w", err)
		}
	}

	return Pointer{
		FileID: vl.fileID,
		Offset: offset,
		Size:   uint32(n),
		SeqID:  seqID,
	}, nil
}

// ReadAt reads and verifies the record at the given offset and byte size using pread.
// It is safe for concurrent use without holding vl.mu.
func (vl *ValueLog) ReadAt(offset int64, size uint32) (Record, error) {
	buf := make([]byte, size)
	n, err := vl.file.ReadAt(buf, offset)
	if err != nil && err != io.EOF {
		return Record{}, fmt.Errorf("vlog: readAt(%d, %d): %w", offset, size, err)
	}
	if uint32(n) < size {
		return Record{}, io.ErrUnexpectedEOF
	}
	return DecodeRecord(buf)
}

// ScanAll sequentially reads all valid records from the ValueLog, invoking fn
// with each record and its starting byte offset.
func (vl *ValueLog) ScanAll(fn func(rec Record, offset int64, size uint32) error) error {
	f, err := os.Open(vl.path)
	if err != nil {
		return fmt.Errorf("vlog: open for scan %s: %w", vl.path, err)
	}
	defer f.Close()

	rd := bufio.NewReaderSize(f, 256*1024)
	var offset int64
	for {
		rec, n, err := ReadRecord(rd)
		if err == io.EOF {
			break
		}
		if err != nil {
			return fmt.Errorf("vlog: scan at %d: %w", offset, err)
		}
		if err := fn(rec, offset, uint32(n)); err != nil {
			return err
		}
		offset += n
	}
	return nil
}

// TruncateAfterSeqID truncates any records with SeqID > maxValidSeqID.
// This supports speculative execution rollback when integrating Nezha consensus.
func (vl *ValueLog) TruncateAfterSeqID(maxValidSeqID uint64) error {
	vl.mu.Lock()
	defer vl.mu.Unlock()
	if vl.closed {
		return os.ErrClosed
	}
	if vl.maxSeqID <= maxValidSeqID {
		return nil
	}

	if _, err := vl.file.Seek(0, io.SeekStart); err != nil {
		return err
	}
	rd := bufio.NewReaderSize(vl.file, 64*1024)
	var cutOffset int64
	var newMax uint64
	var newMin uint64

	for {
		rec, n, err := ReadRecord(rd)
		if err == io.EOF {
			break
		}
		if err != nil {
			return err
		}
		if rec.SeqID > maxValidSeqID {
			break
		}
		if newMin == 0 || rec.SeqID < newMin {
			newMin = rec.SeqID
		}
		if rec.SeqID > newMax {
			newMax = rec.SeqID
		}
		cutOffset += n
	}

	if err := vl.file.Truncate(cutOffset); err != nil {
		return fmt.Errorf("vlog: truncate at %d: %w", cutOffset, err)
	}
	_ = vl.file.Sync()
	vl.size = cutOffset
	vl.minSeqID = newMin
	vl.maxSeqID = newMax
	return nil
}

// Sync flushes the ValueLog file to disk.
func (vl *ValueLog) Sync() error {
	vl.mu.Lock()
	defer vl.mu.Unlock()
	if vl.closed {
		return os.ErrClosed
	}
	return vl.file.Sync()
}

// FileID returns the numeric identifier of this ValueLog segment.
func (vl *ValueLog) FileID() uint64 { return vl.fileID }

// Path returns the filesystem path of this ValueLog file.
func (vl *ValueLog) Path() string { return vl.path }

// Size returns the current byte size of the ValueLog file.
func (vl *ValueLog) Size() int64 {
	vl.mu.Lock()
	defer vl.mu.Unlock()
	return vl.size
}

// MinSeqID returns the smallest SeqID stored in this ValueLog, or 0 if empty.
func (vl *ValueLog) MinSeqID() uint64 {
	vl.mu.Lock()
	defer vl.mu.Unlock()
	return vl.minSeqID
}

// MaxSeqID returns the largest SeqID stored in this ValueLog, or 0 if empty.
func (vl *ValueLog) MaxSeqID() uint64 {
	vl.mu.Lock()
	defer vl.mu.Unlock()
	return vl.maxSeqID
}

// Close syncs and closes the underlying file.
func (vl *ValueLog) Close() error {
	vl.mu.Lock()
	defer vl.mu.Unlock()
	if vl.closed {
		return nil
	}
	vl.closed = true
	_ = vl.file.Sync()
	return vl.file.Close()
}
