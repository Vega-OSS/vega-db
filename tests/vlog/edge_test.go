package vlog_test

import (
	"bytes"
	"fmt"
	"path/filepath"
	"testing"

	"github.com/Vega-DB/vega/internal/vlog"
)

func TestValueLogEdgeCase_01(t *testing.T) {
	p := filepath.Join(t.TempDir(), "edge.vlog")
	vl, err := vlog.Open(p, uint64(1), false)
	if err != nil {
		t.Fatalf("open: %v", err)
	}
	defer vl.Close()
	payload := bytes.Repeat([]byte{byte('a' + 1%26)}, 32)
	ptr, err := vl.Append(uint64(1), vlog.FlagPut, []byte(fmt.Sprintf("vk-%d", 1)), payload)
	if err != nil {
		t.Fatalf("append: %v", err)
	}
	rec, err := vl.ReadAt(ptr.Offset, ptr.Size)
	if err != nil || !bytes.Equal(rec.Value, payload) {
		t.Fatalf("readAt mismatch: %v", err)
	}
}

func TestValueLogEdgeCase_02(t *testing.T) {
	p := filepath.Join(t.TempDir(), "edge.vlog")
	vl, err := vlog.Open(p, uint64(2), false)
	if err != nil {
		t.Fatalf("open: %v", err)
	}
	defer vl.Close()
	payload := bytes.Repeat([]byte{byte('a' + 2%26)}, 64)
	ptr, err := vl.Append(uint64(2), vlog.FlagPut, []byte(fmt.Sprintf("vk-%d", 2)), payload)
	if err != nil {
		t.Fatalf("append: %v", err)
	}
	rec, err := vl.ReadAt(ptr.Offset, ptr.Size)
	if err != nil || !bytes.Equal(rec.Value, payload) {
		t.Fatalf("readAt mismatch: %v", err)
	}
}

func TestValueLogEdgeCase_03(t *testing.T) {
	p := filepath.Join(t.TempDir(), "edge.vlog")
	vl, err := vlog.Open(p, uint64(3), false)
	if err != nil {
		t.Fatalf("open: %v", err)
	}
	defer vl.Close()
	payload := bytes.Repeat([]byte{byte('a' + 3%26)}, 96)
	ptr, err := vl.Append(uint64(3), vlog.FlagPut, []byte(fmt.Sprintf("vk-%d", 3)), payload)
	if err != nil {
		t.Fatalf("append: %v", err)
	}
	rec, err := vl.ReadAt(ptr.Offset, ptr.Size)
	if err != nil || !bytes.Equal(rec.Value, payload) {
		t.Fatalf("readAt mismatch: %v", err)
	}
}

func TestValueLogEdgeCase_04(t *testing.T) {
	p := filepath.Join(t.TempDir(), "edge.vlog")
	vl, err := vlog.Open(p, uint64(4), false)
	if err != nil {
		t.Fatalf("open: %v", err)
	}
	defer vl.Close()
	payload := bytes.Repeat([]byte{byte('a' + 4%26)}, 128)
	ptr, err := vl.Append(uint64(4), vlog.FlagPut, []byte(fmt.Sprintf("vk-%d", 4)), payload)
	if err != nil {
		t.Fatalf("append: %v", err)
	}
	rec, err := vl.ReadAt(ptr.Offset, ptr.Size)
	if err != nil || !bytes.Equal(rec.Value, payload) {
		t.Fatalf("readAt mismatch: %v", err)
	}
}

func TestValueLogEdgeCase_05(t *testing.T) {
	p := filepath.Join(t.TempDir(), "edge.vlog")
	vl, err := vlog.Open(p, uint64(5), false)
	if err != nil {
		t.Fatalf("open: %v", err)
	}
	defer vl.Close()
	payload := bytes.Repeat([]byte{byte('a' + 5%26)}, 160)
	ptr, err := vl.Append(uint64(5), vlog.FlagPut, []byte(fmt.Sprintf("vk-%d", 5)), payload)
	if err != nil {
		t.Fatalf("append: %v", err)
	}
	rec, err := vl.ReadAt(ptr.Offset, ptr.Size)
	if err != nil || !bytes.Equal(rec.Value, payload) {
		t.Fatalf("readAt mismatch: %v", err)
	}
}

func TestValueLogEdgeCase_06(t *testing.T) {
	p := filepath.Join(t.TempDir(), "edge.vlog")
	vl, err := vlog.Open(p, uint64(6), false)
	if err != nil {
		t.Fatalf("open: %v", err)
	}
	defer vl.Close()
	payload := bytes.Repeat([]byte{byte('a' + 6%26)}, 192)
	ptr, err := vl.Append(uint64(6), vlog.FlagPut, []byte(fmt.Sprintf("vk-%d", 6)), payload)
	if err != nil {
		t.Fatalf("append: %v", err)
	}
	rec, err := vl.ReadAt(ptr.Offset, ptr.Size)
	if err != nil || !bytes.Equal(rec.Value, payload) {
		t.Fatalf("readAt mismatch: %v", err)
	}
}

func TestValueLogEdgeCase_07(t *testing.T) {
	p := filepath.Join(t.TempDir(), "edge.vlog")
	vl, err := vlog.Open(p, uint64(7), false)
	if err != nil {
		t.Fatalf("open: %v", err)
	}
	defer vl.Close()
	payload := bytes.Repeat([]byte{byte('a' + 7%26)}, 224)
	ptr, err := vl.Append(uint64(7), vlog.FlagPut, []byte(fmt.Sprintf("vk-%d", 7)), payload)
	if err != nil {
		t.Fatalf("append: %v", err)
	}
	rec, err := vl.ReadAt(ptr.Offset, ptr.Size)
	if err != nil || !bytes.Equal(rec.Value, payload) {
		t.Fatalf("readAt mismatch: %v", err)
	}
}

func TestValueLogEdgeCase_08(t *testing.T) {
	p := filepath.Join(t.TempDir(), "edge.vlog")
	vl, err := vlog.Open(p, uint64(8), false)
	if err != nil {
		t.Fatalf("open: %v", err)
	}
	defer vl.Close()
	payload := bytes.Repeat([]byte{byte('a' + 8%26)}, 256)
	ptr, err := vl.Append(uint64(8), vlog.FlagPut, []byte(fmt.Sprintf("vk-%d", 8)), payload)
	if err != nil {
		t.Fatalf("append: %v", err)
	}
	rec, err := vl.ReadAt(ptr.Offset, ptr.Size)
	if err != nil || !bytes.Equal(rec.Value, payload) {
		t.Fatalf("readAt mismatch: %v", err)
	}
}

func TestValueLogEdgeCase_09(t *testing.T) {
	p := filepath.Join(t.TempDir(), "edge.vlog")
	vl, err := vlog.Open(p, uint64(9), false)
	if err != nil {
		t.Fatalf("open: %v", err)
	}
	defer vl.Close()
	payload := bytes.Repeat([]byte{byte('a' + 9%26)}, 288)
	ptr, err := vl.Append(uint64(9), vlog.FlagPut, []byte(fmt.Sprintf("vk-%d", 9)), payload)
	if err != nil {
		t.Fatalf("append: %v", err)
	}
	rec, err := vl.ReadAt(ptr.Offset, ptr.Size)
	if err != nil || !bytes.Equal(rec.Value, payload) {
		t.Fatalf("readAt mismatch: %v", err)
	}
}

func TestValueLogEdgeCase_10(t *testing.T) {
	p := filepath.Join(t.TempDir(), "edge.vlog")
	vl, err := vlog.Open(p, uint64(10), false)
	if err != nil {
		t.Fatalf("open: %v", err)
	}
	defer vl.Close()
	payload := bytes.Repeat([]byte{byte('a' + 10%26)}, 320)
	ptr, err := vl.Append(uint64(10), vlog.FlagPut, []byte(fmt.Sprintf("vk-%d", 10)), payload)
	if err != nil {
		t.Fatalf("append: %v", err)
	}
	rec, err := vl.ReadAt(ptr.Offset, ptr.Size)
	if err != nil || !bytes.Equal(rec.Value, payload) {
		t.Fatalf("readAt mismatch: %v", err)
	}
}

func TestValueLogEdgeCase_11(t *testing.T) {
	p := filepath.Join(t.TempDir(), "edge.vlog")
	vl, err := vlog.Open(p, uint64(11), false)
	if err != nil {
		t.Fatalf("open: %v", err)
	}
	defer vl.Close()
	payload := bytes.Repeat([]byte{byte('a' + 11%26)}, 352)
	ptr, err := vl.Append(uint64(11), vlog.FlagPut, []byte(fmt.Sprintf("vk-%d", 11)), payload)
	if err != nil {
		t.Fatalf("append: %v", err)
	}
	rec, err := vl.ReadAt(ptr.Offset, ptr.Size)
	if err != nil || !bytes.Equal(rec.Value, payload) {
		t.Fatalf("readAt mismatch: %v", err)
	}
}

func TestValueLogEdgeCase_12(t *testing.T) {
	p := filepath.Join(t.TempDir(), "edge.vlog")
	vl, err := vlog.Open(p, uint64(12), false)
	if err != nil {
		t.Fatalf("open: %v", err)
	}
	defer vl.Close()
	payload := bytes.Repeat([]byte{byte('a' + 12%26)}, 384)
	ptr, err := vl.Append(uint64(12), vlog.FlagPut, []byte(fmt.Sprintf("vk-%d", 12)), payload)
	if err != nil {
		t.Fatalf("append: %v", err)
	}
	rec, err := vl.ReadAt(ptr.Offset, ptr.Size)
	if err != nil || !bytes.Equal(rec.Value, payload) {
		t.Fatalf("readAt mismatch: %v", err)
	}
}

func TestValueLogEdgeCase_13(t *testing.T) {
	p := filepath.Join(t.TempDir(), "edge.vlog")
	vl, err := vlog.Open(p, uint64(13), false)
	if err != nil {
		t.Fatalf("open: %v", err)
	}
	defer vl.Close()
	payload := bytes.Repeat([]byte{byte('a' + 13%26)}, 416)
	ptr, err := vl.Append(uint64(13), vlog.FlagPut, []byte(fmt.Sprintf("vk-%d", 13)), payload)
	if err != nil {
		t.Fatalf("append: %v", err)
	}
	rec, err := vl.ReadAt(ptr.Offset, ptr.Size)
	if err != nil || !bytes.Equal(rec.Value, payload) {
		t.Fatalf("readAt mismatch: %v", err)
	}
}

func TestValueLogEdgeCase_14(t *testing.T) {
	p := filepath.Join(t.TempDir(), "edge.vlog")
	vl, err := vlog.Open(p, uint64(14), false)
	if err != nil {
		t.Fatalf("open: %v", err)
	}
	defer vl.Close()
	payload := bytes.Repeat([]byte{byte('a' + 14%26)}, 448)
	ptr, err := vl.Append(uint64(14), vlog.FlagPut, []byte(fmt.Sprintf("vk-%d", 14)), payload)
	if err != nil {
		t.Fatalf("append: %v", err)
	}
	rec, err := vl.ReadAt(ptr.Offset, ptr.Size)
	if err != nil || !bytes.Equal(rec.Value, payload) {
		t.Fatalf("readAt mismatch: %v", err)
	}
}

func TestValueLogEdgeCase_15(t *testing.T) {
	p := filepath.Join(t.TempDir(), "edge.vlog")
	vl, err := vlog.Open(p, uint64(15), false)
	if err != nil {
		t.Fatalf("open: %v", err)
	}
	defer vl.Close()
	payload := bytes.Repeat([]byte{byte('a' + 15%26)}, 480)
	ptr, err := vl.Append(uint64(15), vlog.FlagPut, []byte(fmt.Sprintf("vk-%d", 15)), payload)
	if err != nil {
		t.Fatalf("append: %v", err)
	}
	rec, err := vl.ReadAt(ptr.Offset, ptr.Size)
	if err != nil || !bytes.Equal(rec.Value, payload) {
		t.Fatalf("readAt mismatch: %v", err)
	}
}

func TestValueLogEdgeCase_16(t *testing.T) {
	p := filepath.Join(t.TempDir(), "edge.vlog")
	vl, err := vlog.Open(p, uint64(16), false)
	if err != nil {
		t.Fatalf("open: %v", err)
	}
	defer vl.Close()
	payload := bytes.Repeat([]byte{byte('a' + 16%26)}, 512)
	ptr, err := vl.Append(uint64(16), vlog.FlagPut, []byte(fmt.Sprintf("vk-%d", 16)), payload)
	if err != nil {
		t.Fatalf("append: %v", err)
	}
	rec, err := vl.ReadAt(ptr.Offset, ptr.Size)
	if err != nil || !bytes.Equal(rec.Value, payload) {
		t.Fatalf("readAt mismatch: %v", err)
	}
}

func TestValueLogEdgeCase_17(t *testing.T) {
	p := filepath.Join(t.TempDir(), "edge.vlog")
	vl, err := vlog.Open(p, uint64(17), false)
	if err != nil {
		t.Fatalf("open: %v", err)
	}
	defer vl.Close()
	payload := bytes.Repeat([]byte{byte('a' + 17%26)}, 544)
	ptr, err := vl.Append(uint64(17), vlog.FlagPut, []byte(fmt.Sprintf("vk-%d", 17)), payload)
	if err != nil {
		t.Fatalf("append: %v", err)
	}
	rec, err := vl.ReadAt(ptr.Offset, ptr.Size)
	if err != nil || !bytes.Equal(rec.Value, payload) {
		t.Fatalf("readAt mismatch: %v", err)
	}
}

func TestValueLogEdgeCase_18(t *testing.T) {
	p := filepath.Join(t.TempDir(), "edge.vlog")
	vl, err := vlog.Open(p, uint64(18), false)
	if err != nil {
		t.Fatalf("open: %v", err)
	}
	defer vl.Close()
	payload := bytes.Repeat([]byte{byte('a' + 18%26)}, 576)
	ptr, err := vl.Append(uint64(18), vlog.FlagPut, []byte(fmt.Sprintf("vk-%d", 18)), payload)
	if err != nil {
		t.Fatalf("append: %v", err)
	}
	rec, err := vl.ReadAt(ptr.Offset, ptr.Size)
	if err != nil || !bytes.Equal(rec.Value, payload) {
		t.Fatalf("readAt mismatch: %v", err)
	}
}

func TestValueLogEdgeCase_19(t *testing.T) {
	p := filepath.Join(t.TempDir(), "edge.vlog")
	vl, err := vlog.Open(p, uint64(19), false)
	if err != nil {
		t.Fatalf("open: %v", err)
	}
	defer vl.Close()
	payload := bytes.Repeat([]byte{byte('a' + 19%26)}, 608)
	ptr, err := vl.Append(uint64(19), vlog.FlagPut, []byte(fmt.Sprintf("vk-%d", 19)), payload)
	if err != nil {
		t.Fatalf("append: %v", err)
	}
	rec, err := vl.ReadAt(ptr.Offset, ptr.Size)
	if err != nil || !bytes.Equal(rec.Value, payload) {
		t.Fatalf("readAt mismatch: %v", err)
	}
}
