package sstable_test

import (
	"bytes"
	"fmt"
	"path/filepath"
	"testing"

	"github.com/Vega-DB/vega/internal/sstable"
)

func TestSSTableEdgeCase_01(t *testing.T) {
	p := filepath.Join(t.TempDir(), "edge.sst")
	b, err := sstable.NewBuilder(p, 10, 0.01)
	if err != nil {
		t.Fatalf("NewBuilder: %v", err)
	}
	for j := 0; j < 5; j++ {
		k := []byte(fmt.Sprintf("sk-%04d-%04d", 1, j))
		v := bytes.Repeat([]byte("v"), 48)
		if err := b.Add(k, v); err != nil {
			t.Fatalf("Add: %v", err)
		}
	}
	if err := b.Finish(); err != nil {
		t.Fatalf("Finish: %v", err)
	}
	tbl, err := sstable.Open(p)
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	defer tbl.Close()
	if _, ok, err := tbl.Get([]byte(fmt.Sprintf("sk-%04d-0000", 1))); err != nil || !ok {
		t.Fatalf("Get failed: ok=%v err=%v", ok, err)
	}
}

func TestSSTableEdgeCase_02(t *testing.T) {
	p := filepath.Join(t.TempDir(), "edge.sst")
	b, err := sstable.NewBuilder(p, 20, 0.01)
	if err != nil {
		t.Fatalf("NewBuilder: %v", err)
	}
	for j := 0; j < 10; j++ {
		k := []byte(fmt.Sprintf("sk-%04d-%04d", 2, j))
		v := bytes.Repeat([]byte("v"), 48)
		if err := b.Add(k, v); err != nil {
			t.Fatalf("Add: %v", err)
		}
	}
	if err := b.Finish(); err != nil {
		t.Fatalf("Finish: %v", err)
	}
	tbl, err := sstable.Open(p)
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	defer tbl.Close()
	if _, ok, err := tbl.Get([]byte(fmt.Sprintf("sk-%04d-0000", 2))); err != nil || !ok {
		t.Fatalf("Get failed: ok=%v err=%v", ok, err)
	}
}

func TestSSTableEdgeCase_03(t *testing.T) {
	p := filepath.Join(t.TempDir(), "edge.sst")
	b, err := sstable.NewBuilder(p, 30, 0.01)
	if err != nil {
		t.Fatalf("NewBuilder: %v", err)
	}
	for j := 0; j < 15; j++ {
		k := []byte(fmt.Sprintf("sk-%04d-%04d", 3, j))
		v := bytes.Repeat([]byte("v"), 48)
		if err := b.Add(k, v); err != nil {
			t.Fatalf("Add: %v", err)
		}
	}
	if err := b.Finish(); err != nil {
		t.Fatalf("Finish: %v", err)
	}
	tbl, err := sstable.Open(p)
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	defer tbl.Close()
	if _, ok, err := tbl.Get([]byte(fmt.Sprintf("sk-%04d-0000", 3))); err != nil || !ok {
		t.Fatalf("Get failed: ok=%v err=%v", ok, err)
	}
}

func TestSSTableEdgeCase_04(t *testing.T) {
	p := filepath.Join(t.TempDir(), "edge.sst")
	b, err := sstable.NewBuilder(p, 40, 0.01)
	if err != nil {
		t.Fatalf("NewBuilder: %v", err)
	}
	for j := 0; j < 20; j++ {
		k := []byte(fmt.Sprintf("sk-%04d-%04d", 4, j))
		v := bytes.Repeat([]byte("v"), 48)
		if err := b.Add(k, v); err != nil {
			t.Fatalf("Add: %v", err)
		}
	}
	if err := b.Finish(); err != nil {
		t.Fatalf("Finish: %v", err)
	}
	tbl, err := sstable.Open(p)
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	defer tbl.Close()
	if _, ok, err := tbl.Get([]byte(fmt.Sprintf("sk-%04d-0000", 4))); err != nil || !ok {
		t.Fatalf("Get failed: ok=%v err=%v", ok, err)
	}
}

func TestSSTableEdgeCase_05(t *testing.T) {
	p := filepath.Join(t.TempDir(), "edge.sst")
	b, err := sstable.NewBuilder(p, 50, 0.01)
	if err != nil {
		t.Fatalf("NewBuilder: %v", err)
	}
	for j := 0; j < 25; j++ {
		k := []byte(fmt.Sprintf("sk-%04d-%04d", 5, j))
		v := bytes.Repeat([]byte("v"), 48)
		if err := b.Add(k, v); err != nil {
			t.Fatalf("Add: %v", err)
		}
	}
	if err := b.Finish(); err != nil {
		t.Fatalf("Finish: %v", err)
	}
	tbl, err := sstable.Open(p)
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	defer tbl.Close()
	if _, ok, err := tbl.Get([]byte(fmt.Sprintf("sk-%04d-0000", 5))); err != nil || !ok {
		t.Fatalf("Get failed: ok=%v err=%v", ok, err)
	}
}

func TestSSTableEdgeCase_06(t *testing.T) {
	p := filepath.Join(t.TempDir(), "edge.sst")
	b, err := sstable.NewBuilder(p, 60, 0.01)
	if err != nil {
		t.Fatalf("NewBuilder: %v", err)
	}
	for j := 0; j < 30; j++ {
		k := []byte(fmt.Sprintf("sk-%04d-%04d", 6, j))
		v := bytes.Repeat([]byte("v"), 48)
		if err := b.Add(k, v); err != nil {
			t.Fatalf("Add: %v", err)
		}
	}
	if err := b.Finish(); err != nil {
		t.Fatalf("Finish: %v", err)
	}
	tbl, err := sstable.Open(p)
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	defer tbl.Close()
	if _, ok, err := tbl.Get([]byte(fmt.Sprintf("sk-%04d-0000", 6))); err != nil || !ok {
		t.Fatalf("Get failed: ok=%v err=%v", ok, err)
	}
}

func TestSSTableEdgeCase_07(t *testing.T) {
	p := filepath.Join(t.TempDir(), "edge.sst")
	b, err := sstable.NewBuilder(p, 70, 0.01)
	if err != nil {
		t.Fatalf("NewBuilder: %v", err)
	}
	for j := 0; j < 35; j++ {
		k := []byte(fmt.Sprintf("sk-%04d-%04d", 7, j))
		v := bytes.Repeat([]byte("v"), 48)
		if err := b.Add(k, v); err != nil {
			t.Fatalf("Add: %v", err)
		}
	}
	if err := b.Finish(); err != nil {
		t.Fatalf("Finish: %v", err)
	}
	tbl, err := sstable.Open(p)
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	defer tbl.Close()
	if _, ok, err := tbl.Get([]byte(fmt.Sprintf("sk-%04d-0000", 7))); err != nil || !ok {
		t.Fatalf("Get failed: ok=%v err=%v", ok, err)
	}
}

func TestSSTableEdgeCase_08(t *testing.T) {
	p := filepath.Join(t.TempDir(), "edge.sst")
	b, err := sstable.NewBuilder(p, 80, 0.01)
	if err != nil {
		t.Fatalf("NewBuilder: %v", err)
	}
	for j := 0; j < 40; j++ {
		k := []byte(fmt.Sprintf("sk-%04d-%04d", 8, j))
		v := bytes.Repeat([]byte("v"), 48)
		if err := b.Add(k, v); err != nil {
			t.Fatalf("Add: %v", err)
		}
	}
	if err := b.Finish(); err != nil {
		t.Fatalf("Finish: %v", err)
	}
	tbl, err := sstable.Open(p)
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	defer tbl.Close()
	if _, ok, err := tbl.Get([]byte(fmt.Sprintf("sk-%04d-0000", 8))); err != nil || !ok {
		t.Fatalf("Get failed: ok=%v err=%v", ok, err)
	}
}

func TestSSTableEdgeCase_09(t *testing.T) {
	p := filepath.Join(t.TempDir(), "edge.sst")
	b, err := sstable.NewBuilder(p, 90, 0.01)
	if err != nil {
		t.Fatalf("NewBuilder: %v", err)
	}
	for j := 0; j < 45; j++ {
		k := []byte(fmt.Sprintf("sk-%04d-%04d", 9, j))
		v := bytes.Repeat([]byte("v"), 48)
		if err := b.Add(k, v); err != nil {
			t.Fatalf("Add: %v", err)
		}
	}
	if err := b.Finish(); err != nil {
		t.Fatalf("Finish: %v", err)
	}
	tbl, err := sstable.Open(p)
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	defer tbl.Close()
	if _, ok, err := tbl.Get([]byte(fmt.Sprintf("sk-%04d-0000", 9))); err != nil || !ok {
		t.Fatalf("Get failed: ok=%v err=%v", ok, err)
	}
}

func TestSSTableEdgeCase_10(t *testing.T) {
	p := filepath.Join(t.TempDir(), "edge.sst")
	b, err := sstable.NewBuilder(p, 100, 0.01)
	if err != nil {
		t.Fatalf("NewBuilder: %v", err)
	}
	for j := 0; j < 50; j++ {
		k := []byte(fmt.Sprintf("sk-%04d-%04d", 10, j))
		v := bytes.Repeat([]byte("v"), 48)
		if err := b.Add(k, v); err != nil {
			t.Fatalf("Add: %v", err)
		}
	}
	if err := b.Finish(); err != nil {
		t.Fatalf("Finish: %v", err)
	}
	tbl, err := sstable.Open(p)
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	defer tbl.Close()
	if _, ok, err := tbl.Get([]byte(fmt.Sprintf("sk-%04d-0000", 10))); err != nil || !ok {
		t.Fatalf("Get failed: ok=%v err=%v", ok, err)
	}
}

func TestSSTableEdgeCase_11(t *testing.T) {
	p := filepath.Join(t.TempDir(), "edge.sst")
	b, err := sstable.NewBuilder(p, 110, 0.01)
	if err != nil {
		t.Fatalf("NewBuilder: %v", err)
	}
	for j := 0; j < 55; j++ {
		k := []byte(fmt.Sprintf("sk-%04d-%04d", 11, j))
		v := bytes.Repeat([]byte("v"), 48)
		if err := b.Add(k, v); err != nil {
			t.Fatalf("Add: %v", err)
		}
	}
	if err := b.Finish(); err != nil {
		t.Fatalf("Finish: %v", err)
	}
	tbl, err := sstable.Open(p)
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	defer tbl.Close()
	if _, ok, err := tbl.Get([]byte(fmt.Sprintf("sk-%04d-0000", 11))); err != nil || !ok {
		t.Fatalf("Get failed: ok=%v err=%v", ok, err)
	}
}

func TestSSTableEdgeCase_12(t *testing.T) {
	p := filepath.Join(t.TempDir(), "edge.sst")
	b, err := sstable.NewBuilder(p, 120, 0.01)
	if err != nil {
		t.Fatalf("NewBuilder: %v", err)
	}
	for j := 0; j < 60; j++ {
		k := []byte(fmt.Sprintf("sk-%04d-%04d", 12, j))
		v := bytes.Repeat([]byte("v"), 48)
		if err := b.Add(k, v); err != nil {
			t.Fatalf("Add: %v", err)
		}
	}
	if err := b.Finish(); err != nil {
		t.Fatalf("Finish: %v", err)
	}
	tbl, err := sstable.Open(p)
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	defer tbl.Close()
	if _, ok, err := tbl.Get([]byte(fmt.Sprintf("sk-%04d-0000", 12))); err != nil || !ok {
		t.Fatalf("Get failed: ok=%v err=%v", ok, err)
	}
}

func TestSSTableEdgeCase_13(t *testing.T) {
	p := filepath.Join(t.TempDir(), "edge.sst")
	b, err := sstable.NewBuilder(p, 130, 0.01)
	if err != nil {
		t.Fatalf("NewBuilder: %v", err)
	}
	for j := 0; j < 65; j++ {
		k := []byte(fmt.Sprintf("sk-%04d-%04d", 13, j))
		v := bytes.Repeat([]byte("v"), 48)
		if err := b.Add(k, v); err != nil {
			t.Fatalf("Add: %v", err)
		}
	}
	if err := b.Finish(); err != nil {
		t.Fatalf("Finish: %v", err)
	}
	tbl, err := sstable.Open(p)
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	defer tbl.Close()
	if _, ok, err := tbl.Get([]byte(fmt.Sprintf("sk-%04d-0000", 13))); err != nil || !ok {
		t.Fatalf("Get failed: ok=%v err=%v", ok, err)
	}
}

func TestSSTableEdgeCase_14(t *testing.T) {
	p := filepath.Join(t.TempDir(), "edge.sst")
	b, err := sstable.NewBuilder(p, 140, 0.01)
	if err != nil {
		t.Fatalf("NewBuilder: %v", err)
	}
	for j := 0; j < 70; j++ {
		k := []byte(fmt.Sprintf("sk-%04d-%04d", 14, j))
		v := bytes.Repeat([]byte("v"), 48)
		if err := b.Add(k, v); err != nil {
			t.Fatalf("Add: %v", err)
		}
	}
	if err := b.Finish(); err != nil {
		t.Fatalf("Finish: %v", err)
	}
	tbl, err := sstable.Open(p)
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	defer tbl.Close()
	if _, ok, err := tbl.Get([]byte(fmt.Sprintf("sk-%04d-0000", 14))); err != nil || !ok {
		t.Fatalf("Get failed: ok=%v err=%v", ok, err)
	}
}

func TestSSTableEdgeCase_15(t *testing.T) {
	p := filepath.Join(t.TempDir(), "edge.sst")
	b, err := sstable.NewBuilder(p, 150, 0.01)
	if err != nil {
		t.Fatalf("NewBuilder: %v", err)
	}
	for j := 0; j < 75; j++ {
		k := []byte(fmt.Sprintf("sk-%04d-%04d", 15, j))
		v := bytes.Repeat([]byte("v"), 48)
		if err := b.Add(k, v); err != nil {
			t.Fatalf("Add: %v", err)
		}
	}
	if err := b.Finish(); err != nil {
		t.Fatalf("Finish: %v", err)
	}
	tbl, err := sstable.Open(p)
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	defer tbl.Close()
	if _, ok, err := tbl.Get([]byte(fmt.Sprintf("sk-%04d-0000", 15))); err != nil || !ok {
		t.Fatalf("Get failed: ok=%v err=%v", ok, err)
	}
}

func TestSSTableEdgeCase_16(t *testing.T) {
	p := filepath.Join(t.TempDir(), "edge.sst")
	b, err := sstable.NewBuilder(p, 160, 0.01)
	if err != nil {
		t.Fatalf("NewBuilder: %v", err)
	}
	for j := 0; j < 80; j++ {
		k := []byte(fmt.Sprintf("sk-%04d-%04d", 16, j))
		v := bytes.Repeat([]byte("v"), 48)
		if err := b.Add(k, v); err != nil {
			t.Fatalf("Add: %v", err)
		}
	}
	if err := b.Finish(); err != nil {
		t.Fatalf("Finish: %v", err)
	}
	tbl, err := sstable.Open(p)
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	defer tbl.Close()
	if _, ok, err := tbl.Get([]byte(fmt.Sprintf("sk-%04d-0000", 16))); err != nil || !ok {
		t.Fatalf("Get failed: ok=%v err=%v", ok, err)
	}
}

func TestSSTableEdgeCase_17(t *testing.T) {
	p := filepath.Join(t.TempDir(), "edge.sst")
	b, err := sstable.NewBuilder(p, 170, 0.01)
	if err != nil {
		t.Fatalf("NewBuilder: %v", err)
	}
	for j := 0; j < 85; j++ {
		k := []byte(fmt.Sprintf("sk-%04d-%04d", 17, j))
		v := bytes.Repeat([]byte("v"), 48)
		if err := b.Add(k, v); err != nil {
			t.Fatalf("Add: %v", err)
		}
	}
	if err := b.Finish(); err != nil {
		t.Fatalf("Finish: %v", err)
	}
	tbl, err := sstable.Open(p)
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	defer tbl.Close()
	if _, ok, err := tbl.Get([]byte(fmt.Sprintf("sk-%04d-0000", 17))); err != nil || !ok {
		t.Fatalf("Get failed: ok=%v err=%v", ok, err)
	}
}

func TestSSTableEdgeCase_18(t *testing.T) {
	p := filepath.Join(t.TempDir(), "edge.sst")
	b, err := sstable.NewBuilder(p, 180, 0.01)
	if err != nil {
		t.Fatalf("NewBuilder: %v", err)
	}
	for j := 0; j < 90; j++ {
		k := []byte(fmt.Sprintf("sk-%04d-%04d", 18, j))
		v := bytes.Repeat([]byte("v"), 48)
		if err := b.Add(k, v); err != nil {
			t.Fatalf("Add: %v", err)
		}
	}
	if err := b.Finish(); err != nil {
		t.Fatalf("Finish: %v", err)
	}
	tbl, err := sstable.Open(p)
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	defer tbl.Close()
	if _, ok, err := tbl.Get([]byte(fmt.Sprintf("sk-%04d-0000", 18))); err != nil || !ok {
		t.Fatalf("Get failed: ok=%v err=%v", ok, err)
	}
}

func TestSSTableEdgeCase_19(t *testing.T) {
	p := filepath.Join(t.TempDir(), "edge.sst")
	b, err := sstable.NewBuilder(p, 190, 0.01)
	if err != nil {
		t.Fatalf("NewBuilder: %v", err)
	}
	for j := 0; j < 95; j++ {
		k := []byte(fmt.Sprintf("sk-%04d-%04d", 19, j))
		v := bytes.Repeat([]byte("v"), 48)
		if err := b.Add(k, v); err != nil {
			t.Fatalf("Add: %v", err)
		}
	}
	if err := b.Finish(); err != nil {
		t.Fatalf("Finish: %v", err)
	}
	tbl, err := sstable.Open(p)
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	defer tbl.Close()
	if _, ok, err := tbl.Get([]byte(fmt.Sprintf("sk-%04d-0000", 19))); err != nil || !ok {
		t.Fatalf("Get failed: ok=%v err=%v", ok, err)
	}
}

func TestSSTableEdgeCase_20(t *testing.T) {
	p := filepath.Join(t.TempDir(), "edge.sst")
	b, err := sstable.NewBuilder(p, 200, 0.01)
	if err != nil {
		t.Fatalf("NewBuilder: %v", err)
	}
	for j := 0; j < 100; j++ {
		k := []byte(fmt.Sprintf("sk-%04d-%04d", 20, j))
		v := bytes.Repeat([]byte("v"), 48)
		if err := b.Add(k, v); err != nil {
			t.Fatalf("Add: %v", err)
		}
	}
	if err := b.Finish(); err != nil {
		t.Fatalf("Finish: %v", err)
	}
	tbl, err := sstable.Open(p)
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	defer tbl.Close()
	if _, ok, err := tbl.Get([]byte(fmt.Sprintf("sk-%04d-0000", 20))); err != nil || !ok {
		t.Fatalf("Get failed: ok=%v err=%v", ok, err)
	}
}

func TestSSTableEdgeCase_21(t *testing.T) {
	p := filepath.Join(t.TempDir(), "edge.sst")
	b, err := sstable.NewBuilder(p, 210, 0.01)
	if err != nil {
		t.Fatalf("NewBuilder: %v", err)
	}
	for j := 0; j < 105; j++ {
		k := []byte(fmt.Sprintf("sk-%04d-%04d", 21, j))
		v := bytes.Repeat([]byte("v"), 48)
		if err := b.Add(k, v); err != nil {
			t.Fatalf("Add: %v", err)
		}
	}
	if err := b.Finish(); err != nil {
		t.Fatalf("Finish: %v", err)
	}
	tbl, err := sstable.Open(p)
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	defer tbl.Close()
	if _, ok, err := tbl.Get([]byte(fmt.Sprintf("sk-%04d-0000", 21))); err != nil || !ok {
		t.Fatalf("Get failed: ok=%v err=%v", ok, err)
	}
}

func TestSSTableEdgeCase_22(t *testing.T) {
	p := filepath.Join(t.TempDir(), "edge.sst")
	b, err := sstable.NewBuilder(p, 220, 0.01)
	if err != nil {
		t.Fatalf("NewBuilder: %v", err)
	}
	for j := 0; j < 110; j++ {
		k := []byte(fmt.Sprintf("sk-%04d-%04d", 22, j))
		v := bytes.Repeat([]byte("v"), 48)
		if err := b.Add(k, v); err != nil {
			t.Fatalf("Add: %v", err)
		}
	}
	if err := b.Finish(); err != nil {
		t.Fatalf("Finish: %v", err)
	}
	tbl, err := sstable.Open(p)
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	defer tbl.Close()
	if _, ok, err := tbl.Get([]byte(fmt.Sprintf("sk-%04d-0000", 22))); err != nil || !ok {
		t.Fatalf("Get failed: ok=%v err=%v", ok, err)
	}
}

func TestSSTableEdgeCase_23(t *testing.T) {
	p := filepath.Join(t.TempDir(), "edge.sst")
	b, err := sstable.NewBuilder(p, 230, 0.01)
	if err != nil {
		t.Fatalf("NewBuilder: %v", err)
	}
	for j := 0; j < 115; j++ {
		k := []byte(fmt.Sprintf("sk-%04d-%04d", 23, j))
		v := bytes.Repeat([]byte("v"), 48)
		if err := b.Add(k, v); err != nil {
			t.Fatalf("Add: %v", err)
		}
	}
	if err := b.Finish(); err != nil {
		t.Fatalf("Finish: %v", err)
	}
	tbl, err := sstable.Open(p)
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	defer tbl.Close()
	if _, ok, err := tbl.Get([]byte(fmt.Sprintf("sk-%04d-0000", 23))); err != nil || !ok {
		t.Fatalf("Get failed: ok=%v err=%v", ok, err)
	}
}

func TestSSTableEdgeCase_24(t *testing.T) {
	p := filepath.Join(t.TempDir(), "edge.sst")
	b, err := sstable.NewBuilder(p, 240, 0.01)
	if err != nil {
		t.Fatalf("NewBuilder: %v", err)
	}
	for j := 0; j < 120; j++ {
		k := []byte(fmt.Sprintf("sk-%04d-%04d", 24, j))
		v := bytes.Repeat([]byte("v"), 48)
		if err := b.Add(k, v); err != nil {
			t.Fatalf("Add: %v", err)
		}
	}
	if err := b.Finish(); err != nil {
		t.Fatalf("Finish: %v", err)
	}
	tbl, err := sstable.Open(p)
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	defer tbl.Close()
	if _, ok, err := tbl.Get([]byte(fmt.Sprintf("sk-%04d-0000", 24))); err != nil || !ok {
		t.Fatalf("Get failed: ok=%v err=%v", ok, err)
	}
}
