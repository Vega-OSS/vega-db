package wal

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"sync"
)

// SyncPolicy controls when WAL writes are flushed to durable storage via fsync.
type SyncPolicy int

const (
	// SyncAlways fsyncs every Append call.
	SyncAlways SyncPolicy = iota
	// SyncNever relies on OS page cache and explicit Sync/Close calls.
	SyncNever
)

// WAL is an append-only, crash-safe write-ahead log backed by a single file.
type WAL struct {
	mu         sync.Mutex
	file       *os.File
	path       string
	size       int64
	syncPolicy SyncPolicy
	closed     bool
}

// Open opens or creates a WAL file at path with the given sync policy.
func Open(path string, policy SyncPolicy) (*WAL, error) {
	f, err := os.OpenFile(path, os.O_CREATE|os.O_RDWR|os.O_APPEND, 0o644)
	if err != nil {
		return nil, fmt.Errorf("wal: open %s: %w", path, err)
	}
	info, err := f.Stat()
	if err != nil {
		_ = f.Close()
		return nil, fmt.Errorf("wal: stat %s: %w", path, err)
	}
	return &WAL{
		file:       f,
		path:       path,
		size:       info.Size(),
		syncPolicy: policy,
	}, nil
}

// Append writes a single Record to the WAL and optionally fsyncs it.
func (w *WAL) Append(rec Record) error {
	w.mu.Lock()
	defer w.mu.Unlock()
	if w.closed {
		return os.ErrClosed
	}

	encoded := rec.Encode()
	n, err := w.file.Write(encoded)
	if err != nil {
		return fmt.Errorf("wal: write: %w", err)
	}
	w.size += int64(n)

	if w.syncPolicy == SyncAlways {
		if err := w.file.Sync(); err != nil {
			return fmt.Errorf("wal: sync: %w", err)
		}
	}
	return nil
}

// Sync flushes OS buffers for the WAL file to disk.
func (w *WAL) Sync() error {
	w.mu.Lock()
	defer w.mu.Unlock()
	if w.closed {
		return os.ErrClosed
	}
	return w.file.Sync()
}

// Size returns the current byte size of the WAL file.
func (w *WAL) Size() int64 {
	w.mu.Lock()
	defer w.mu.Unlock()
	return w.size
}

// Path returns the filesystem path of the WAL file.
func (w *WAL) Path() string {
	return w.path
}

// Close syncs and closes the underlying WAL file.
func (w *WAL) Close() error {
	w.mu.Lock()
	defer w.mu.Unlock()
	if w.closed {
		return nil
	}
	w.closed = true
	_ = w.file.Sync()
	return w.file.Close()
}

// Replay reads all valid records from the WAL file at path.
// If a half-written or corrupt tail record is found (e.g. due to a crash),
// Replay truncates the file to the last valid record boundary and returns
// all intact records up to that point.
func Replay(path string) ([]Record, error) {
	f, err := os.OpenFile(path, os.O_RDWR, 0o644)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, nil
		}
		return nil, fmt.Errorf("wal: open for replay %s: %w", path, err)
	}
	defer f.Close()

	rd := bufio.NewReaderSize(f, 64*1024)
	var records []Record
	var validBytes int64

	for {
		rec, n, err := ReadRecord(rd)
		if err == io.EOF {
			break
		}
		if err == io.ErrUnexpectedEOF || err == ErrCorruptRecord || err == ErrInvalidRecordType {
			// Torn tail from crash: truncate to last valid boundary.
			if truncErr := f.Truncate(validBytes); truncErr != nil {
				return nil, fmt.Errorf("wal: truncate torn tail at %d: %w", validBytes, truncErr)
			}
			_ = f.Sync()
			break
		}
		if err != nil {
			return nil, fmt.Errorf("wal: replay read: %w", err)
		}
		records = append(records, rec)
		validBytes += n
	}

	return records, nil
}
