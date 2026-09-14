package bloom_test

import (
	"fmt"
	"testing"

	"github.com/Vega-DB/vega/internal/bloom"
)

func TestBloomFilterBasicMembership(t *testing.T) {
	f := bloom.New(1000, 0.01)
	for i := 0; i < 1000; i++ {
		key := []byte(fmt.Sprintf("key-%05d", i))
		f.Add(key)
	}
	if f.Len() != 1000 {
		t.Fatalf("expected Len 1000, got %d", f.Len())
	}
	for i := 0; i < 1000; i++ {
		key := []byte(fmt.Sprintf("key-%05d", i))
		if !f.MayContain(key) {
			t.Fatalf("false negative for %s", key)
		}
	}

	falsePositives := 0
	trials := 10000
	for i := 1000; i < 1000+trials; i++ {
		key := []byte(fmt.Sprintf("key-%05d", i))
		if f.MayContain(key) {
			falsePositives++
		}
	}
	actualFPR := float64(falsePositives) / float64(trials)
	if actualFPR > 0.03 {
		t.Fatalf("false positive rate too high: %.4f", actualFPR)
	}
}

func TestBloomFilterMarshalRoundtrip(t *testing.T) {
	f := bloom.New(500, 0.01)
	for i := 0; i < 250; i++ {
		f.Add([]byte(fmt.Sprintf("item-%d", i)))
	}

	raw, err := f.MarshalBinary()
	if err != nil {
		t.Fatalf("MarshalBinary failed: %v", err)
	}

	restored, err := bloom.UnmarshalBinary(raw)
	if err != nil {
		t.Fatalf("UnmarshalBinary failed: %v", err)
	}

	if restored.BitCount() != f.BitCount() || restored.HashCount() != f.HashCount() || restored.Len() != f.Len() {
		t.Fatalf("metadata mismatch after unmarshal")
	}

	for i := 0; i < 250; i++ {
		if !restored.MayContain([]byte(fmt.Sprintf("item-%d", i))) {
			t.Fatalf("missing item-%d after unmarshal", i)
		}
	}
}

func TestBloomFilterInvalidDataAndReset(t *testing.T) {
	if _, err := bloom.UnmarshalBinary([]byte{1, 2, 3}); err == nil {
		t.Fatalf("expected error on truncated data")
	}

	f := bloom.New(100, 0.01)
	f.Add([]byte("alpha"))
	if !f.MayContain([]byte("alpha")) {
		t.Fatalf("expected alpha to be present")
	}
	f.Reset()
	if f.Len() != 0 || f.MayContain([]byte("alpha")) {
		t.Fatalf("expected filter to be empty after Reset")
	}
}
