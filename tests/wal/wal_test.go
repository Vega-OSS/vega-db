package wal_test

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"testing"

	"github.com/Vega-DB/vega/internal/wal"
)

func TestWALAppendAndReplay(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "test.wal")

	w, err := wal.Open(path, wal.SyncAlways)
	if err != nil {
		t.Fatalf("Open failed: %v", err)
	}

	for i := uint64(1); i <= 50; i++ {
		recType := wal.RecordPut
		var val []byte
		if i%5 == 0 {
			recType = wal.RecordDelete
		} else {
			val = []byte(fmt.Sprintf("value-%d", i))
		}
		if err := w.Append(wal.Record{
			SeqID: i,
			Type:  recType,
			Key:   []byte(fmt.Sprintf("key-%03d", i)),
			Value: val,
		}); err != nil {
			t.Fatalf("Append %d failed: %v", i, err)
		}
	}
	if err := w.Close(); err != nil {
		t.Fatalf("Close failed: %v", err)
	}

	recs, err := wal.Replay(path)
	if err != nil {
		t.Fatalf("Replay failed: %v", err)
	}
	if len(recs) != 50 {
		t.Fatalf("expected 50 records, got %d", len(recs))
	}
	for i, r := range recs {
		if r.SeqID != uint64(i+1) {
			t.Fatalf("seq mismatch at %d: got %d", i, r.SeqID)
		}
		if (i+1)%5 == 0 {
			if r.Type != wal.RecordDelete {
				t.Fatalf("expected delete at %d", i)
			}
		} else {
			expectedVal := []byte(fmt.Sprintf("value-%d", i+1))
			if !bytes.Equal(r.Value, expectedVal) {
				t.Fatalf("value mismatch at %d: got %q", i, r.Value)
			}
		}
	}
}

func TestWALTornTailRecovery(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "torn.wal")

	w, err := wal.Open(path, wal.SyncNever)
	if err != nil {
		t.Fatalf("Open failed: %v", err)
	}
	for i := uint64(1); i <= 5; i++ {
		if err := w.Append(wal.Record{
			SeqID: i,
			Type:  wal.RecordPut,
			Key:   []byte("k"),
			Value: []byte("v"),
		}); err != nil {
			t.Fatalf("Append failed: %v", err)
		}
	}
	validSize := w.Size()
	_ = w.Close()

	// Append partial garbage bytes to simulate mid-write crash.
	f, err := os.OpenFile(path, os.O_WRONLY|os.O_APPEND, 0o644)
	if err != nil {
		t.Fatalf("open raw failed: %v", err)
	}
	_, _ = f.Write([]byte{0xde, 0xad, 0xbe, 0xef, 0x00, 0x01, 0x02})
	_ = f.Close()

	recs, err := wal.Replay(path)
	if err != nil {
		t.Fatalf("Replay failed: %v", err)
	}
	if len(recs) != 5 {
		t.Fatalf("expected 5 intact records, got %d", len(recs))
	}

	info, err := os.Stat(path)
	if err != nil {
		t.Fatalf("Stat failed: %v", err)
	}
	if info.Size() != validSize {
		t.Fatalf("expected file truncated to %d, got %d", validSize, info.Size())
	}
}
