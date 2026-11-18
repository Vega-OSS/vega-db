package lsm_test

import (
	"fmt"
	"testing"

	"github.com/Vega-DB/vega/internal/lsm"
)

func TestLSMEdgeCase_01(t *testing.T) {
	tr, err := lsm.Open(lsm.Options{Dir: t.TempDir(), MemTableSize: 1024, L0CompactionTrigger: 2})
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	defer tr.Close()
	for j := 1; j <= 6; j++ {
		k := []byte(fmt.Sprintf("lk-%04d", j))
		if err := tr.PutInline(uint64(j), k, []byte("inline")); err != nil {
			t.Fatalf("PutInline: %v", err)
		}
	}
	if err := tr.Flush(); err != nil {
		t.Fatalf("Flush: %v", err)
	}
	if _, ok, err := tr.Get([]byte("lk-0001")); err != nil || !ok {
		t.Fatalf("Get failed: ok=%v err=%v", ok, err)
	}
}

func TestLSMEdgeCase_02(t *testing.T) {
	tr, err := lsm.Open(lsm.Options{Dir: t.TempDir(), MemTableSize: 1024, L0CompactionTrigger: 2})
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	defer tr.Close()
	for j := 1; j <= 7; j++ {
		k := []byte(fmt.Sprintf("lk-%04d", j))
		if err := tr.PutInline(uint64(j), k, []byte("inline")); err != nil {
			t.Fatalf("PutInline: %v", err)
		}
	}
	if err := tr.Flush(); err != nil {
		t.Fatalf("Flush: %v", err)
	}
	if _, ok, err := tr.Get([]byte("lk-0001")); err != nil || !ok {
		t.Fatalf("Get failed: ok=%v err=%v", ok, err)
	}
}

func TestLSMEdgeCase_03(t *testing.T) {
	tr, err := lsm.Open(lsm.Options{Dir: t.TempDir(), MemTableSize: 1024, L0CompactionTrigger: 2})
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	defer tr.Close()
	for j := 1; j <= 8; j++ {
		k := []byte(fmt.Sprintf("lk-%04d", j))
		if err := tr.PutInline(uint64(j), k, []byte("inline")); err != nil {
			t.Fatalf("PutInline: %v", err)
		}
	}
	if err := tr.Flush(); err != nil {
		t.Fatalf("Flush: %v", err)
	}
	if _, ok, err := tr.Get([]byte("lk-0001")); err != nil || !ok {
		t.Fatalf("Get failed: ok=%v err=%v", ok, err)
	}
}

func TestLSMEdgeCase_04(t *testing.T) {
	tr, err := lsm.Open(lsm.Options{Dir: t.TempDir(), MemTableSize: 1024, L0CompactionTrigger: 2})
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	defer tr.Close()
	for j := 1; j <= 9; j++ {
		k := []byte(fmt.Sprintf("lk-%04d", j))
		if err := tr.PutInline(uint64(j), k, []byte("inline")); err != nil {
			t.Fatalf("PutInline: %v", err)
		}
	}
	if err := tr.Flush(); err != nil {
		t.Fatalf("Flush: %v", err)
	}
	if _, ok, err := tr.Get([]byte("lk-0001")); err != nil || !ok {
		t.Fatalf("Get failed: ok=%v err=%v", ok, err)
	}
}

func TestLSMEdgeCase_05(t *testing.T) {
	tr, err := lsm.Open(lsm.Options{Dir: t.TempDir(), MemTableSize: 1024, L0CompactionTrigger: 2})
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	defer tr.Close()
	for j := 1; j <= 10; j++ {
		k := []byte(fmt.Sprintf("lk-%04d", j))
		if err := tr.PutInline(uint64(j), k, []byte("inline")); err != nil {
			t.Fatalf("PutInline: %v", err)
		}
	}
	if err := tr.Flush(); err != nil {
		t.Fatalf("Flush: %v", err)
	}
	if _, ok, err := tr.Get([]byte("lk-0001")); err != nil || !ok {
		t.Fatalf("Get failed: ok=%v err=%v", ok, err)
	}
}

func TestLSMEdgeCase_06(t *testing.T) {
	tr, err := lsm.Open(lsm.Options{Dir: t.TempDir(), MemTableSize: 1024, L0CompactionTrigger: 2})
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	defer tr.Close()
	for j := 1; j <= 11; j++ {
		k := []byte(fmt.Sprintf("lk-%04d", j))
		if err := tr.PutInline(uint64(j), k, []byte("inline")); err != nil {
			t.Fatalf("PutInline: %v", err)
		}
	}
	if err := tr.Flush(); err != nil {
		t.Fatalf("Flush: %v", err)
	}
	if _, ok, err := tr.Get([]byte("lk-0001")); err != nil || !ok {
		t.Fatalf("Get failed: ok=%v err=%v", ok, err)
	}
}

func TestLSMEdgeCase_07(t *testing.T) {
	tr, err := lsm.Open(lsm.Options{Dir: t.TempDir(), MemTableSize: 1024, L0CompactionTrigger: 2})
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	defer tr.Close()
	for j := 1; j <= 12; j++ {
		k := []byte(fmt.Sprintf("lk-%04d", j))
		if err := tr.PutInline(uint64(j), k, []byte("inline")); err != nil {
			t.Fatalf("PutInline: %v", err)
		}
	}
	if err := tr.Flush(); err != nil {
		t.Fatalf("Flush: %v", err)
	}
	if _, ok, err := tr.Get([]byte("lk-0001")); err != nil || !ok {
		t.Fatalf("Get failed: ok=%v err=%v", ok, err)
	}
}

func TestLSMEdgeCase_08(t *testing.T) {
	tr, err := lsm.Open(lsm.Options{Dir: t.TempDir(), MemTableSize: 1024, L0CompactionTrigger: 2})
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	defer tr.Close()
	for j := 1; j <= 13; j++ {
		k := []byte(fmt.Sprintf("lk-%04d", j))
		if err := tr.PutInline(uint64(j), k, []byte("inline")); err != nil {
			t.Fatalf("PutInline: %v", err)
		}
	}
	if err := tr.Flush(); err != nil {
		t.Fatalf("Flush: %v", err)
	}
	if _, ok, err := tr.Get([]byte("lk-0001")); err != nil || !ok {
		t.Fatalf("Get failed: ok=%v err=%v", ok, err)
	}
}

func TestLSMEdgeCase_09(t *testing.T) {
	tr, err := lsm.Open(lsm.Options{Dir: t.TempDir(), MemTableSize: 1024, L0CompactionTrigger: 2})
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	defer tr.Close()
	for j := 1; j <= 14; j++ {
		k := []byte(fmt.Sprintf("lk-%04d", j))
		if err := tr.PutInline(uint64(j), k, []byte("inline")); err != nil {
			t.Fatalf("PutInline: %v", err)
		}
	}
	if err := tr.Flush(); err != nil {
		t.Fatalf("Flush: %v", err)
	}
	if _, ok, err := tr.Get([]byte("lk-0001")); err != nil || !ok {
		t.Fatalf("Get failed: ok=%v err=%v", ok, err)
	}
}

func TestLSMEdgeCase_10(t *testing.T) {
	tr, err := lsm.Open(lsm.Options{Dir: t.TempDir(), MemTableSize: 1024, L0CompactionTrigger: 2})
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	defer tr.Close()
	for j := 1; j <= 15; j++ {
		k := []byte(fmt.Sprintf("lk-%04d", j))
		if err := tr.PutInline(uint64(j), k, []byte("inline")); err != nil {
			t.Fatalf("PutInline: %v", err)
		}
	}
	if err := tr.Flush(); err != nil {
		t.Fatalf("Flush: %v", err)
	}
	if _, ok, err := tr.Get([]byte("lk-0001")); err != nil || !ok {
		t.Fatalf("Get failed: ok=%v err=%v", ok, err)
	}
}

func TestLSMEdgeCase_11(t *testing.T) {
	tr, err := lsm.Open(lsm.Options{Dir: t.TempDir(), MemTableSize: 1024, L0CompactionTrigger: 2})
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	defer tr.Close()
	for j := 1; j <= 16; j++ {
		k := []byte(fmt.Sprintf("lk-%04d", j))
		if err := tr.PutInline(uint64(j), k, []byte("inline")); err != nil {
			t.Fatalf("PutInline: %v", err)
		}
	}
	if err := tr.Flush(); err != nil {
		t.Fatalf("Flush: %v", err)
	}
	if _, ok, err := tr.Get([]byte("lk-0001")); err != nil || !ok {
		t.Fatalf("Get failed: ok=%v err=%v", ok, err)
	}
}

func TestLSMEdgeCase_12(t *testing.T) {
	tr, err := lsm.Open(lsm.Options{Dir: t.TempDir(), MemTableSize: 1024, L0CompactionTrigger: 2})
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	defer tr.Close()
	for j := 1; j <= 17; j++ {
		k := []byte(fmt.Sprintf("lk-%04d", j))
		if err := tr.PutInline(uint64(j), k, []byte("inline")); err != nil {
			t.Fatalf("PutInline: %v", err)
		}
	}
	if err := tr.Flush(); err != nil {
		t.Fatalf("Flush: %v", err)
	}
	if _, ok, err := tr.Get([]byte("lk-0001")); err != nil || !ok {
		t.Fatalf("Get failed: ok=%v err=%v", ok, err)
	}
}

func TestLSMEdgeCase_13(t *testing.T) {
	tr, err := lsm.Open(lsm.Options{Dir: t.TempDir(), MemTableSize: 1024, L0CompactionTrigger: 2})
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	defer tr.Close()
	for j := 1; j <= 18; j++ {
		k := []byte(fmt.Sprintf("lk-%04d", j))
		if err := tr.PutInline(uint64(j), k, []byte("inline")); err != nil {
			t.Fatalf("PutInline: %v", err)
		}
	}
	if err := tr.Flush(); err != nil {
		t.Fatalf("Flush: %v", err)
	}
	if _, ok, err := tr.Get([]byte("lk-0001")); err != nil || !ok {
		t.Fatalf("Get failed: ok=%v err=%v", ok, err)
	}
}

func TestLSMEdgeCase_14(t *testing.T) {
	tr, err := lsm.Open(lsm.Options{Dir: t.TempDir(), MemTableSize: 1024, L0CompactionTrigger: 2})
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	defer tr.Close()
	for j := 1; j <= 19; j++ {
		k := []byte(fmt.Sprintf("lk-%04d", j))
		if err := tr.PutInline(uint64(j), k, []byte("inline")); err != nil {
			t.Fatalf("PutInline: %v", err)
		}
	}
	if err := tr.Flush(); err != nil {
		t.Fatalf("Flush: %v", err)
	}
	if _, ok, err := tr.Get([]byte("lk-0001")); err != nil || !ok {
		t.Fatalf("Get failed: ok=%v err=%v", ok, err)
	}
}

func TestLSMEdgeCase_15(t *testing.T) {
	tr, err := lsm.Open(lsm.Options{Dir: t.TempDir(), MemTableSize: 1024, L0CompactionTrigger: 2})
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	defer tr.Close()
	for j := 1; j <= 20; j++ {
		k := []byte(fmt.Sprintf("lk-%04d", j))
		if err := tr.PutInline(uint64(j), k, []byte("inline")); err != nil {
			t.Fatalf("PutInline: %v", err)
		}
	}
	if err := tr.Flush(); err != nil {
		t.Fatalf("Flush: %v", err)
	}
	if _, ok, err := tr.Get([]byte("lk-0001")); err != nil || !ok {
		t.Fatalf("Get failed: ok=%v err=%v", ok, err)
	}
}

func TestLSMEdgeCase_16(t *testing.T) {
	tr, err := lsm.Open(lsm.Options{Dir: t.TempDir(), MemTableSize: 1024, L0CompactionTrigger: 2})
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	defer tr.Close()
	for j := 1; j <= 21; j++ {
		k := []byte(fmt.Sprintf("lk-%04d", j))
		if err := tr.PutInline(uint64(j), k, []byte("inline")); err != nil {
			t.Fatalf("PutInline: %v", err)
		}
	}
	if err := tr.Flush(); err != nil {
		t.Fatalf("Flush: %v", err)
	}
	if _, ok, err := tr.Get([]byte("lk-0001")); err != nil || !ok {
		t.Fatalf("Get failed: ok=%v err=%v", ok, err)
	}
}

func TestLSMEdgeCase_17(t *testing.T) {
	tr, err := lsm.Open(lsm.Options{Dir: t.TempDir(), MemTableSize: 1024, L0CompactionTrigger: 2})
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	defer tr.Close()
	for j := 1; j <= 22; j++ {
		k := []byte(fmt.Sprintf("lk-%04d", j))
		if err := tr.PutInline(uint64(j), k, []byte("inline")); err != nil {
			t.Fatalf("PutInline: %v", err)
		}
	}
	if err := tr.Flush(); err != nil {
		t.Fatalf("Flush: %v", err)
	}
	if _, ok, err := tr.Get([]byte("lk-0001")); err != nil || !ok {
		t.Fatalf("Get failed: ok=%v err=%v", ok, err)
	}
}

func TestLSMEdgeCase_18(t *testing.T) {
	tr, err := lsm.Open(lsm.Options{Dir: t.TempDir(), MemTableSize: 1024, L0CompactionTrigger: 2})
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	defer tr.Close()
	for j := 1; j <= 23; j++ {
		k := []byte(fmt.Sprintf("lk-%04d", j))
		if err := tr.PutInline(uint64(j), k, []byte("inline")); err != nil {
			t.Fatalf("PutInline: %v", err)
		}
	}
	if err := tr.Flush(); err != nil {
		t.Fatalf("Flush: %v", err)
	}
	if _, ok, err := tr.Get([]byte("lk-0001")); err != nil || !ok {
		t.Fatalf("Get failed: ok=%v err=%v", ok, err)
	}
}

func TestLSMEdgeCase_19(t *testing.T) {
	tr, err := lsm.Open(lsm.Options{Dir: t.TempDir(), MemTableSize: 1024, L0CompactionTrigger: 2})
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	defer tr.Close()
	for j := 1; j <= 24; j++ {
		k := []byte(fmt.Sprintf("lk-%04d", j))
		if err := tr.PutInline(uint64(j), k, []byte("inline")); err != nil {
			t.Fatalf("PutInline: %v", err)
		}
	}
	if err := tr.Flush(); err != nil {
		t.Fatalf("Flush: %v", err)
	}
	if _, ok, err := tr.Get([]byte("lk-0001")); err != nil || !ok {
		t.Fatalf("Get failed: ok=%v err=%v", ok, err)
	}
}

func TestLSMEdgeCase_20(t *testing.T) {
	tr, err := lsm.Open(lsm.Options{Dir: t.TempDir(), MemTableSize: 1024, L0CompactionTrigger: 2})
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	defer tr.Close()
	for j := 1; j <= 25; j++ {
		k := []byte(fmt.Sprintf("lk-%04d", j))
		if err := tr.PutInline(uint64(j), k, []byte("inline")); err != nil {
			t.Fatalf("PutInline: %v", err)
		}
	}
	if err := tr.Flush(); err != nil {
		t.Fatalf("Flush: %v", err)
	}
	if _, ok, err := tr.Get([]byte("lk-0001")); err != nil || !ok {
		t.Fatalf("Get failed: ok=%v err=%v", ok, err)
	}
}

func TestLSMEdgeCase_21(t *testing.T) {
	tr, err := lsm.Open(lsm.Options{Dir: t.TempDir(), MemTableSize: 1024, L0CompactionTrigger: 2})
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	defer tr.Close()
	for j := 1; j <= 26; j++ {
		k := []byte(fmt.Sprintf("lk-%04d", j))
		if err := tr.PutInline(uint64(j), k, []byte("inline")); err != nil {
			t.Fatalf("PutInline: %v", err)
		}
	}
	if err := tr.Flush(); err != nil {
		t.Fatalf("Flush: %v", err)
	}
	if _, ok, err := tr.Get([]byte("lk-0001")); err != nil || !ok {
		t.Fatalf("Get failed: ok=%v err=%v", ok, err)
	}
}

func TestLSMEdgeCase_22(t *testing.T) {
	tr, err := lsm.Open(lsm.Options{Dir: t.TempDir(), MemTableSize: 1024, L0CompactionTrigger: 2})
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	defer tr.Close()
	for j := 1; j <= 27; j++ {
		k := []byte(fmt.Sprintf("lk-%04d", j))
		if err := tr.PutInline(uint64(j), k, []byte("inline")); err != nil {
			t.Fatalf("PutInline: %v", err)
		}
	}
	if err := tr.Flush(); err != nil {
		t.Fatalf("Flush: %v", err)
	}
	if _, ok, err := tr.Get([]byte("lk-0001")); err != nil || !ok {
		t.Fatalf("Get failed: ok=%v err=%v", ok, err)
	}
}

func TestLSMEdgeCase_23(t *testing.T) {
	tr, err := lsm.Open(lsm.Options{Dir: t.TempDir(), MemTableSize: 1024, L0CompactionTrigger: 2})
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	defer tr.Close()
	for j := 1; j <= 28; j++ {
		k := []byte(fmt.Sprintf("lk-%04d", j))
		if err := tr.PutInline(uint64(j), k, []byte("inline")); err != nil {
			t.Fatalf("PutInline: %v", err)
		}
	}
	if err := tr.Flush(); err != nil {
		t.Fatalf("Flush: %v", err)
	}
	if _, ok, err := tr.Get([]byte("lk-0001")); err != nil || !ok {
		t.Fatalf("Get failed: ok=%v err=%v", ok, err)
	}
}

func TestLSMEdgeCase_24(t *testing.T) {
	tr, err := lsm.Open(lsm.Options{Dir: t.TempDir(), MemTableSize: 1024, L0CompactionTrigger: 2})
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	defer tr.Close()
	for j := 1; j <= 29; j++ {
		k := []byte(fmt.Sprintf("lk-%04d", j))
		if err := tr.PutInline(uint64(j), k, []byte("inline")); err != nil {
			t.Fatalf("PutInline: %v", err)
		}
	}
	if err := tr.Flush(); err != nil {
		t.Fatalf("Flush: %v", err)
	}
	if _, ok, err := tr.Get([]byte("lk-0001")); err != nil || !ok {
		t.Fatalf("Get failed: ok=%v err=%v", ok, err)
	}
}
