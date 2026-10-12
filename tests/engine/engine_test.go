package engine_test

import (
	"bytes"
	"context"
	"fmt"
	"testing"

	"github.com/Vega-DB/vega/internal/engine"
	"github.com/Vega-DB/vega/internal/gc"
)

func TestEnginePutGetDeleteScanAndMultiRoundGC(t *testing.T) {
	dir := t.TempDir()
	cfg := engine.DefaultConfig(dir)
	cfg.InlineThreshold = 64
	cfg.GCThresholdBytes = 16 * 1024 // 16 KB to trigger multiple GC rounds
	cfg.MemTableSize = 4 * 1024

	eng, err := engine.Open(cfg)
	if err != nil {
		t.Fatalf("Open failed: %v", err)
	}
	ctx := context.Background()

	// Round 1 writes (mix of inline small values and vLog large values)
	for i := 0; i < 60; i++ {
		k := []byte(fmt.Sprintf("key-%04d", i))
		var v []byte
		if i%3 == 0 {
			v = []byte(fmt.Sprintf("tiny-%d", i))
		} else {
			v = bytes.Repeat([]byte{byte('A' + i%26)}, 512)
		}
		if err := eng.Put(ctx, k, v); err != nil {
			t.Fatalf("Put %d failed: %v", i, err)
		}
	}
	eng.WaitGC()

	// Overwrite some keys & delete key-0005, then trigger another GC round
	for i := 0; i < 30; i++ {
		k := []byte(fmt.Sprintf("key-%04d", i))
		v := bytes.Repeat([]byte{byte('Z' - i%26)}, 512)
		if err := eng.Put(ctx, k, v); err != nil {
			t.Fatalf("Overwrite %d failed: %v", i, err)
		}
	}
	if err := eng.Delete(ctx, []byte("key-0005")); err != nil {
		t.Fatalf("Delete failed: %v", err)
	}
	if err := eng.TriggerGC(); err != nil && err != engine.ErrGCInProgress {
		t.Fatalf("TriggerGC failed: %v", err)
	}
	eng.WaitGC()

	st := eng.Stats()
	if st.Phase != gc.PhasePostGC || st.GCRound < 1 {
		t.Fatalf("expected PostGC with >=1 round, got phase=%s round=%d", st.Phase, st.GCRound)
	}

	// Deleted key must return ErrKeyNotFound
	if _, err := eng.Get(ctx, []byte("key-0005")); err != engine.ErrKeyNotFound {
		t.Fatalf("expected ErrKeyNotFound for deleted key, got %v", err)
	}

	// Overwritten key must return new value
	got, err := eng.Get(ctx, []byte("key-0010"))
	if err != nil || len(got) != 512 || got[0] != byte('Z'-10%26) {
		t.Fatalf("unexpected Get(key-0010): err=%v len=%d", err, len(got))
	}

	// Scan range
	items, err := eng.Scan(ctx, []byte("key-0000"), []byte("key-0010"))
	if err != nil {
		t.Fatalf("Scan failed: %v", err)
	}
	if len(items) != 10 { // 0..10 minus deleted 5
		t.Fatalf("expected 10 items in scan, got %d", len(items))
	}

	// Reopen and verify crash recovery
	if err := eng.Close(); err != nil {
		t.Fatalf("Close failed: %v", err)
	}

	eng2, err := engine.Open(cfg)
	if err != nil {
		t.Fatalf("Reopen failed: %v", err)
	}
	defer eng2.Close()

	got2, err := eng2.Get(ctx, []byte("key-0010"))
	if err != nil || len(got2) != 512 || got2[0] != byte('Z'-10%26) {
		t.Fatalf("reopen Get(key-0010) failed: err=%v", err)
	}
	if _, err := eng2.Get(ctx, []byte("key-0005")); err != engine.ErrKeyNotFound {
		t.Fatalf("reopen expected ErrKeyNotFound for key-0005, got %v", err)
	}
}

func TestEngineWatermarkAndRollbackHook(t *testing.T) {
	dir := t.TempDir()
	cfg := engine.DefaultConfig(dir)
	cfg.AutoCommitWatermark = false // Simulate Nezha consensus driving commit-point
	cfg.GCThresholdBytes = 0        // Manual GC

	eng, err := engine.Open(cfg)
	if err != nil {
		t.Fatalf("Open failed: %v", err)
	}
	defer eng.Close()
	ctx := context.Background()

	for i := 0; i < 5; i++ {
		if err := eng.Put(ctx, []byte(fmt.Sprintf("k%d", i)), bytes.Repeat([]byte("x"), 512)); err != nil {
			t.Fatalf("Put %d failed: %v", i, err)
		}
	}
	eng.SetCommitPoint(3)

	// GC must refuse while uncommitted entries (> commitPoint) are in activeVLog
	if err := eng.TriggerGC(); err != engine.ErrWatermarkViolation {
		t.Fatalf("expected ErrWatermarkViolation on GC, got %v", err)
	}

	// Rollback past commitPoint must fail
	if err := eng.RollbackTo(2); err != engine.ErrWatermarkViolation {
		t.Fatalf("expected ErrWatermarkViolation on RollbackTo(2), got %v", err)
	}

	// Rollback to commitPoint=3 must succeed
	if err := eng.RollbackTo(3); err != nil {
		t.Fatalf("RollbackTo(3) failed: %v", err)
	}
	if eng.LatestSeqID() != 3 {
		t.Fatalf("expected LatestSeqID=3, got %d", eng.LatestSeqID())
	}
}
