package engine_test

import (
	"context"
	"fmt"
	"testing"

	"github.com/Vega-DB/vega/internal/engine"
)

func TestEngineCrashRecovery_01(t *testing.T) {
	dir := t.TempDir()
	cfg := engine.DefaultConfig(dir)
	cfg.GCThresholdBytes = 4096
	eng, err := engine.Open(cfg)
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	ctx := context.Background()
	for j := 0; j < 6; j++ {
		_ = eng.Put(ctx, []byte(fmt.Sprintf("rk-%03d", j)), []byte("recoverable-payload"))
	}
	eng.WaitGC()
	_ = eng.Close()

	eng2, err := engine.Open(cfg)
	if err != nil {
		t.Fatalf("Reopen: %v", err)
	}
	defer eng2.Close()
	if val, err := eng2.Get(ctx, []byte("rk-000")); err != nil || string(val) != "recoverable-payload" {
		t.Fatalf("Get after reopen: val=%q err=%v", val, err)
	}
}

func TestEngineCrashRecovery_02(t *testing.T) {
	dir := t.TempDir()
	cfg := engine.DefaultConfig(dir)
	cfg.GCThresholdBytes = 4096
	eng, err := engine.Open(cfg)
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	ctx := context.Background()
	for j := 0; j < 7; j++ {
		_ = eng.Put(ctx, []byte(fmt.Sprintf("rk-%03d", j)), []byte("recoverable-payload"))
	}
	eng.WaitGC()
	_ = eng.Close()

	eng2, err := engine.Open(cfg)
	if err != nil {
		t.Fatalf("Reopen: %v", err)
	}
	defer eng2.Close()
	if val, err := eng2.Get(ctx, []byte("rk-000")); err != nil || string(val) != "recoverable-payload" {
		t.Fatalf("Get after reopen: val=%q err=%v", val, err)
	}
}

func TestEngineCrashRecovery_03(t *testing.T) {
	dir := t.TempDir()
	cfg := engine.DefaultConfig(dir)
	cfg.GCThresholdBytes = 4096
	eng, err := engine.Open(cfg)
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	ctx := context.Background()
	for j := 0; j < 8; j++ {
		_ = eng.Put(ctx, []byte(fmt.Sprintf("rk-%03d", j)), []byte("recoverable-payload"))
	}
	eng.WaitGC()
	_ = eng.Close()

	eng2, err := engine.Open(cfg)
	if err != nil {
		t.Fatalf("Reopen: %v", err)
	}
	defer eng2.Close()
	if val, err := eng2.Get(ctx, []byte("rk-000")); err != nil || string(val) != "recoverable-payload" {
		t.Fatalf("Get after reopen: val=%q err=%v", val, err)
	}
}

func TestEngineCrashRecovery_04(t *testing.T) {
	dir := t.TempDir()
	cfg := engine.DefaultConfig(dir)
	cfg.GCThresholdBytes = 4096
	eng, err := engine.Open(cfg)
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	ctx := context.Background()
	for j := 0; j < 9; j++ {
		_ = eng.Put(ctx, []byte(fmt.Sprintf("rk-%03d", j)), []byte("recoverable-payload"))
	}
	eng.WaitGC()
	_ = eng.Close()

	eng2, err := engine.Open(cfg)
	if err != nil {
		t.Fatalf("Reopen: %v", err)
	}
	defer eng2.Close()
	if val, err := eng2.Get(ctx, []byte("rk-000")); err != nil || string(val) != "recoverable-payload" {
		t.Fatalf("Get after reopen: val=%q err=%v", val, err)
	}
}

func TestEngineCrashRecovery_05(t *testing.T) {
	dir := t.TempDir()
	cfg := engine.DefaultConfig(dir)
	cfg.GCThresholdBytes = 4096
	eng, err := engine.Open(cfg)
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	ctx := context.Background()
	for j := 0; j < 10; j++ {
		_ = eng.Put(ctx, []byte(fmt.Sprintf("rk-%03d", j)), []byte("recoverable-payload"))
	}
	eng.WaitGC()
	_ = eng.Close()

	eng2, err := engine.Open(cfg)
	if err != nil {
		t.Fatalf("Reopen: %v", err)
	}
	defer eng2.Close()
	if val, err := eng2.Get(ctx, []byte("rk-000")); err != nil || string(val) != "recoverable-payload" {
		t.Fatalf("Get after reopen: val=%q err=%v", val, err)
	}
}

func TestEngineCrashRecovery_06(t *testing.T) {
	dir := t.TempDir()
	cfg := engine.DefaultConfig(dir)
	cfg.GCThresholdBytes = 4096
	eng, err := engine.Open(cfg)
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	ctx := context.Background()
	for j := 0; j < 11; j++ {
		_ = eng.Put(ctx, []byte(fmt.Sprintf("rk-%03d", j)), []byte("recoverable-payload"))
	}
	eng.WaitGC()
	_ = eng.Close()

	eng2, err := engine.Open(cfg)
	if err != nil {
		t.Fatalf("Reopen: %v", err)
	}
	defer eng2.Close()
	if val, err := eng2.Get(ctx, []byte("rk-000")); err != nil || string(val) != "recoverable-payload" {
		t.Fatalf("Get after reopen: val=%q err=%v", val, err)
	}
}

func TestEngineCrashRecovery_07(t *testing.T) {
	dir := t.TempDir()
	cfg := engine.DefaultConfig(dir)
	cfg.GCThresholdBytes = 4096
	eng, err := engine.Open(cfg)
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	ctx := context.Background()
	for j := 0; j < 12; j++ {
		_ = eng.Put(ctx, []byte(fmt.Sprintf("rk-%03d", j)), []byte("recoverable-payload"))
	}
	eng.WaitGC()
	_ = eng.Close()

	eng2, err := engine.Open(cfg)
	if err != nil {
		t.Fatalf("Reopen: %v", err)
	}
	defer eng2.Close()
	if val, err := eng2.Get(ctx, []byte("rk-000")); err != nil || string(val) != "recoverable-payload" {
		t.Fatalf("Get after reopen: val=%q err=%v", val, err)
	}
}

func TestEngineCrashRecovery_08(t *testing.T) {
	dir := t.TempDir()
	cfg := engine.DefaultConfig(dir)
	cfg.GCThresholdBytes = 4096
	eng, err := engine.Open(cfg)
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	ctx := context.Background()
	for j := 0; j < 13; j++ {
		_ = eng.Put(ctx, []byte(fmt.Sprintf("rk-%03d", j)), []byte("recoverable-payload"))
	}
	eng.WaitGC()
	_ = eng.Close()

	eng2, err := engine.Open(cfg)
	if err != nil {
		t.Fatalf("Reopen: %v", err)
	}
	defer eng2.Close()
	if val, err := eng2.Get(ctx, []byte("rk-000")); err != nil || string(val) != "recoverable-payload" {
		t.Fatalf("Get after reopen: val=%q err=%v", val, err)
	}
}

func TestEngineCrashRecovery_09(t *testing.T) {
	dir := t.TempDir()
	cfg := engine.DefaultConfig(dir)
	cfg.GCThresholdBytes = 4096
	eng, err := engine.Open(cfg)
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	ctx := context.Background()
	for j := 0; j < 14; j++ {
		_ = eng.Put(ctx, []byte(fmt.Sprintf("rk-%03d", j)), []byte("recoverable-payload"))
	}
	eng.WaitGC()
	_ = eng.Close()

	eng2, err := engine.Open(cfg)
	if err != nil {
		t.Fatalf("Reopen: %v", err)
	}
	defer eng2.Close()
	if val, err := eng2.Get(ctx, []byte("rk-000")); err != nil || string(val) != "recoverable-payload" {
		t.Fatalf("Get after reopen: val=%q err=%v", val, err)
	}
}

func TestEngineCrashRecovery_10(t *testing.T) {
	dir := t.TempDir()
	cfg := engine.DefaultConfig(dir)
	cfg.GCThresholdBytes = 4096
	eng, err := engine.Open(cfg)
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	ctx := context.Background()
	for j := 0; j < 15; j++ {
		_ = eng.Put(ctx, []byte(fmt.Sprintf("rk-%03d", j)), []byte("recoverable-payload"))
	}
	eng.WaitGC()
	_ = eng.Close()

	eng2, err := engine.Open(cfg)
	if err != nil {
		t.Fatalf("Reopen: %v", err)
	}
	defer eng2.Close()
	if val, err := eng2.Get(ctx, []byte("rk-000")); err != nil || string(val) != "recoverable-payload" {
		t.Fatalf("Get after reopen: val=%q err=%v", val, err)
	}
}

func TestEngineCrashRecovery_11(t *testing.T) {
	dir := t.TempDir()
	cfg := engine.DefaultConfig(dir)
	cfg.GCThresholdBytes = 4096
	eng, err := engine.Open(cfg)
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	ctx := context.Background()
	for j := 0; j < 16; j++ {
		_ = eng.Put(ctx, []byte(fmt.Sprintf("rk-%03d", j)), []byte("recoverable-payload"))
	}
	eng.WaitGC()
	_ = eng.Close()

	eng2, err := engine.Open(cfg)
	if err != nil {
		t.Fatalf("Reopen: %v", err)
	}
	defer eng2.Close()
	if val, err := eng2.Get(ctx, []byte("rk-000")); err != nil || string(val) != "recoverable-payload" {
		t.Fatalf("Get after reopen: val=%q err=%v", val, err)
	}
}

func TestEngineCrashRecovery_12(t *testing.T) {
	dir := t.TempDir()
	cfg := engine.DefaultConfig(dir)
	cfg.GCThresholdBytes = 4096
	eng, err := engine.Open(cfg)
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	ctx := context.Background()
	for j := 0; j < 17; j++ {
		_ = eng.Put(ctx, []byte(fmt.Sprintf("rk-%03d", j)), []byte("recoverable-payload"))
	}
	eng.WaitGC()
	_ = eng.Close()

	eng2, err := engine.Open(cfg)
	if err != nil {
		t.Fatalf("Reopen: %v", err)
	}
	defer eng2.Close()
	if val, err := eng2.Get(ctx, []byte("rk-000")); err != nil || string(val) != "recoverable-payload" {
		t.Fatalf("Get after reopen: val=%q err=%v", val, err)
	}
}

func TestEngineCrashRecovery_13(t *testing.T) {
	dir := t.TempDir()
	cfg := engine.DefaultConfig(dir)
	cfg.GCThresholdBytes = 4096
	eng, err := engine.Open(cfg)
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	ctx := context.Background()
	for j := 0; j < 18; j++ {
		_ = eng.Put(ctx, []byte(fmt.Sprintf("rk-%03d", j)), []byte("recoverable-payload"))
	}
	eng.WaitGC()
	_ = eng.Close()

	eng2, err := engine.Open(cfg)
	if err != nil {
		t.Fatalf("Reopen: %v", err)
	}
	defer eng2.Close()
	if val, err := eng2.Get(ctx, []byte("rk-000")); err != nil || string(val) != "recoverable-payload" {
		t.Fatalf("Get after reopen: val=%q err=%v", val, err)
	}
}

func TestEngineCrashRecovery_14(t *testing.T) {
	dir := t.TempDir()
	cfg := engine.DefaultConfig(dir)
	cfg.GCThresholdBytes = 4096
	eng, err := engine.Open(cfg)
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	ctx := context.Background()
	for j := 0; j < 19; j++ {
		_ = eng.Put(ctx, []byte(fmt.Sprintf("rk-%03d", j)), []byte("recoverable-payload"))
	}
	eng.WaitGC()
	_ = eng.Close()

	eng2, err := engine.Open(cfg)
	if err != nil {
		t.Fatalf("Reopen: %v", err)
	}
	defer eng2.Close()
	if val, err := eng2.Get(ctx, []byte("rk-000")); err != nil || string(val) != "recoverable-payload" {
		t.Fatalf("Get after reopen: val=%q err=%v", val, err)
	}
}

func TestEngineCrashRecovery_15(t *testing.T) {
	dir := t.TempDir()
	cfg := engine.DefaultConfig(dir)
	cfg.GCThresholdBytes = 4096
	eng, err := engine.Open(cfg)
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	ctx := context.Background()
	for j := 0; j < 20; j++ {
		_ = eng.Put(ctx, []byte(fmt.Sprintf("rk-%03d", j)), []byte("recoverable-payload"))
	}
	eng.WaitGC()
	_ = eng.Close()

	eng2, err := engine.Open(cfg)
	if err != nil {
		t.Fatalf("Reopen: %v", err)
	}
	defer eng2.Close()
	if val, err := eng2.Get(ctx, []byte("rk-000")); err != nil || string(val) != "recoverable-payload" {
		t.Fatalf("Get after reopen: val=%q err=%v", val, err)
	}
}

func TestEngineCrashRecovery_16(t *testing.T) {
	dir := t.TempDir()
	cfg := engine.DefaultConfig(dir)
	cfg.GCThresholdBytes = 4096
	eng, err := engine.Open(cfg)
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	ctx := context.Background()
	for j := 0; j < 21; j++ {
		_ = eng.Put(ctx, []byte(fmt.Sprintf("rk-%03d", j)), []byte("recoverable-payload"))
	}
	eng.WaitGC()
	_ = eng.Close()

	eng2, err := engine.Open(cfg)
	if err != nil {
		t.Fatalf("Reopen: %v", err)
	}
	defer eng2.Close()
	if val, err := eng2.Get(ctx, []byte("rk-000")); err != nil || string(val) != "recoverable-payload" {
		t.Fatalf("Get after reopen: val=%q err=%v", val, err)
	}
}

func TestEngineCrashRecovery_17(t *testing.T) {
	dir := t.TempDir()
	cfg := engine.DefaultConfig(dir)
	cfg.GCThresholdBytes = 4096
	eng, err := engine.Open(cfg)
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	ctx := context.Background()
	for j := 0; j < 22; j++ {
		_ = eng.Put(ctx, []byte(fmt.Sprintf("rk-%03d", j)), []byte("recoverable-payload"))
	}
	eng.WaitGC()
	_ = eng.Close()

	eng2, err := engine.Open(cfg)
	if err != nil {
		t.Fatalf("Reopen: %v", err)
	}
	defer eng2.Close()
	if val, err := eng2.Get(ctx, []byte("rk-000")); err != nil || string(val) != "recoverable-payload" {
		t.Fatalf("Get after reopen: val=%q err=%v", val, err)
	}
}

func TestEngineCrashRecovery_18(t *testing.T) {
	dir := t.TempDir()
	cfg := engine.DefaultConfig(dir)
	cfg.GCThresholdBytes = 4096
	eng, err := engine.Open(cfg)
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	ctx := context.Background()
	for j := 0; j < 23; j++ {
		_ = eng.Put(ctx, []byte(fmt.Sprintf("rk-%03d", j)), []byte("recoverable-payload"))
	}
	eng.WaitGC()
	_ = eng.Close()

	eng2, err := engine.Open(cfg)
	if err != nil {
		t.Fatalf("Reopen: %v", err)
	}
	defer eng2.Close()
	if val, err := eng2.Get(ctx, []byte("rk-000")); err != nil || string(val) != "recoverable-payload" {
		t.Fatalf("Get after reopen: val=%q err=%v", val, err)
	}
}

func TestEngineCrashRecovery_19(t *testing.T) {
	dir := t.TempDir()
	cfg := engine.DefaultConfig(dir)
	cfg.GCThresholdBytes = 4096
	eng, err := engine.Open(cfg)
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	ctx := context.Background()
	for j := 0; j < 24; j++ {
		_ = eng.Put(ctx, []byte(fmt.Sprintf("rk-%03d", j)), []byte("recoverable-payload"))
	}
	eng.WaitGC()
	_ = eng.Close()

	eng2, err := engine.Open(cfg)
	if err != nil {
		t.Fatalf("Reopen: %v", err)
	}
	defer eng2.Close()
	if val, err := eng2.Get(ctx, []byte("rk-000")); err != nil || string(val) != "recoverable-payload" {
		t.Fatalf("Get after reopen: val=%q err=%v", val, err)
	}
}
