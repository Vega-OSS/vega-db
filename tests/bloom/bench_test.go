package bloom_test

import (
	"fmt"
	"testing"

	"github.com/Vega-DB/vega/internal/bloom"
)

func BenchmarkBloomAdd(b *testing.B) {
	f := bloom.New(uint64(b.N+1), 0.01)
	key := []byte("benchmark-key-000001")
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		f.Add(key)
	}
}

func BenchmarkBloomMayContain(b *testing.B) {
	f := bloom.New(10000, 0.01)
	for i := 0; i < 10000; i++ {
		f.Add([]byte(fmt.Sprintf("key-%d", i)))
	}
	probe := []byte("key-5000")
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = f.MayContain(probe)
	}
}
