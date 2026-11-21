package gc_test

import (
	"fmt"
	"path/filepath"
	"testing"

	"github.com/Vega-DB/vega/internal/gc"
)

func TestGCEdgeCase_01(t *testing.T) {
	p := filepath.Join(t.TempDir(), "s.vlog")
	w, err := gc.NewSortedWriter(p, 256, 2048, 32)
	if err != nil {
		t.Fatalf("NewSortedWriter: %v", err)
	}
	for j := 0; j < 6; j++ {
		if err := w.Write(uint64(j+1), []byte(fmt.Sprintf("gk-%04d", j)), []byte("small-val")); err != nil {
			t.Fatalf("Write: %v", err)
		}
	}
	sf, err := w.Finish()
	if err != nil {
		t.Fatalf("Finish: %v", err)
	}
	if val, ok, err := sf.Get([]byte("gk-0000")); err != nil || !ok || string(val) != "small-val" {
		t.Fatalf("Get failed: ok=%v err=%v", ok, err)
	}
}

func TestGCEdgeCase_02(t *testing.T) {
	p := filepath.Join(t.TempDir(), "s.vlog")
	w, err := gc.NewSortedWriter(p, 256, 2048, 32)
	if err != nil {
		t.Fatalf("NewSortedWriter: %v", err)
	}
	for j := 0; j < 7; j++ {
		if err := w.Write(uint64(j+1), []byte(fmt.Sprintf("gk-%04d", j)), []byte("small-val")); err != nil {
			t.Fatalf("Write: %v", err)
		}
	}
	sf, err := w.Finish()
	if err != nil {
		t.Fatalf("Finish: %v", err)
	}
	if val, ok, err := sf.Get([]byte("gk-0000")); err != nil || !ok || string(val) != "small-val" {
		t.Fatalf("Get failed: ok=%v err=%v", ok, err)
	}
}

func TestGCEdgeCase_03(t *testing.T) {
	p := filepath.Join(t.TempDir(), "s.vlog")
	w, err := gc.NewSortedWriter(p, 256, 2048, 32)
	if err != nil {
		t.Fatalf("NewSortedWriter: %v", err)
	}
	for j := 0; j < 8; j++ {
		if err := w.Write(uint64(j+1), []byte(fmt.Sprintf("gk-%04d", j)), []byte("small-val")); err != nil {
			t.Fatalf("Write: %v", err)
		}
	}
	sf, err := w.Finish()
	if err != nil {
		t.Fatalf("Finish: %v", err)
	}
	if val, ok, err := sf.Get([]byte("gk-0000")); err != nil || !ok || string(val) != "small-val" {
		t.Fatalf("Get failed: ok=%v err=%v", ok, err)
	}
}

func TestGCEdgeCase_04(t *testing.T) {
	p := filepath.Join(t.TempDir(), "s.vlog")
	w, err := gc.NewSortedWriter(p, 256, 2048, 32)
	if err != nil {
		t.Fatalf("NewSortedWriter: %v", err)
	}
	for j := 0; j < 9; j++ {
		if err := w.Write(uint64(j+1), []byte(fmt.Sprintf("gk-%04d", j)), []byte("small-val")); err != nil {
			t.Fatalf("Write: %v", err)
		}
	}
	sf, err := w.Finish()
	if err != nil {
		t.Fatalf("Finish: %v", err)
	}
	if val, ok, err := sf.Get([]byte("gk-0000")); err != nil || !ok || string(val) != "small-val" {
		t.Fatalf("Get failed: ok=%v err=%v", ok, err)
	}
}

func TestGCEdgeCase_05(t *testing.T) {
	p := filepath.Join(t.TempDir(), "s.vlog")
	w, err := gc.NewSortedWriter(p, 256, 2048, 32)
	if err != nil {
		t.Fatalf("NewSortedWriter: %v", err)
	}
	for j := 0; j < 10; j++ {
		if err := w.Write(uint64(j+1), []byte(fmt.Sprintf("gk-%04d", j)), []byte("small-val")); err != nil {
			t.Fatalf("Write: %v", err)
		}
	}
	sf, err := w.Finish()
	if err != nil {
		t.Fatalf("Finish: %v", err)
	}
	if val, ok, err := sf.Get([]byte("gk-0000")); err != nil || !ok || string(val) != "small-val" {
		t.Fatalf("Get failed: ok=%v err=%v", ok, err)
	}
}

func TestGCEdgeCase_06(t *testing.T) {
	p := filepath.Join(t.TempDir(), "s.vlog")
	w, err := gc.NewSortedWriter(p, 256, 2048, 32)
	if err != nil {
		t.Fatalf("NewSortedWriter: %v", err)
	}
	for j := 0; j < 11; j++ {
		if err := w.Write(uint64(j+1), []byte(fmt.Sprintf("gk-%04d", j)), []byte("small-val")); err != nil {
			t.Fatalf("Write: %v", err)
		}
	}
	sf, err := w.Finish()
	if err != nil {
		t.Fatalf("Finish: %v", err)
	}
	if val, ok, err := sf.Get([]byte("gk-0000")); err != nil || !ok || string(val) != "small-val" {
		t.Fatalf("Get failed: ok=%v err=%v", ok, err)
	}
}

func TestGCEdgeCase_07(t *testing.T) {
	p := filepath.Join(t.TempDir(), "s.vlog")
	w, err := gc.NewSortedWriter(p, 256, 2048, 32)
	if err != nil {
		t.Fatalf("NewSortedWriter: %v", err)
	}
	for j := 0; j < 12; j++ {
		if err := w.Write(uint64(j+1), []byte(fmt.Sprintf("gk-%04d", j)), []byte("small-val")); err != nil {
			t.Fatalf("Write: %v", err)
		}
	}
	sf, err := w.Finish()
	if err != nil {
		t.Fatalf("Finish: %v", err)
	}
	if val, ok, err := sf.Get([]byte("gk-0000")); err != nil || !ok || string(val) != "small-val" {
		t.Fatalf("Get failed: ok=%v err=%v", ok, err)
	}
}

func TestGCEdgeCase_08(t *testing.T) {
	p := filepath.Join(t.TempDir(), "s.vlog")
	w, err := gc.NewSortedWriter(p, 256, 2048, 32)
	if err != nil {
		t.Fatalf("NewSortedWriter: %v", err)
	}
	for j := 0; j < 13; j++ {
		if err := w.Write(uint64(j+1), []byte(fmt.Sprintf("gk-%04d", j)), []byte("small-val")); err != nil {
			t.Fatalf("Write: %v", err)
		}
	}
	sf, err := w.Finish()
	if err != nil {
		t.Fatalf("Finish: %v", err)
	}
	if val, ok, err := sf.Get([]byte("gk-0000")); err != nil || !ok || string(val) != "small-val" {
		t.Fatalf("Get failed: ok=%v err=%v", ok, err)
	}
}

func TestGCEdgeCase_09(t *testing.T) {
	p := filepath.Join(t.TempDir(), "s.vlog")
	w, err := gc.NewSortedWriter(p, 256, 2048, 32)
	if err != nil {
		t.Fatalf("NewSortedWriter: %v", err)
	}
	for j := 0; j < 14; j++ {
		if err := w.Write(uint64(j+1), []byte(fmt.Sprintf("gk-%04d", j)), []byte("small-val")); err != nil {
			t.Fatalf("Write: %v", err)
		}
	}
	sf, err := w.Finish()
	if err != nil {
		t.Fatalf("Finish: %v", err)
	}
	if val, ok, err := sf.Get([]byte("gk-0000")); err != nil || !ok || string(val) != "small-val" {
		t.Fatalf("Get failed: ok=%v err=%v", ok, err)
	}
}

func TestGCEdgeCase_10(t *testing.T) {
	p := filepath.Join(t.TempDir(), "s.vlog")
	w, err := gc.NewSortedWriter(p, 256, 2048, 32)
	if err != nil {
		t.Fatalf("NewSortedWriter: %v", err)
	}
	for j := 0; j < 15; j++ {
		if err := w.Write(uint64(j+1), []byte(fmt.Sprintf("gk-%04d", j)), []byte("small-val")); err != nil {
			t.Fatalf("Write: %v", err)
		}
	}
	sf, err := w.Finish()
	if err != nil {
		t.Fatalf("Finish: %v", err)
	}
	if val, ok, err := sf.Get([]byte("gk-0000")); err != nil || !ok || string(val) != "small-val" {
		t.Fatalf("Get failed: ok=%v err=%v", ok, err)
	}
}

func TestGCEdgeCase_11(t *testing.T) {
	p := filepath.Join(t.TempDir(), "s.vlog")
	w, err := gc.NewSortedWriter(p, 256, 2048, 32)
	if err != nil {
		t.Fatalf("NewSortedWriter: %v", err)
	}
	for j := 0; j < 16; j++ {
		if err := w.Write(uint64(j+1), []byte(fmt.Sprintf("gk-%04d", j)), []byte("small-val")); err != nil {
			t.Fatalf("Write: %v", err)
		}
	}
	sf, err := w.Finish()
	if err != nil {
		t.Fatalf("Finish: %v", err)
	}
	if val, ok, err := sf.Get([]byte("gk-0000")); err != nil || !ok || string(val) != "small-val" {
		t.Fatalf("Get failed: ok=%v err=%v", ok, err)
	}
}

func TestGCEdgeCase_12(t *testing.T) {
	p := filepath.Join(t.TempDir(), "s.vlog")
	w, err := gc.NewSortedWriter(p, 256, 2048, 32)
	if err != nil {
		t.Fatalf("NewSortedWriter: %v", err)
	}
	for j := 0; j < 17; j++ {
		if err := w.Write(uint64(j+1), []byte(fmt.Sprintf("gk-%04d", j)), []byte("small-val")); err != nil {
			t.Fatalf("Write: %v", err)
		}
	}
	sf, err := w.Finish()
	if err != nil {
		t.Fatalf("Finish: %v", err)
	}
	if val, ok, err := sf.Get([]byte("gk-0000")); err != nil || !ok || string(val) != "small-val" {
		t.Fatalf("Get failed: ok=%v err=%v", ok, err)
	}
}

func TestGCEdgeCase_13(t *testing.T) {
	p := filepath.Join(t.TempDir(), "s.vlog")
	w, err := gc.NewSortedWriter(p, 256, 2048, 32)
	if err != nil {
		t.Fatalf("NewSortedWriter: %v", err)
	}
	for j := 0; j < 18; j++ {
		if err := w.Write(uint64(j+1), []byte(fmt.Sprintf("gk-%04d", j)), []byte("small-val")); err != nil {
			t.Fatalf("Write: %v", err)
		}
	}
	sf, err := w.Finish()
	if err != nil {
		t.Fatalf("Finish: %v", err)
	}
	if val, ok, err := sf.Get([]byte("gk-0000")); err != nil || !ok || string(val) != "small-val" {
		t.Fatalf("Get failed: ok=%v err=%v", ok, err)
	}
}

func TestGCEdgeCase_14(t *testing.T) {
	p := filepath.Join(t.TempDir(), "s.vlog")
	w, err := gc.NewSortedWriter(p, 256, 2048, 32)
	if err != nil {
		t.Fatalf("NewSortedWriter: %v", err)
	}
	for j := 0; j < 19; j++ {
		if err := w.Write(uint64(j+1), []byte(fmt.Sprintf("gk-%04d", j)), []byte("small-val")); err != nil {
			t.Fatalf("Write: %v", err)
		}
	}
	sf, err := w.Finish()
	if err != nil {
		t.Fatalf("Finish: %v", err)
	}
	if val, ok, err := sf.Get([]byte("gk-0000")); err != nil || !ok || string(val) != "small-val" {
		t.Fatalf("Get failed: ok=%v err=%v", ok, err)
	}
}

func TestGCEdgeCase_15(t *testing.T) {
	p := filepath.Join(t.TempDir(), "s.vlog")
	w, err := gc.NewSortedWriter(p, 256, 2048, 32)
	if err != nil {
		t.Fatalf("NewSortedWriter: %v", err)
	}
	for j := 0; j < 20; j++ {
		if err := w.Write(uint64(j+1), []byte(fmt.Sprintf("gk-%04d", j)), []byte("small-val")); err != nil {
			t.Fatalf("Write: %v", err)
		}
	}
	sf, err := w.Finish()
	if err != nil {
		t.Fatalf("Finish: %v", err)
	}
	if val, ok, err := sf.Get([]byte("gk-0000")); err != nil || !ok || string(val) != "small-val" {
		t.Fatalf("Get failed: ok=%v err=%v", ok, err)
	}
}

func TestGCEdgeCase_16(t *testing.T) {
	p := filepath.Join(t.TempDir(), "s.vlog")
	w, err := gc.NewSortedWriter(p, 256, 2048, 32)
	if err != nil {
		t.Fatalf("NewSortedWriter: %v", err)
	}
	for j := 0; j < 21; j++ {
		if err := w.Write(uint64(j+1), []byte(fmt.Sprintf("gk-%04d", j)), []byte("small-val")); err != nil {
			t.Fatalf("Write: %v", err)
		}
	}
	sf, err := w.Finish()
	if err != nil {
		t.Fatalf("Finish: %v", err)
	}
	if val, ok, err := sf.Get([]byte("gk-0000")); err != nil || !ok || string(val) != "small-val" {
		t.Fatalf("Get failed: ok=%v err=%v", ok, err)
	}
}

func TestGCEdgeCase_17(t *testing.T) {
	p := filepath.Join(t.TempDir(), "s.vlog")
	w, err := gc.NewSortedWriter(p, 256, 2048, 32)
	if err != nil {
		t.Fatalf("NewSortedWriter: %v", err)
	}
	for j := 0; j < 22; j++ {
		if err := w.Write(uint64(j+1), []byte(fmt.Sprintf("gk-%04d", j)), []byte("small-val")); err != nil {
			t.Fatalf("Write: %v", err)
		}
	}
	sf, err := w.Finish()
	if err != nil {
		t.Fatalf("Finish: %v", err)
	}
	if val, ok, err := sf.Get([]byte("gk-0000")); err != nil || !ok || string(val) != "small-val" {
		t.Fatalf("Get failed: ok=%v err=%v", ok, err)
	}
}

func TestGCEdgeCase_18(t *testing.T) {
	p := filepath.Join(t.TempDir(), "s.vlog")
	w, err := gc.NewSortedWriter(p, 256, 2048, 32)
	if err != nil {
		t.Fatalf("NewSortedWriter: %v", err)
	}
	for j := 0; j < 23; j++ {
		if err := w.Write(uint64(j+1), []byte(fmt.Sprintf("gk-%04d", j)), []byte("small-val")); err != nil {
			t.Fatalf("Write: %v", err)
		}
	}
	sf, err := w.Finish()
	if err != nil {
		t.Fatalf("Finish: %v", err)
	}
	if val, ok, err := sf.Get([]byte("gk-0000")); err != nil || !ok || string(val) != "small-val" {
		t.Fatalf("Get failed: ok=%v err=%v", ok, err)
	}
}

func TestGCEdgeCase_19(t *testing.T) {
	p := filepath.Join(t.TempDir(), "s.vlog")
	w, err := gc.NewSortedWriter(p, 256, 2048, 32)
	if err != nil {
		t.Fatalf("NewSortedWriter: %v", err)
	}
	for j := 0; j < 24; j++ {
		if err := w.Write(uint64(j+1), []byte(fmt.Sprintf("gk-%04d", j)), []byte("small-val")); err != nil {
			t.Fatalf("Write: %v", err)
		}
	}
	sf, err := w.Finish()
	if err != nil {
		t.Fatalf("Finish: %v", err)
	}
	if val, ok, err := sf.Get([]byte("gk-0000")); err != nil || !ok || string(val) != "small-val" {
		t.Fatalf("Get failed: ok=%v err=%v", ok, err)
	}
}

func TestGCEdgeCase_20(t *testing.T) {
	p := filepath.Join(t.TempDir(), "s.vlog")
	w, err := gc.NewSortedWriter(p, 256, 2048, 32)
	if err != nil {
		t.Fatalf("NewSortedWriter: %v", err)
	}
	for j := 0; j < 25; j++ {
		if err := w.Write(uint64(j+1), []byte(fmt.Sprintf("gk-%04d", j)), []byte("small-val")); err != nil {
			t.Fatalf("Write: %v", err)
		}
	}
	sf, err := w.Finish()
	if err != nil {
		t.Fatalf("Finish: %v", err)
	}
	if val, ok, err := sf.Get([]byte("gk-0000")); err != nil || !ok || string(val) != "small-val" {
		t.Fatalf("Get failed: ok=%v err=%v", ok, err)
	}
}

func TestGCEdgeCase_21(t *testing.T) {
	p := filepath.Join(t.TempDir(), "s.vlog")
	w, err := gc.NewSortedWriter(p, 256, 2048, 32)
	if err != nil {
		t.Fatalf("NewSortedWriter: %v", err)
	}
	for j := 0; j < 26; j++ {
		if err := w.Write(uint64(j+1), []byte(fmt.Sprintf("gk-%04d", j)), []byte("small-val")); err != nil {
			t.Fatalf("Write: %v", err)
		}
	}
	sf, err := w.Finish()
	if err != nil {
		t.Fatalf("Finish: %v", err)
	}
	if val, ok, err := sf.Get([]byte("gk-0000")); err != nil || !ok || string(val) != "small-val" {
		t.Fatalf("Get failed: ok=%v err=%v", ok, err)
	}
}

func TestGCEdgeCase_22(t *testing.T) {
	p := filepath.Join(t.TempDir(), "s.vlog")
	w, err := gc.NewSortedWriter(p, 256, 2048, 32)
	if err != nil {
		t.Fatalf("NewSortedWriter: %v", err)
	}
	for j := 0; j < 27; j++ {
		if err := w.Write(uint64(j+1), []byte(fmt.Sprintf("gk-%04d", j)), []byte("small-val")); err != nil {
			t.Fatalf("Write: %v", err)
		}
	}
	sf, err := w.Finish()
	if err != nil {
		t.Fatalf("Finish: %v", err)
	}
	if val, ok, err := sf.Get([]byte("gk-0000")); err != nil || !ok || string(val) != "small-val" {
		t.Fatalf("Get failed: ok=%v err=%v", ok, err)
	}
}

func TestGCEdgeCase_23(t *testing.T) {
	p := filepath.Join(t.TempDir(), "s.vlog")
	w, err := gc.NewSortedWriter(p, 256, 2048, 32)
	if err != nil {
		t.Fatalf("NewSortedWriter: %v", err)
	}
	for j := 0; j < 28; j++ {
		if err := w.Write(uint64(j+1), []byte(fmt.Sprintf("gk-%04d", j)), []byte("small-val")); err != nil {
			t.Fatalf("Write: %v", err)
		}
	}
	sf, err := w.Finish()
	if err != nil {
		t.Fatalf("Finish: %v", err)
	}
	if val, ok, err := sf.Get([]byte("gk-0000")); err != nil || !ok || string(val) != "small-val" {
		t.Fatalf("Get failed: ok=%v err=%v", ok, err)
	}
}

func TestGCEdgeCase_24(t *testing.T) {
	p := filepath.Join(t.TempDir(), "s.vlog")
	w, err := gc.NewSortedWriter(p, 256, 2048, 32)
	if err != nil {
		t.Fatalf("NewSortedWriter: %v", err)
	}
	for j := 0; j < 29; j++ {
		if err := w.Write(uint64(j+1), []byte(fmt.Sprintf("gk-%04d", j)), []byte("small-val")); err != nil {
			t.Fatalf("Write: %v", err)
		}
	}
	sf, err := w.Finish()
	if err != nil {
		t.Fatalf("Finish: %v", err)
	}
	if val, ok, err := sf.Get([]byte("gk-0000")); err != nil || !ok || string(val) != "small-val" {
		t.Fatalf("Get failed: ok=%v err=%v", ok, err)
	}
}
