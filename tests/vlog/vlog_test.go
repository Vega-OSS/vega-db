package vlog_test

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"testing"

	"github.com/Vega-DB/vega/internal/vlog"
)

func TestValueLogAppendReadAndScan(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "0001.vlog")

	vl, err := vlog.Open(path, 1, false)
	if err != nil {
		t.Fatalf("Open failed: %v", err)
	}

	ptrs := make([]vlog.Pointer, 0, 20)
	for i := uint64(1); i <= 20; i++ {
		val := bytes.Repeat([]byte{byte('a' + i%26)}, 512)
		ptr, err := vl.Append(i, vlog.FlagPut, []byte(fmt.Sprintf("k-%03d", i)), val)
		if err != nil {
			t.Fatalf("Append %d failed: %v", i, err)
		}
		ptrs = append(ptrs, ptr)
	}

	if vl.MinSeqID() != 1 || vl.MaxSeqID() != 20 {
		t.Fatalf("unexpected seq bounds: min=%d max=%d", vl.MinSeqID(), vl.MaxSeqID())
	}

	// Verify Pointer encode/decode + ReadAt
	for i, p := range ptrs {
		enc := p.Encode()
		dec, err := vlog.DecodePointer(enc)
		if err != nil || dec != p {
			t.Fatalf("pointer roundtrip mismatch at %d: %v", i, err)
		}
		rec, err := vl.ReadAt(dec.Offset, dec.Size)
		if err != nil {
			t.Fatalf("ReadAt %d failed: %v", i, err)
		}
		if rec.SeqID != uint64(i+1) || len(rec.Value) != 512 {
			t.Fatalf("record mismatch at %d", i)
		}
	}

	// Verify ScanAll
	count := 0
	if err := vl.ScanAll(func(rec vlog.Record, offset int64, size uint32) error {
		count++
		return nil
	}); err != nil {
		t.Fatalf("ScanAll failed: %v", err)
	}
	if count != 20 {
		t.Fatalf("expected 20 scanned records, got %d", count)
	}
	_ = vl.Close()
}

func TestValueLogTruncateAfterSeqIDAndTornTail(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "rollback.vlog")

	vl, err := vlog.Open(path, 2, true)
	if err != nil {
		t.Fatalf("Open failed: %v", err)
	}
	for i := uint64(1); i <= 10; i++ {
		if _, err := vl.Append(i, vlog.FlagPut, []byte(fmt.Sprintf("k%d", i)), []byte("payload")); err != nil {
			t.Fatalf("Append %d failed: %v", i, err)
		}
	}

	// Simulate Nezha speculative rollback to commit-point SeqID=6
	if err := vl.TruncateAfterSeqID(6); err != nil {
		t.Fatalf("TruncateAfterSeqID failed: %v", err)
	}
	if vl.MaxSeqID() != 6 {
		t.Fatalf("expected MaxSeqID=6 after rollback, got %d", vl.MaxSeqID())
	}
	_ = vl.Close()

	// Append torn bytes and reopen
	f, err := os.OpenFile(path, os.O_WRONLY|os.O_APPEND, 0o644)
	if err != nil {
		t.Fatalf("open raw failed: %v", err)
	}
	_, _ = f.Write([]byte{1, 2, 3, 4, 5})
	_ = f.Close()

	vl2, err := vlog.Open(path, 2, false)
	if err != nil {
		t.Fatalf("reopen failed: %v", err)
	}
	defer vl2.Close()
	if vl2.MaxSeqID() != 6 {
		t.Fatalf("expected MaxSeqID=6 after torn tail recovery, got %d", vl2.MaxSeqID())
	}
}
