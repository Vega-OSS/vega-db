package engine_test

import (
	"context"
	"fmt"
	"sync"
	"testing"

	"github.com/Vega-DB/vega/internal/engine"
)

func TestEngineConcurrency_01(t *testing.T) {
	cfg := engine.DefaultConfig(t.TempDir())
	cfg.GCThresholdBytes = 8192
	eng, err := engine.Open(cfg)
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	defer eng.Close()
	ctx := context.Background()
	var wg sync.WaitGroup
	for g := 0; g < 4; g++ {
		wg.Add(1)
		go func(gid int) {
			defer wg.Done()
			for j := 0; j < 10; j++ {
				k := []byte(fmt.Sprintf("ck-%d-%d-%d", 1, gid, j))
				_ = eng.Put(ctx, k, []byte("concurrent-value-payload"))
				_, _ = eng.Get(ctx, k)
			}
		}(g)
	}
	wg.Wait()
	eng.WaitGC()
}

func TestEngineConcurrency_02(t *testing.T) {
	cfg := engine.DefaultConfig(t.TempDir())
	cfg.GCThresholdBytes = 8192
	eng, err := engine.Open(cfg)
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	defer eng.Close()
	ctx := context.Background()
	var wg sync.WaitGroup
	for g := 0; g < 4; g++ {
		wg.Add(1)
		go func(gid int) {
			defer wg.Done()
			for j := 0; j < 10; j++ {
				k := []byte(fmt.Sprintf("ck-%d-%d-%d", 2, gid, j))
				_ = eng.Put(ctx, k, []byte("concurrent-value-payload"))
				_, _ = eng.Get(ctx, k)
			}
		}(g)
	}
	wg.Wait()
	eng.WaitGC()
}

func TestEngineConcurrency_03(t *testing.T) {
	cfg := engine.DefaultConfig(t.TempDir())
	cfg.GCThresholdBytes = 8192
	eng, err := engine.Open(cfg)
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	defer eng.Close()
	ctx := context.Background()
	var wg sync.WaitGroup
	for g := 0; g < 4; g++ {
		wg.Add(1)
		go func(gid int) {
			defer wg.Done()
			for j := 0; j < 10; j++ {
				k := []byte(fmt.Sprintf("ck-%d-%d-%d", 3, gid, j))
				_ = eng.Put(ctx, k, []byte("concurrent-value-payload"))
				_, _ = eng.Get(ctx, k)
			}
		}(g)
	}
	wg.Wait()
	eng.WaitGC()
}

func TestEngineConcurrency_04(t *testing.T) {
	cfg := engine.DefaultConfig(t.TempDir())
	cfg.GCThresholdBytes = 8192
	eng, err := engine.Open(cfg)
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	defer eng.Close()
	ctx := context.Background()
	var wg sync.WaitGroup
	for g := 0; g < 4; g++ {
		wg.Add(1)
		go func(gid int) {
			defer wg.Done()
			for j := 0; j < 10; j++ {
				k := []byte(fmt.Sprintf("ck-%d-%d-%d", 4, gid, j))
				_ = eng.Put(ctx, k, []byte("concurrent-value-payload"))
				_, _ = eng.Get(ctx, k)
			}
		}(g)
	}
	wg.Wait()
	eng.WaitGC()
}

func TestEngineConcurrency_05(t *testing.T) {
	cfg := engine.DefaultConfig(t.TempDir())
	cfg.GCThresholdBytes = 8192
	eng, err := engine.Open(cfg)
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	defer eng.Close()
	ctx := context.Background()
	var wg sync.WaitGroup
	for g := 0; g < 4; g++ {
		wg.Add(1)
		go func(gid int) {
			defer wg.Done()
			for j := 0; j < 10; j++ {
				k := []byte(fmt.Sprintf("ck-%d-%d-%d", 5, gid, j))
				_ = eng.Put(ctx, k, []byte("concurrent-value-payload"))
				_, _ = eng.Get(ctx, k)
			}
		}(g)
	}
	wg.Wait()
	eng.WaitGC()
}

func TestEngineConcurrency_06(t *testing.T) {
	cfg := engine.DefaultConfig(t.TempDir())
	cfg.GCThresholdBytes = 8192
	eng, err := engine.Open(cfg)
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	defer eng.Close()
	ctx := context.Background()
	var wg sync.WaitGroup
	for g := 0; g < 4; g++ {
		wg.Add(1)
		go func(gid int) {
			defer wg.Done()
			for j := 0; j < 10; j++ {
				k := []byte(fmt.Sprintf("ck-%d-%d-%d", 6, gid, j))
				_ = eng.Put(ctx, k, []byte("concurrent-value-payload"))
				_, _ = eng.Get(ctx, k)
			}
		}(g)
	}
	wg.Wait()
	eng.WaitGC()
}

func TestEngineConcurrency_07(t *testing.T) {
	cfg := engine.DefaultConfig(t.TempDir())
	cfg.GCThresholdBytes = 8192
	eng, err := engine.Open(cfg)
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	defer eng.Close()
	ctx := context.Background()
	var wg sync.WaitGroup
	for g := 0; g < 4; g++ {
		wg.Add(1)
		go func(gid int) {
			defer wg.Done()
			for j := 0; j < 10; j++ {
				k := []byte(fmt.Sprintf("ck-%d-%d-%d", 7, gid, j))
				_ = eng.Put(ctx, k, []byte("concurrent-value-payload"))
				_, _ = eng.Get(ctx, k)
			}
		}(g)
	}
	wg.Wait()
	eng.WaitGC()
}

func TestEngineConcurrency_08(t *testing.T) {
	cfg := engine.DefaultConfig(t.TempDir())
	cfg.GCThresholdBytes = 8192
	eng, err := engine.Open(cfg)
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	defer eng.Close()
	ctx := context.Background()
	var wg sync.WaitGroup
	for g := 0; g < 4; g++ {
		wg.Add(1)
		go func(gid int) {
			defer wg.Done()
			for j := 0; j < 10; j++ {
				k := []byte(fmt.Sprintf("ck-%d-%d-%d", 8, gid, j))
				_ = eng.Put(ctx, k, []byte("concurrent-value-payload"))
				_, _ = eng.Get(ctx, k)
			}
		}(g)
	}
	wg.Wait()
	eng.WaitGC()
}

func TestEngineConcurrency_09(t *testing.T) {
	cfg := engine.DefaultConfig(t.TempDir())
	cfg.GCThresholdBytes = 8192
	eng, err := engine.Open(cfg)
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	defer eng.Close()
	ctx := context.Background()
	var wg sync.WaitGroup
	for g := 0; g < 4; g++ {
		wg.Add(1)
		go func(gid int) {
			defer wg.Done()
			for j := 0; j < 10; j++ {
				k := []byte(fmt.Sprintf("ck-%d-%d-%d", 9, gid, j))
				_ = eng.Put(ctx, k, []byte("concurrent-value-payload"))
				_, _ = eng.Get(ctx, k)
			}
		}(g)
	}
	wg.Wait()
	eng.WaitGC()
}

func TestEngineConcurrency_10(t *testing.T) {
	cfg := engine.DefaultConfig(t.TempDir())
	cfg.GCThresholdBytes = 8192
	eng, err := engine.Open(cfg)
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	defer eng.Close()
	ctx := context.Background()
	var wg sync.WaitGroup
	for g := 0; g < 4; g++ {
		wg.Add(1)
		go func(gid int) {
			defer wg.Done()
			for j := 0; j < 10; j++ {
				k := []byte(fmt.Sprintf("ck-%d-%d-%d", 10, gid, j))
				_ = eng.Put(ctx, k, []byte("concurrent-value-payload"))
				_, _ = eng.Get(ctx, k)
			}
		}(g)
	}
	wg.Wait()
	eng.WaitGC()
}

func TestEngineConcurrency_11(t *testing.T) {
	cfg := engine.DefaultConfig(t.TempDir())
	cfg.GCThresholdBytes = 8192
	eng, err := engine.Open(cfg)
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	defer eng.Close()
	ctx := context.Background()
	var wg sync.WaitGroup
	for g := 0; g < 4; g++ {
		wg.Add(1)
		go func(gid int) {
			defer wg.Done()
			for j := 0; j < 10; j++ {
				k := []byte(fmt.Sprintf("ck-%d-%d-%d", 11, gid, j))
				_ = eng.Put(ctx, k, []byte("concurrent-value-payload"))
				_, _ = eng.Get(ctx, k)
			}
		}(g)
	}
	wg.Wait()
	eng.WaitGC()
}

func TestEngineConcurrency_12(t *testing.T) {
	cfg := engine.DefaultConfig(t.TempDir())
	cfg.GCThresholdBytes = 8192
	eng, err := engine.Open(cfg)
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	defer eng.Close()
	ctx := context.Background()
	var wg sync.WaitGroup
	for g := 0; g < 4; g++ {
		wg.Add(1)
		go func(gid int) {
			defer wg.Done()
			for j := 0; j < 10; j++ {
				k := []byte(fmt.Sprintf("ck-%d-%d-%d", 12, gid, j))
				_ = eng.Put(ctx, k, []byte("concurrent-value-payload"))
				_, _ = eng.Get(ctx, k)
			}
		}(g)
	}
	wg.Wait()
	eng.WaitGC()
}

func TestEngineConcurrency_13(t *testing.T) {
	cfg := engine.DefaultConfig(t.TempDir())
	cfg.GCThresholdBytes = 8192
	eng, err := engine.Open(cfg)
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	defer eng.Close()
	ctx := context.Background()
	var wg sync.WaitGroup
	for g := 0; g < 4; g++ {
		wg.Add(1)
		go func(gid int) {
			defer wg.Done()
			for j := 0; j < 10; j++ {
				k := []byte(fmt.Sprintf("ck-%d-%d-%d", 13, gid, j))
				_ = eng.Put(ctx, k, []byte("concurrent-value-payload"))
				_, _ = eng.Get(ctx, k)
			}
		}(g)
	}
	wg.Wait()
	eng.WaitGC()
}

func TestEngineConcurrency_14(t *testing.T) {
	cfg := engine.DefaultConfig(t.TempDir())
	cfg.GCThresholdBytes = 8192
	eng, err := engine.Open(cfg)
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	defer eng.Close()
	ctx := context.Background()
	var wg sync.WaitGroup
	for g := 0; g < 4; g++ {
		wg.Add(1)
		go func(gid int) {
			defer wg.Done()
			for j := 0; j < 10; j++ {
				k := []byte(fmt.Sprintf("ck-%d-%d-%d", 14, gid, j))
				_ = eng.Put(ctx, k, []byte("concurrent-value-payload"))
				_, _ = eng.Get(ctx, k)
			}
		}(g)
	}
	wg.Wait()
	eng.WaitGC()
}

func TestEngineConcurrency_15(t *testing.T) {
	cfg := engine.DefaultConfig(t.TempDir())
	cfg.GCThresholdBytes = 8192
	eng, err := engine.Open(cfg)
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	defer eng.Close()
	ctx := context.Background()
	var wg sync.WaitGroup
	for g := 0; g < 4; g++ {
		wg.Add(1)
		go func(gid int) {
			defer wg.Done()
			for j := 0; j < 10; j++ {
				k := []byte(fmt.Sprintf("ck-%d-%d-%d", 15, gid, j))
				_ = eng.Put(ctx, k, []byte("concurrent-value-payload"))
				_, _ = eng.Get(ctx, k)
			}
		}(g)
	}
	wg.Wait()
	eng.WaitGC()
}

func TestEngineConcurrency_16(t *testing.T) {
	cfg := engine.DefaultConfig(t.TempDir())
	cfg.GCThresholdBytes = 8192
	eng, err := engine.Open(cfg)
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	defer eng.Close()
	ctx := context.Background()
	var wg sync.WaitGroup
	for g := 0; g < 4; g++ {
		wg.Add(1)
		go func(gid int) {
			defer wg.Done()
			for j := 0; j < 10; j++ {
				k := []byte(fmt.Sprintf("ck-%d-%d-%d", 16, gid, j))
				_ = eng.Put(ctx, k, []byte("concurrent-value-payload"))
				_, _ = eng.Get(ctx, k)
			}
		}(g)
	}
	wg.Wait()
	eng.WaitGC()
}

func TestEngineConcurrency_17(t *testing.T) {
	cfg := engine.DefaultConfig(t.TempDir())
	cfg.GCThresholdBytes = 8192
	eng, err := engine.Open(cfg)
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	defer eng.Close()
	ctx := context.Background()
	var wg sync.WaitGroup
	for g := 0; g < 4; g++ {
		wg.Add(1)
		go func(gid int) {
			defer wg.Done()
			for j := 0; j < 10; j++ {
				k := []byte(fmt.Sprintf("ck-%d-%d-%d", 17, gid, j))
				_ = eng.Put(ctx, k, []byte("concurrent-value-payload"))
				_, _ = eng.Get(ctx, k)
			}
		}(g)
	}
	wg.Wait()
	eng.WaitGC()
}

func TestEngineConcurrency_18(t *testing.T) {
	cfg := engine.DefaultConfig(t.TempDir())
	cfg.GCThresholdBytes = 8192
	eng, err := engine.Open(cfg)
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	defer eng.Close()
	ctx := context.Background()
	var wg sync.WaitGroup
	for g := 0; g < 4; g++ {
		wg.Add(1)
		go func(gid int) {
			defer wg.Done()
			for j := 0; j < 10; j++ {
				k := []byte(fmt.Sprintf("ck-%d-%d-%d", 18, gid, j))
				_ = eng.Put(ctx, k, []byte("concurrent-value-payload"))
				_, _ = eng.Get(ctx, k)
			}
		}(g)
	}
	wg.Wait()
	eng.WaitGC()
}

func TestEngineConcurrency_19(t *testing.T) {
	cfg := engine.DefaultConfig(t.TempDir())
	cfg.GCThresholdBytes = 8192
	eng, err := engine.Open(cfg)
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	defer eng.Close()
	ctx := context.Background()
	var wg sync.WaitGroup
	for g := 0; g < 4; g++ {
		wg.Add(1)
		go func(gid int) {
			defer wg.Done()
			for j := 0; j < 10; j++ {
				k := []byte(fmt.Sprintf("ck-%d-%d-%d", 19, gid, j))
				_ = eng.Put(ctx, k, []byte("concurrent-value-payload"))
				_, _ = eng.Get(ctx, k)
			}
		}(g)
	}
	wg.Wait()
	eng.WaitGC()
}

func TestEngineConcurrency_20(t *testing.T) {
	cfg := engine.DefaultConfig(t.TempDir())
	cfg.GCThresholdBytes = 8192
	eng, err := engine.Open(cfg)
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	defer eng.Close()
	ctx := context.Background()
	var wg sync.WaitGroup
	for g := 0; g < 4; g++ {
		wg.Add(1)
		go func(gid int) {
			defer wg.Done()
			for j := 0; j < 10; j++ {
				k := []byte(fmt.Sprintf("ck-%d-%d-%d", 20, gid, j))
				_ = eng.Put(ctx, k, []byte("concurrent-value-payload"))
				_, _ = eng.Get(ctx, k)
			}
		}(g)
	}
	wg.Wait()
	eng.WaitGC()
}

func TestEngineConcurrency_21(t *testing.T) {
	cfg := engine.DefaultConfig(t.TempDir())
	cfg.GCThresholdBytes = 8192
	eng, err := engine.Open(cfg)
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	defer eng.Close()
	ctx := context.Background()
	var wg sync.WaitGroup
	for g := 0; g < 4; g++ {
		wg.Add(1)
		go func(gid int) {
			defer wg.Done()
			for j := 0; j < 10; j++ {
				k := []byte(fmt.Sprintf("ck-%d-%d-%d", 21, gid, j))
				_ = eng.Put(ctx, k, []byte("concurrent-value-payload"))
				_, _ = eng.Get(ctx, k)
			}
		}(g)
	}
	wg.Wait()
	eng.WaitGC()
}

func TestEngineConcurrency_22(t *testing.T) {
	cfg := engine.DefaultConfig(t.TempDir())
	cfg.GCThresholdBytes = 8192
	eng, err := engine.Open(cfg)
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	defer eng.Close()
	ctx := context.Background()
	var wg sync.WaitGroup
	for g := 0; g < 4; g++ {
		wg.Add(1)
		go func(gid int) {
			defer wg.Done()
			for j := 0; j < 10; j++ {
				k := []byte(fmt.Sprintf("ck-%d-%d-%d", 22, gid, j))
				_ = eng.Put(ctx, k, []byte("concurrent-value-payload"))
				_, _ = eng.Get(ctx, k)
			}
		}(g)
	}
	wg.Wait()
	eng.WaitGC()
}

func TestEngineConcurrency_23(t *testing.T) {
	cfg := engine.DefaultConfig(t.TempDir())
	cfg.GCThresholdBytes = 8192
	eng, err := engine.Open(cfg)
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	defer eng.Close()
	ctx := context.Background()
	var wg sync.WaitGroup
	for g := 0; g < 4; g++ {
		wg.Add(1)
		go func(gid int) {
			defer wg.Done()
			for j := 0; j < 10; j++ {
				k := []byte(fmt.Sprintf("ck-%d-%d-%d", 23, gid, j))
				_ = eng.Put(ctx, k, []byte("concurrent-value-payload"))
				_, _ = eng.Get(ctx, k)
			}
		}(g)
	}
	wg.Wait()
	eng.WaitGC()
}

func TestEngineConcurrency_24(t *testing.T) {
	cfg := engine.DefaultConfig(t.TempDir())
	cfg.GCThresholdBytes = 8192
	eng, err := engine.Open(cfg)
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	defer eng.Close()
	ctx := context.Background()
	var wg sync.WaitGroup
	for g := 0; g < 4; g++ {
		wg.Add(1)
		go func(gid int) {
			defer wg.Done()
			for j := 0; j < 10; j++ {
				k := []byte(fmt.Sprintf("ck-%d-%d-%d", 24, gid, j))
				_ = eng.Put(ctx, k, []byte("concurrent-value-payload"))
				_, _ = eng.Get(ctx, k)
			}
		}(g)
	}
	wg.Wait()
	eng.WaitGC()
}
