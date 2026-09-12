package memtable_test

import (
	"bytes"
	"fmt"
	"math/rand"
	"testing"

	"github.com/Vega-DB/vega/internal/memtable"
)

func TestSkipList_New(t *testing.T) {
	sl := memtable.NewSkipList()
	if sl == nil {
		t.Fatalf("expected non-nil SkipList from NewSkipList()")
	}
	if sl.Len() != 0 {
		t.Errorf("expected Len() == 0, got %d", sl.Len())
	}
	if sl.SizeBytes() != 0 {
		t.Errorf("expected SizeBytes() == 0, got %d", sl.SizeBytes())
	}
	if sl.MaxLevel() != memtable.DefaultMaxLevel {
		t.Errorf("expected MaxLevel() == %d, got %d", memtable.DefaultMaxLevel, sl.MaxLevel())
	}
}

func TestSkipList_Insert_Single(t *testing.T) {
	sl := memtable.NewSkipList()
	key := []byte("user:1001")
	val := []byte("Arjun")

	sl.Insert(key, val)

	if sl.Len() != 1 {
		t.Errorf("expected Len() == 1, got %d", sl.Len())
	}
	expectedSize := uint64(len(key) + len(val))
	if sl.SizeBytes() != expectedSize {
		t.Errorf("expected SizeBytes() == %d, got %d", expectedSize, sl.SizeBytes())
	}
}

func TestSkipList_Insert_Multiple_Sorted(t *testing.T) {
	sl := memtable.NewSkipList()
	entries := []struct {
		k string
		v string
	}{
		{"k30", "v30"},
		{"k10", "v10"},
		{"k20", "v20"},
		{"k05", "v05"},
		{"k40", "v40"},
	}

	for _, e := range entries {
		sl.Insert([]byte(e.k), []byte(e.v))
	}

	if sl.Len() != int64(len(entries)) {
		t.Errorf("expected Len() == %d, got %d", len(entries), sl.Len())
	}
}

func TestSkipList_Insert_Overwrite(t *testing.T) {
	sl := memtable.NewSkipList()
	key := []byte("key1")
	val1 := []byte("value_original")
	val2 := []byte("value_updated")

	sl.Insert(key, val1)
	if sl.Len() != 1 {
		t.Fatalf("expected Len() == 1, got %d", sl.Len())
	}
	size1 := sl.SizeBytes()

	// Overwrite key1
	sl.Insert(key, val2)
	if sl.Len() != 1 {
		t.Errorf("overwrite changed Len(): expected 1, got %d", sl.Len())
	}

	size2 := sl.SizeBytes()
	expectedSize2 := uint64(len(key) + len(val2))
	if size2 != expectedSize2 {
		t.Errorf("expected SizeBytes() after overwrite == %d, got %d (was %d)", expectedSize2, size2, size1)
	}
}

func TestSkipList_Insert_EdgeCases(t *testing.T) {
	sl := memtable.NewSkipList()

	t.Run("empty key and empty value", func(t *testing.T) {
		sl.Insert([]byte(""), []byte(""))
		if sl.Len() != 1 {
			t.Errorf("expected Len() == 1 after inserting empty key/value, got %d", sl.Len())
		}
	})

	t.Run("large key and large value", func(t *testing.T) {
		largeKey := bytes.Repeat([]byte("K"), 1024)
		largeVal := bytes.Repeat([]byte("V"), 100*1024)
		sl.Insert(largeKey, largeVal)
		if sl.Len() != 2 {
			t.Errorf("expected Len() == 2 after inserting large key/value, got %d", sl.Len())
		}
	})
}

func TestSkipList_Insert_1000Random_Keys(t *testing.T) {
	sl := memtable.NewSkipList()
	n := 1000
	r := rand.New(rand.NewSource(42))

	for i := 0; i < n; i++ {
		key := []byte(fmt.Sprintf("key_%06d", r.Intn(100000)))
		val := []byte(fmt.Sprintf("val_%d", i))
		sl.Insert(key, val)
	}

	if sl.Len() <= 0 {
		t.Errorf("expected Len() > 0 after inserting 1000 keys, got %d", sl.Len())
	}
}
