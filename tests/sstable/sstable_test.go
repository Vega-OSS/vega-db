package sstable_test

import (
	"bytes"
	"fmt"
	"path/filepath"
	"testing"

	"github.com/Vega-DB/vega/internal/sstable"
)

func TestSSTableBuildGetAndIterate(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "0001.sst")

	b, err := sstable.NewBuilder(path, 500, 0.01)
	if err != nil {
		t.Fatalf("NewBuilder failed: %v", err)
	}

	const N = 500
	for i := 0; i < N; i++ {
		k := []byte(fmt.Sprintf("key-%05d", i))
		v := bytes.Repeat([]byte{byte('A' + i%26)}, 64)
		if err := b.Add(k, v); err != nil {
			t.Fatalf("Add %d failed: %v", i, err)
		}
	}
	if err := b.Finish(); err != nil {
		t.Fatalf("Finish failed: %v", err)
	}

	tbl, err := sstable.Open(path)
	if err != nil {
		t.Fatalf("Open failed: %v", err)
	}
	defer tbl.Close()

	// Point lookups
	for i := 0; i < N; i++ {
		k := []byte(fmt.Sprintf("key-%05d", i))
		v, found, err := tbl.Get(k)
		if err != nil || !found {
			t.Fatalf("Get(%s) failed: found=%v err=%v", k, found, err)
		}
		if len(v) != 64 || v[0] != byte('A'+i%26) {
			t.Fatalf("value mismatch for %s", k)
		}
	}

	// Missing key
	if _, found, err := tbl.Get([]byte("key-99999")); err != nil || found {
		t.Fatalf("expected not found for missing key")
	}

	// Full iteration
	it := tbl.NewIterator()
	it.SeekToFirst()
	count := 0
	for ; it.Valid(); it.Next() {
		expectedKey := []byte(fmt.Sprintf("key-%05d", count))
		if !bytes.Equal(it.Key(), expectedKey) {
			t.Fatalf("iter key mismatch at %d: got %s", count, it.Key())
		}
		count++
	}
	if it.Err() != nil {
		t.Fatalf("iterator error: %v", it.Err())
	}
	if count != N {
		t.Fatalf("expected %d iterated keys, got %d", N, count)
	}

	// Seek
	it.Seek([]byte("key-00250"))
	if !it.Valid() || !bytes.Equal(it.Key(), []byte("key-00250")) {
		t.Fatalf("Seek failed: got %s", it.Key())
	}
}

func TestSSTableRejectsUnsortedKeys(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "unsorted.sst")
	b, err := sstable.NewBuilder(path, 10, 0.01)
	if err != nil {
		t.Fatalf("NewBuilder failed: %v", err)
	}
	if err := b.Add([]byte("b"), []byte("1")); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if err := b.Add([]byte("a"), []byte("2")); err != sstable.ErrKeysNotSorted {
		t.Fatalf("expected ErrKeysNotSorted, got %v", err)
	}
	b.Abort()
}
