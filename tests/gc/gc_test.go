package gc_test

import (
	"bytes"
	"fmt"
	"path/filepath"
	"testing"

	"github.com/Vega-DB/vega/internal/gc"
)

func TestSortedFileWriteLookupAndScan(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "sorted_1.vlog")

	w, err := gc.NewSortedWriter(path, 512, 4096, 64)
	if err != nil {
		t.Fatalf("NewSortedWriter failed: %v", err)
	}

	const N = 100
	for i := 0; i < N; i++ {
		k := []byte(fmt.Sprintf("k-%04d", i))
		v := bytes.Repeat([]byte{byte('a' + i%26)}, 128)
		if err := w.Write(uint64(i+1), k, v); err != nil {
			t.Fatalf("Write %d failed: %v", i, err)
		}
	}
	sf, err := w.Finish()
	if err != nil {
		t.Fatalf("Finish failed: %v", err)
	}

	// Point lookup
	for i := 0; i < N; i++ {
		k := []byte(fmt.Sprintf("k-%04d", i))
		val, found, err := sf.Get(k)
		if err != nil || !found {
			t.Fatalf("Get(%s) failed: found=%v err=%v", k, found, err)
		}
		if len(val) != 128 || val[0] != byte('a'+i%26) {
			t.Fatalf("value mismatch at %s", k)
		}
	}

	// Range scan
	recs, err := sf.Scan([]byte("k-0020"), []byte("k-0029"))
	if err != nil {
		t.Fatalf("Scan failed: %v", err)
	}
	if len(recs) != 10 {
		t.Fatalf("expected 10 records in scan, got %d", len(recs))
	}

	// Reopen from disk (rebuild sparse index)
	sf2, err := gc.OpenSortedFile(path, 512, 4096)
	if err != nil {
		t.Fatalf("OpenSortedFile failed: %v", err)
	}
	val, found, err := sf2.Get([]byte("k-0077"))
	if err != nil || !found || len(val) != 128 {
		t.Fatalf("reopened Get failed: found=%v err=%v", found, err)
	}
}

func TestStateAtomicSaveAndLoad(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "kv_state.json")

	st := gc.State{
		Phase:           gc.PhaseDuringGC,
		Round:           2,
		ActiveVLog:      "vlog_2.log",
		ActiveLSMDir:    "lsm_2",
		OldVLog:         "vlog_1.log",
		OldLSMDir:       "lsm_1",
		SortedFile:      "sorted_1.log",
		SafeGCWatermark: 500,
		NextFileID:      3,
	}
	if err := gc.SaveState(path, st); err != nil {
		t.Fatalf("SaveState failed: %v", err)
	}
	loaded, ok, err := gc.LoadState(path)
	if err != nil || !ok {
		t.Fatalf("LoadState failed: ok=%v err=%v", ok, err)
	}
	if loaded != st {
		t.Fatalf("loaded state mismatch: got %+v, want %+v", loaded, st)
	}
}
