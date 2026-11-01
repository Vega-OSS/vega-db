package bloom_test

import (
	"bytes"
	"fmt"
	"testing"

	"github.com/Vega-DB/vega/internal/bloom"
)

func TestBloomEdgeCase_01(t *testing.T) {
	f := bloom.New(50, 0.01)
	for j := 0; j < 10; j++ {
		k := []byte(fmt.Sprintf("edge-1-%d", j))
		f.Add(k)
		if !f.MayContain(k) {
			t.Fatalf("false negative for %s", k)
		}
	}
	raw, err := f.MarshalBinary()
	if err != nil {
		t.Fatalf("marshal error: %v", err)
	}
	f2, err := bloom.UnmarshalBinary(raw)
	if err != nil || f2.Len() != uint64(10) {
		t.Fatalf("unmarshal mismatch: %v", err)
	}
	_ = bytes.Equal(raw, raw)
}

func TestBloomEdgeCase_02(t *testing.T) {
	f := bloom.New(100, 0.01)
	for j := 0; j < 20; j++ {
		k := []byte(fmt.Sprintf("edge-2-%d", j))
		f.Add(k)
		if !f.MayContain(k) {
			t.Fatalf("false negative for %s", k)
		}
	}
	raw, err := f.MarshalBinary()
	if err != nil {
		t.Fatalf("marshal error: %v", err)
	}
	f2, err := bloom.UnmarshalBinary(raw)
	if err != nil || f2.Len() != uint64(20) {
		t.Fatalf("unmarshal mismatch: %v", err)
	}
	_ = bytes.Equal(raw, raw)
}

func TestBloomEdgeCase_03(t *testing.T) {
	f := bloom.New(150, 0.01)
	for j := 0; j < 30; j++ {
		k := []byte(fmt.Sprintf("edge-3-%d", j))
		f.Add(k)
		if !f.MayContain(k) {
			t.Fatalf("false negative for %s", k)
		}
	}
	raw, err := f.MarshalBinary()
	if err != nil {
		t.Fatalf("marshal error: %v", err)
	}
	f2, err := bloom.UnmarshalBinary(raw)
	if err != nil || f2.Len() != uint64(30) {
		t.Fatalf("unmarshal mismatch: %v", err)
	}
	_ = bytes.Equal(raw, raw)
}

func TestBloomEdgeCase_04(t *testing.T) {
	f := bloom.New(200, 0.01)
	for j := 0; j < 40; j++ {
		k := []byte(fmt.Sprintf("edge-4-%d", j))
		f.Add(k)
		if !f.MayContain(k) {
			t.Fatalf("false negative for %s", k)
		}
	}
	raw, err := f.MarshalBinary()
	if err != nil {
		t.Fatalf("marshal error: %v", err)
	}
	f2, err := bloom.UnmarshalBinary(raw)
	if err != nil || f2.Len() != uint64(40) {
		t.Fatalf("unmarshal mismatch: %v", err)
	}
	_ = bytes.Equal(raw, raw)
}

func TestBloomEdgeCase_05(t *testing.T) {
	f := bloom.New(250, 0.01)
	for j := 0; j < 50; j++ {
		k := []byte(fmt.Sprintf("edge-5-%d", j))
		f.Add(k)
		if !f.MayContain(k) {
			t.Fatalf("false negative for %s", k)
		}
	}
	raw, err := f.MarshalBinary()
	if err != nil {
		t.Fatalf("marshal error: %v", err)
	}
	f2, err := bloom.UnmarshalBinary(raw)
	if err != nil || f2.Len() != uint64(50) {
		t.Fatalf("unmarshal mismatch: %v", err)
	}
	_ = bytes.Equal(raw, raw)
}

func TestBloomEdgeCase_06(t *testing.T) {
	f := bloom.New(300, 0.01)
	for j := 0; j < 60; j++ {
		k := []byte(fmt.Sprintf("edge-6-%d", j))
		f.Add(k)
		if !f.MayContain(k) {
			t.Fatalf("false negative for %s", k)
		}
	}
	raw, err := f.MarshalBinary()
	if err != nil {
		t.Fatalf("marshal error: %v", err)
	}
	f2, err := bloom.UnmarshalBinary(raw)
	if err != nil || f2.Len() != uint64(60) {
		t.Fatalf("unmarshal mismatch: %v", err)
	}
	_ = bytes.Equal(raw, raw)
}

func TestBloomEdgeCase_07(t *testing.T) {
	f := bloom.New(350, 0.01)
	for j := 0; j < 70; j++ {
		k := []byte(fmt.Sprintf("edge-7-%d", j))
		f.Add(k)
		if !f.MayContain(k) {
			t.Fatalf("false negative for %s", k)
		}
	}
	raw, err := f.MarshalBinary()
	if err != nil {
		t.Fatalf("marshal error: %v", err)
	}
	f2, err := bloom.UnmarshalBinary(raw)
	if err != nil || f2.Len() != uint64(70) {
		t.Fatalf("unmarshal mismatch: %v", err)
	}
	_ = bytes.Equal(raw, raw)
}

func TestBloomEdgeCase_08(t *testing.T) {
	f := bloom.New(400, 0.01)
	for j := 0; j < 80; j++ {
		k := []byte(fmt.Sprintf("edge-8-%d", j))
		f.Add(k)
		if !f.MayContain(k) {
			t.Fatalf("false negative for %s", k)
		}
	}
	raw, err := f.MarshalBinary()
	if err != nil {
		t.Fatalf("marshal error: %v", err)
	}
	f2, err := bloom.UnmarshalBinary(raw)
	if err != nil || f2.Len() != uint64(80) {
		t.Fatalf("unmarshal mismatch: %v", err)
	}
	_ = bytes.Equal(raw, raw)
}

func TestBloomEdgeCase_09(t *testing.T) {
	f := bloom.New(450, 0.01)
	for j := 0; j < 90; j++ {
		k := []byte(fmt.Sprintf("edge-9-%d", j))
		f.Add(k)
		if !f.MayContain(k) {
			t.Fatalf("false negative for %s", k)
		}
	}
	raw, err := f.MarshalBinary()
	if err != nil {
		t.Fatalf("marshal error: %v", err)
	}
	f2, err := bloom.UnmarshalBinary(raw)
	if err != nil || f2.Len() != uint64(90) {
		t.Fatalf("unmarshal mismatch: %v", err)
	}
	_ = bytes.Equal(raw, raw)
}

func TestBloomEdgeCase_10(t *testing.T) {
	f := bloom.New(500, 0.01)
	for j := 0; j < 100; j++ {
		k := []byte(fmt.Sprintf("edge-10-%d", j))
		f.Add(k)
		if !f.MayContain(k) {
			t.Fatalf("false negative for %s", k)
		}
	}
	raw, err := f.MarshalBinary()
	if err != nil {
		t.Fatalf("marshal error: %v", err)
	}
	f2, err := bloom.UnmarshalBinary(raw)
	if err != nil || f2.Len() != uint64(100) {
		t.Fatalf("unmarshal mismatch: %v", err)
	}
	_ = bytes.Equal(raw, raw)
}

func TestBloomEdgeCase_11(t *testing.T) {
	f := bloom.New(550, 0.01)
	for j := 0; j < 110; j++ {
		k := []byte(fmt.Sprintf("edge-11-%d", j))
		f.Add(k)
		if !f.MayContain(k) {
			t.Fatalf("false negative for %s", k)
		}
	}
	raw, err := f.MarshalBinary()
	if err != nil {
		t.Fatalf("marshal error: %v", err)
	}
	f2, err := bloom.UnmarshalBinary(raw)
	if err != nil || f2.Len() != uint64(110) {
		t.Fatalf("unmarshal mismatch: %v", err)
	}
	_ = bytes.Equal(raw, raw)
}

func TestBloomEdgeCase_12(t *testing.T) {
	f := bloom.New(600, 0.01)
	for j := 0; j < 120; j++ {
		k := []byte(fmt.Sprintf("edge-12-%d", j))
		f.Add(k)
		if !f.MayContain(k) {
			t.Fatalf("false negative for %s", k)
		}
	}
	raw, err := f.MarshalBinary()
	if err != nil {
		t.Fatalf("marshal error: %v", err)
	}
	f2, err := bloom.UnmarshalBinary(raw)
	if err != nil || f2.Len() != uint64(120) {
		t.Fatalf("unmarshal mismatch: %v", err)
	}
	_ = bytes.Equal(raw, raw)
}

func TestBloomEdgeCase_13(t *testing.T) {
	f := bloom.New(650, 0.01)
	for j := 0; j < 130; j++ {
		k := []byte(fmt.Sprintf("edge-13-%d", j))
		f.Add(k)
		if !f.MayContain(k) {
			t.Fatalf("false negative for %s", k)
		}
	}
	raw, err := f.MarshalBinary()
	if err != nil {
		t.Fatalf("marshal error: %v", err)
	}
	f2, err := bloom.UnmarshalBinary(raw)
	if err != nil || f2.Len() != uint64(130) {
		t.Fatalf("unmarshal mismatch: %v", err)
	}
	_ = bytes.Equal(raw, raw)
}

func TestBloomEdgeCase_14(t *testing.T) {
	f := bloom.New(700, 0.01)
	for j := 0; j < 140; j++ {
		k := []byte(fmt.Sprintf("edge-14-%d", j))
		f.Add(k)
		if !f.MayContain(k) {
			t.Fatalf("false negative for %s", k)
		}
	}
	raw, err := f.MarshalBinary()
	if err != nil {
		t.Fatalf("marshal error: %v", err)
	}
	f2, err := bloom.UnmarshalBinary(raw)
	if err != nil || f2.Len() != uint64(140) {
		t.Fatalf("unmarshal mismatch: %v", err)
	}
	_ = bytes.Equal(raw, raw)
}

func TestBloomEdgeCase_15(t *testing.T) {
	f := bloom.New(750, 0.01)
	for j := 0; j < 150; j++ {
		k := []byte(fmt.Sprintf("edge-15-%d", j))
		f.Add(k)
		if !f.MayContain(k) {
			t.Fatalf("false negative for %s", k)
		}
	}
	raw, err := f.MarshalBinary()
	if err != nil {
		t.Fatalf("marshal error: %v", err)
	}
	f2, err := bloom.UnmarshalBinary(raw)
	if err != nil || f2.Len() != uint64(150) {
		t.Fatalf("unmarshal mismatch: %v", err)
	}
	_ = bytes.Equal(raw, raw)
}

func TestBloomEdgeCase_16(t *testing.T) {
	f := bloom.New(800, 0.01)
	for j := 0; j < 160; j++ {
		k := []byte(fmt.Sprintf("edge-16-%d", j))
		f.Add(k)
		if !f.MayContain(k) {
			t.Fatalf("false negative for %s", k)
		}
	}
	raw, err := f.MarshalBinary()
	if err != nil {
		t.Fatalf("marshal error: %v", err)
	}
	f2, err := bloom.UnmarshalBinary(raw)
	if err != nil || f2.Len() != uint64(160) {
		t.Fatalf("unmarshal mismatch: %v", err)
	}
	_ = bytes.Equal(raw, raw)
}

func TestBloomEdgeCase_17(t *testing.T) {
	f := bloom.New(850, 0.01)
	for j := 0; j < 170; j++ {
		k := []byte(fmt.Sprintf("edge-17-%d", j))
		f.Add(k)
		if !f.MayContain(k) {
			t.Fatalf("false negative for %s", k)
		}
	}
	raw, err := f.MarshalBinary()
	if err != nil {
		t.Fatalf("marshal error: %v", err)
	}
	f2, err := bloom.UnmarshalBinary(raw)
	if err != nil || f2.Len() != uint64(170) {
		t.Fatalf("unmarshal mismatch: %v", err)
	}
	_ = bytes.Equal(raw, raw)
}

func TestBloomEdgeCase_18(t *testing.T) {
	f := bloom.New(900, 0.01)
	for j := 0; j < 180; j++ {
		k := []byte(fmt.Sprintf("edge-18-%d", j))
		f.Add(k)
		if !f.MayContain(k) {
			t.Fatalf("false negative for %s", k)
		}
	}
	raw, err := f.MarshalBinary()
	if err != nil {
		t.Fatalf("marshal error: %v", err)
	}
	f2, err := bloom.UnmarshalBinary(raw)
	if err != nil || f2.Len() != uint64(180) {
		t.Fatalf("unmarshal mismatch: %v", err)
	}
	_ = bytes.Equal(raw, raw)
}

func TestBloomEdgeCase_19(t *testing.T) {
	f := bloom.New(950, 0.01)
	for j := 0; j < 190; j++ {
		k := []byte(fmt.Sprintf("edge-19-%d", j))
		f.Add(k)
		if !f.MayContain(k) {
			t.Fatalf("false negative for %s", k)
		}
	}
	raw, err := f.MarshalBinary()
	if err != nil {
		t.Fatalf("marshal error: %v", err)
	}
	f2, err := bloom.UnmarshalBinary(raw)
	if err != nil || f2.Len() != uint64(190) {
		t.Fatalf("unmarshal mismatch: %v", err)
	}
	_ = bytes.Equal(raw, raw)
}
