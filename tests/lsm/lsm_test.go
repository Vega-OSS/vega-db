package lsm_test

import (
	"bytes"
	"fmt"
	"testing"

	"github.com/Vega-DB/vega/internal/lsm"
	"github.com/Vega-DB/vega/internal/vlog"
)

func TestLSMPutGetFlushCompactAndRecover(t *testing.T) {
	dir := t.TempDir()
	opts := lsm.Options{
		Dir:                 dir,
		MemTableSize:        2048,
		L0CompactionTrigger: 3,
		SyncWAL:             false,
	}

	tree, err := lsm.Open(opts)
	if err != nil {
		t.Fatalf("Open failed: %v", err)
	}

	for i := uint64(1); i <= 150; i++ {
		k := []byte(fmt.Sprintf("key-%04d", i))
		if i%2 == 0 {
			if err := tree.PutInline(i, k, []byte(fmt.Sprintf("small-%d", i))); err != nil {
				t.Fatalf("PutInline %d failed: %v", i, err)
			}
		} else {
			ptr := vlog.Pointer{FileID: 1, Offset: int64(i * 100), Size: 4096, SeqID: i}
			if err := tree.PutPointer(i, k, ptr); err != nil {
				t.Fatalf("PutPointer %d failed: %v", i, err)
			}
		}
	}

	// Delete key-0010
	if err := tree.Delete(151, []byte("key-0010")); err != nil {
		t.Fatalf("Delete failed: %v", err)
	}

	// Verify Get
	dv, ok, err := tree.Get([]byte("key-0010"))
	if err != nil || !ok || dv.Tag != lsm.TagTombstone {
		t.Fatalf("expected tombstone for key-0010, got ok=%v tag=%v err=%v", ok, dv.Tag, err)
	}

	dv2, ok, err := tree.Get([]byte("key-0012"))
	if err != nil || !ok || dv2.Tag != lsm.TagInline || !bytes.Equal(dv2.Inline, []byte("small-12")) {
		t.Fatalf("expected inline small-12, got %+v ok=%v err=%v", dv2, ok, err)
	}

	// Verify Scan
	entries, err := tree.Scan([]byte("key-0005"), []byte("key-0015"))
	if err != nil {
		t.Fatalf("Scan failed: %v", err)
	}
	if len(entries) != 10 { // 5..15 minus deleted 10
		t.Fatalf("expected 10 entries in scan, got %d", len(entries))
	}

	// Close and reopen to verify WAL + SSTable recovery
	if err := tree.Close(); err != nil {
		t.Fatalf("Close failed: %v", err)
	}

	tree2, err := lsm.Open(opts)
	if err != nil {
		t.Fatalf("Reopen failed: %v", err)
	}
	defer tree2.Close()

	if tree2.MaxSeqID() != 151 {
		t.Fatalf("expected MaxSeqID=151 after recovery, got %d", tree2.MaxSeqID())
	}
	dv3, ok, err := tree2.Get([]byte("key-0149"))
	if err != nil || !ok || dv3.Tag != lsm.TagPointer || dv3.Pointer.Offset != 14900 {
		t.Fatalf("expected pointer offset 14900 after recovery, got %+v ok=%v err=%v", dv3, ok, err)
	}
}
