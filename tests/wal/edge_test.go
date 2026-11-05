package wal_test

import (
	"fmt"
	"path/filepath"
	"testing"

	"github.com/Vega-DB/vega/internal/wal"
)

func TestWALEdgeCase_01(t *testing.T) {
	p := filepath.Join(t.TempDir(), "edge.wal")
	w, err := wal.Open(p, wal.SyncNever)
	if err != nil {
		t.Fatalf("open: %v", err)
	}
	for j := uint64(1); j <= 3; j++ {
		if err := w.Append(wal.Record{
			SeqID: j,
			Type:  wal.RecordPut,
			Key:   []byte(fmt.Sprintf("wk-1-%d", j)),
			Value: []byte("val"),
		}); err != nil {
			t.Fatalf("append: %v", err)
		}
	}
	_ = w.Sync()
	_ = w.Close()
	recs, err := wal.Replay(p)
	if err != nil || len(recs) != 3 {
		t.Fatalf("replay got %d err=%v", len(recs), err)
	}
}

func TestWALEdgeCase_02(t *testing.T) {
	p := filepath.Join(t.TempDir(), "edge.wal")
	w, err := wal.Open(p, wal.SyncNever)
	if err != nil {
		t.Fatalf("open: %v", err)
	}
	for j := uint64(1); j <= 4; j++ {
		if err := w.Append(wal.Record{
			SeqID: j,
			Type:  wal.RecordPut,
			Key:   []byte(fmt.Sprintf("wk-2-%d", j)),
			Value: []byte("val"),
		}); err != nil {
			t.Fatalf("append: %v", err)
		}
	}
	_ = w.Sync()
	_ = w.Close()
	recs, err := wal.Replay(p)
	if err != nil || len(recs) != 4 {
		t.Fatalf("replay got %d err=%v", len(recs), err)
	}
}

func TestWALEdgeCase_03(t *testing.T) {
	p := filepath.Join(t.TempDir(), "edge.wal")
	w, err := wal.Open(p, wal.SyncNever)
	if err != nil {
		t.Fatalf("open: %v", err)
	}
	for j := uint64(1); j <= 5; j++ {
		if err := w.Append(wal.Record{
			SeqID: j,
			Type:  wal.RecordPut,
			Key:   []byte(fmt.Sprintf("wk-3-%d", j)),
			Value: []byte("val"),
		}); err != nil {
			t.Fatalf("append: %v", err)
		}
	}
	_ = w.Sync()
	_ = w.Close()
	recs, err := wal.Replay(p)
	if err != nil || len(recs) != 5 {
		t.Fatalf("replay got %d err=%v", len(recs), err)
	}
}

func TestWALEdgeCase_04(t *testing.T) {
	p := filepath.Join(t.TempDir(), "edge.wal")
	w, err := wal.Open(p, wal.SyncNever)
	if err != nil {
		t.Fatalf("open: %v", err)
	}
	for j := uint64(1); j <= 6; j++ {
		if err := w.Append(wal.Record{
			SeqID: j,
			Type:  wal.RecordPut,
			Key:   []byte(fmt.Sprintf("wk-4-%d", j)),
			Value: []byte("val"),
		}); err != nil {
			t.Fatalf("append: %v", err)
		}
	}
	_ = w.Sync()
	_ = w.Close()
	recs, err := wal.Replay(p)
	if err != nil || len(recs) != 6 {
		t.Fatalf("replay got %d err=%v", len(recs), err)
	}
}

func TestWALEdgeCase_05(t *testing.T) {
	p := filepath.Join(t.TempDir(), "edge.wal")
	w, err := wal.Open(p, wal.SyncNever)
	if err != nil {
		t.Fatalf("open: %v", err)
	}
	for j := uint64(1); j <= 7; j++ {
		if err := w.Append(wal.Record{
			SeqID: j,
			Type:  wal.RecordPut,
			Key:   []byte(fmt.Sprintf("wk-5-%d", j)),
			Value: []byte("val"),
		}); err != nil {
			t.Fatalf("append: %v", err)
		}
	}
	_ = w.Sync()
	_ = w.Close()
	recs, err := wal.Replay(p)
	if err != nil || len(recs) != 7 {
		t.Fatalf("replay got %d err=%v", len(recs), err)
	}
}

func TestWALEdgeCase_06(t *testing.T) {
	p := filepath.Join(t.TempDir(), "edge.wal")
	w, err := wal.Open(p, wal.SyncNever)
	if err != nil {
		t.Fatalf("open: %v", err)
	}
	for j := uint64(1); j <= 8; j++ {
		if err := w.Append(wal.Record{
			SeqID: j,
			Type:  wal.RecordPut,
			Key:   []byte(fmt.Sprintf("wk-6-%d", j)),
			Value: []byte("val"),
		}); err != nil {
			t.Fatalf("append: %v", err)
		}
	}
	_ = w.Sync()
	_ = w.Close()
	recs, err := wal.Replay(p)
	if err != nil || len(recs) != 8 {
		t.Fatalf("replay got %d err=%v", len(recs), err)
	}
}

func TestWALEdgeCase_07(t *testing.T) {
	p := filepath.Join(t.TempDir(), "edge.wal")
	w, err := wal.Open(p, wal.SyncNever)
	if err != nil {
		t.Fatalf("open: %v", err)
	}
	for j := uint64(1); j <= 9; j++ {
		if err := w.Append(wal.Record{
			SeqID: j,
			Type:  wal.RecordPut,
			Key:   []byte(fmt.Sprintf("wk-7-%d", j)),
			Value: []byte("val"),
		}); err != nil {
			t.Fatalf("append: %v", err)
		}
	}
	_ = w.Sync()
	_ = w.Close()
	recs, err := wal.Replay(p)
	if err != nil || len(recs) != 9 {
		t.Fatalf("replay got %d err=%v", len(recs), err)
	}
}

func TestWALEdgeCase_08(t *testing.T) {
	p := filepath.Join(t.TempDir(), "edge.wal")
	w, err := wal.Open(p, wal.SyncNever)
	if err != nil {
		t.Fatalf("open: %v", err)
	}
	for j := uint64(1); j <= 10; j++ {
		if err := w.Append(wal.Record{
			SeqID: j,
			Type:  wal.RecordPut,
			Key:   []byte(fmt.Sprintf("wk-8-%d", j)),
			Value: []byte("val"),
		}); err != nil {
			t.Fatalf("append: %v", err)
		}
	}
	_ = w.Sync()
	_ = w.Close()
	recs, err := wal.Replay(p)
	if err != nil || len(recs) != 10 {
		t.Fatalf("replay got %d err=%v", len(recs), err)
	}
}

func TestWALEdgeCase_09(t *testing.T) {
	p := filepath.Join(t.TempDir(), "edge.wal")
	w, err := wal.Open(p, wal.SyncNever)
	if err != nil {
		t.Fatalf("open: %v", err)
	}
	for j := uint64(1); j <= 11; j++ {
		if err := w.Append(wal.Record{
			SeqID: j,
			Type:  wal.RecordPut,
			Key:   []byte(fmt.Sprintf("wk-9-%d", j)),
			Value: []byte("val"),
		}); err != nil {
			t.Fatalf("append: %v", err)
		}
	}
	_ = w.Sync()
	_ = w.Close()
	recs, err := wal.Replay(p)
	if err != nil || len(recs) != 11 {
		t.Fatalf("replay got %d err=%v", len(recs), err)
	}
}

func TestWALEdgeCase_10(t *testing.T) {
	p := filepath.Join(t.TempDir(), "edge.wal")
	w, err := wal.Open(p, wal.SyncNever)
	if err != nil {
		t.Fatalf("open: %v", err)
	}
	for j := uint64(1); j <= 12; j++ {
		if err := w.Append(wal.Record{
			SeqID: j,
			Type:  wal.RecordPut,
			Key:   []byte(fmt.Sprintf("wk-10-%d", j)),
			Value: []byte("val"),
		}); err != nil {
			t.Fatalf("append: %v", err)
		}
	}
	_ = w.Sync()
	_ = w.Close()
	recs, err := wal.Replay(p)
	if err != nil || len(recs) != 12 {
		t.Fatalf("replay got %d err=%v", len(recs), err)
	}
}

func TestWALEdgeCase_11(t *testing.T) {
	p := filepath.Join(t.TempDir(), "edge.wal")
	w, err := wal.Open(p, wal.SyncNever)
	if err != nil {
		t.Fatalf("open: %v", err)
	}
	for j := uint64(1); j <= 13; j++ {
		if err := w.Append(wal.Record{
			SeqID: j,
			Type:  wal.RecordPut,
			Key:   []byte(fmt.Sprintf("wk-11-%d", j)),
			Value: []byte("val"),
		}); err != nil {
			t.Fatalf("append: %v", err)
		}
	}
	_ = w.Sync()
	_ = w.Close()
	recs, err := wal.Replay(p)
	if err != nil || len(recs) != 13 {
		t.Fatalf("replay got %d err=%v", len(recs), err)
	}
}

func TestWALEdgeCase_12(t *testing.T) {
	p := filepath.Join(t.TempDir(), "edge.wal")
	w, err := wal.Open(p, wal.SyncNever)
	if err != nil {
		t.Fatalf("open: %v", err)
	}
	for j := uint64(1); j <= 14; j++ {
		if err := w.Append(wal.Record{
			SeqID: j,
			Type:  wal.RecordPut,
			Key:   []byte(fmt.Sprintf("wk-12-%d", j)),
			Value: []byte("val"),
		}); err != nil {
			t.Fatalf("append: %v", err)
		}
	}
	_ = w.Sync()
	_ = w.Close()
	recs, err := wal.Replay(p)
	if err != nil || len(recs) != 14 {
		t.Fatalf("replay got %d err=%v", len(recs), err)
	}
}

func TestWALEdgeCase_13(t *testing.T) {
	p := filepath.Join(t.TempDir(), "edge.wal")
	w, err := wal.Open(p, wal.SyncNever)
	if err != nil {
		t.Fatalf("open: %v", err)
	}
	for j := uint64(1); j <= 15; j++ {
		if err := w.Append(wal.Record{
			SeqID: j,
			Type:  wal.RecordPut,
			Key:   []byte(fmt.Sprintf("wk-13-%d", j)),
			Value: []byte("val"),
		}); err != nil {
			t.Fatalf("append: %v", err)
		}
	}
	_ = w.Sync()
	_ = w.Close()
	recs, err := wal.Replay(p)
	if err != nil || len(recs) != 15 {
		t.Fatalf("replay got %d err=%v", len(recs), err)
	}
}

func TestWALEdgeCase_14(t *testing.T) {
	p := filepath.Join(t.TempDir(), "edge.wal")
	w, err := wal.Open(p, wal.SyncNever)
	if err != nil {
		t.Fatalf("open: %v", err)
	}
	for j := uint64(1); j <= 16; j++ {
		if err := w.Append(wal.Record{
			SeqID: j,
			Type:  wal.RecordPut,
			Key:   []byte(fmt.Sprintf("wk-14-%d", j)),
			Value: []byte("val"),
		}); err != nil {
			t.Fatalf("append: %v", err)
		}
	}
	_ = w.Sync()
	_ = w.Close()
	recs, err := wal.Replay(p)
	if err != nil || len(recs) != 16 {
		t.Fatalf("replay got %d err=%v", len(recs), err)
	}
}

func TestWALEdgeCase_15(t *testing.T) {
	p := filepath.Join(t.TempDir(), "edge.wal")
	w, err := wal.Open(p, wal.SyncNever)
	if err != nil {
		t.Fatalf("open: %v", err)
	}
	for j := uint64(1); j <= 17; j++ {
		if err := w.Append(wal.Record{
			SeqID: j,
			Type:  wal.RecordPut,
			Key:   []byte(fmt.Sprintf("wk-15-%d", j)),
			Value: []byte("val"),
		}); err != nil {
			t.Fatalf("append: %v", err)
		}
	}
	_ = w.Sync()
	_ = w.Close()
	recs, err := wal.Replay(p)
	if err != nil || len(recs) != 17 {
		t.Fatalf("replay got %d err=%v", len(recs), err)
	}
}

func TestWALEdgeCase_16(t *testing.T) {
	p := filepath.Join(t.TempDir(), "edge.wal")
	w, err := wal.Open(p, wal.SyncNever)
	if err != nil {
		t.Fatalf("open: %v", err)
	}
	for j := uint64(1); j <= 18; j++ {
		if err := w.Append(wal.Record{
			SeqID: j,
			Type:  wal.RecordPut,
			Key:   []byte(fmt.Sprintf("wk-16-%d", j)),
			Value: []byte("val"),
		}); err != nil {
			t.Fatalf("append: %v", err)
		}
	}
	_ = w.Sync()
	_ = w.Close()
	recs, err := wal.Replay(p)
	if err != nil || len(recs) != 18 {
		t.Fatalf("replay got %d err=%v", len(recs), err)
	}
}

func TestWALEdgeCase_17(t *testing.T) {
	p := filepath.Join(t.TempDir(), "edge.wal")
	w, err := wal.Open(p, wal.SyncNever)
	if err != nil {
		t.Fatalf("open: %v", err)
	}
	for j := uint64(1); j <= 19; j++ {
		if err := w.Append(wal.Record{
			SeqID: j,
			Type:  wal.RecordPut,
			Key:   []byte(fmt.Sprintf("wk-17-%d", j)),
			Value: []byte("val"),
		}); err != nil {
			t.Fatalf("append: %v", err)
		}
	}
	_ = w.Sync()
	_ = w.Close()
	recs, err := wal.Replay(p)
	if err != nil || len(recs) != 19 {
		t.Fatalf("replay got %d err=%v", len(recs), err)
	}
}

func TestWALEdgeCase_18(t *testing.T) {
	p := filepath.Join(t.TempDir(), "edge.wal")
	w, err := wal.Open(p, wal.SyncNever)
	if err != nil {
		t.Fatalf("open: %v", err)
	}
	for j := uint64(1); j <= 20; j++ {
		if err := w.Append(wal.Record{
			SeqID: j,
			Type:  wal.RecordPut,
			Key:   []byte(fmt.Sprintf("wk-18-%d", j)),
			Value: []byte("val"),
		}); err != nil {
			t.Fatalf("append: %v", err)
		}
	}
	_ = w.Sync()
	_ = w.Close()
	recs, err := wal.Replay(p)
	if err != nil || len(recs) != 20 {
		t.Fatalf("replay got %d err=%v", len(recs), err)
	}
}

func TestWALEdgeCase_19(t *testing.T) {
	p := filepath.Join(t.TempDir(), "edge.wal")
	w, err := wal.Open(p, wal.SyncNever)
	if err != nil {
		t.Fatalf("open: %v", err)
	}
	for j := uint64(1); j <= 21; j++ {
		if err := w.Append(wal.Record{
			SeqID: j,
			Type:  wal.RecordPut,
			Key:   []byte(fmt.Sprintf("wk-19-%d", j)),
			Value: []byte("val"),
		}); err != nil {
			t.Fatalf("append: %v", err)
		}
	}
	_ = w.Sync()
	_ = w.Close()
	recs, err := wal.Replay(p)
	if err != nil || len(recs) != 21 {
		t.Fatalf("replay got %d err=%v", len(recs), err)
	}
}
