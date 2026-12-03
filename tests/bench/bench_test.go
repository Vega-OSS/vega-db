package bench_test

import (
	"bytes"
	"context"
	"fmt"
	"testing"

	"github.com/Vega-DB/vega/internal/engine"
)

func BenchmarkEnginePut_64B(b *testing.B) {
	cfg := engine.DefaultConfig(b.TempDir())
	cfg.GCThresholdBytes = 64 * 1024 * 1024
	eng, err := engine.Open(cfg)
	if err != nil {
		b.Fatalf("Open: %v", err)
	}
	defer eng.Close()
	ctx := context.Background()
	val := bytes.Repeat([]byte("x"), 64)
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = eng.Put(ctx, []byte(fmt.Sprintf("bk-%08d", i)), val)
	}
}

func BenchmarkEnginePut_512B(b *testing.B) {
	cfg := engine.DefaultConfig(b.TempDir())
	cfg.GCThresholdBytes = 64 * 1024 * 1024
	eng, err := engine.Open(cfg)
	if err != nil {
		b.Fatalf("Open: %v", err)
	}
	defer eng.Close()
	ctx := context.Background()
	val := bytes.Repeat([]byte("x"), 512)
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = eng.Put(ctx, []byte(fmt.Sprintf("bk-%08d", i)), val)
	}
}

func BenchmarkEnginePut_1024B(b *testing.B) {
	cfg := engine.DefaultConfig(b.TempDir())
	cfg.GCThresholdBytes = 64 * 1024 * 1024
	eng, err := engine.Open(cfg)
	if err != nil {
		b.Fatalf("Open: %v", err)
	}
	defer eng.Close()
	ctx := context.Background()
	val := bytes.Repeat([]byte("x"), 1024)
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = eng.Put(ctx, []byte(fmt.Sprintf("bk-%08d", i)), val)
	}
}

func BenchmarkEnginePut_4096B(b *testing.B) {
	cfg := engine.DefaultConfig(b.TempDir())
	cfg.GCThresholdBytes = 64 * 1024 * 1024
	eng, err := engine.Open(cfg)
	if err != nil {
		b.Fatalf("Open: %v", err)
	}
	defer eng.Close()
	ctx := context.Background()
	val := bytes.Repeat([]byte("x"), 4096)
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = eng.Put(ctx, []byte(fmt.Sprintf("bk-%08d", i)), val)
	}
}

func BenchmarkEnginePut_16384B(b *testing.B) {
	cfg := engine.DefaultConfig(b.TempDir())
	cfg.GCThresholdBytes = 64 * 1024 * 1024
	eng, err := engine.Open(cfg)
	if err != nil {
		b.Fatalf("Open: %v", err)
	}
	defer eng.Close()
	ctx := context.Background()
	val := bytes.Repeat([]byte("x"), 16384)
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = eng.Put(ctx, []byte(fmt.Sprintf("bk-%08d", i)), val)
	}
}

func BenchmarkEngineGet_64B(b *testing.B) {
	cfg := engine.DefaultConfig(b.TempDir())
	eng, err := engine.Open(cfg)
	if err != nil {
		b.Fatalf("Open: %v", err)
	}
	defer eng.Close()
	ctx := context.Background()
	val := bytes.Repeat([]byte("y"), 64)
	for i := 0; i < 500; i++ {
		_ = eng.Put(ctx, []byte(fmt.Sprintf("gk-%04d", i)), val)
	}
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, _ = eng.Get(ctx, []byte(fmt.Sprintf("gk-%04d", i%500)))
	}
}

func BenchmarkEngineGet_1024B(b *testing.B) {
	cfg := engine.DefaultConfig(b.TempDir())
	eng, err := engine.Open(cfg)
	if err != nil {
		b.Fatalf("Open: %v", err)
	}
	defer eng.Close()
	ctx := context.Background()
	val := bytes.Repeat([]byte("y"), 1024)
	for i := 0; i < 500; i++ {
		_ = eng.Put(ctx, []byte(fmt.Sprintf("gk-%04d", i)), val)
	}
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, _ = eng.Get(ctx, []byte(fmt.Sprintf("gk-%04d", i%500)))
	}
}

func BenchmarkEngineGet_4096B(b *testing.B) {
	cfg := engine.DefaultConfig(b.TempDir())
	eng, err := engine.Open(cfg)
	if err != nil {
		b.Fatalf("Open: %v", err)
	}
	defer eng.Close()
	ctx := context.Background()
	val := bytes.Repeat([]byte("y"), 4096)
	for i := 0; i < 500; i++ {
		_ = eng.Put(ctx, []byte(fmt.Sprintf("gk-%04d", i)), val)
	}
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, _ = eng.Get(ctx, []byte(fmt.Sprintf("gk-%04d", i%500)))
	}
}
