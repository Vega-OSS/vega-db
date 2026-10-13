package main

import (
	"context"
	"flag"
	"log"
	"net"
	"os"
	"os/signal"
	"strconv"
	"syscall"
	"time"

	"github.com/Vega-DB/vega/internal/engine"
	"github.com/Vega-DB/vega/internal/server"
	"github.com/Vega-DB/vega/internal/telemetry"
)

func envOr(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}

func envInt64(key string, def int64) int64 {
	if v := os.Getenv(key); v != "" {
		if n, err := strconv.ParseInt(v, 10, 64); err == nil {
			return n
		}
	}
	return def
}

func main() {
	grpcAddr := flag.String("grpc-addr", envOr("VEGA_GRPC_ADDR", ":9090"), "gRPC listen address")
	dataDir := flag.String("data-dir", envOr("VEGA_DATA_DIR", "./data"), "Storage data directory")
	gcThresholdBytes := flag.Int64("gc-threshold-bytes", envInt64("VEGA_GC_THRESHOLD_BYTES", 1024*1024), "Active ValueLog GC threshold in bytes")
	inlineThreshold := flag.Int("inline-threshold", int(envInt64("VEGA_INLINE_THRESHOLD", 256)), "Inline small-value threshold in bytes")
	otlpEndpoint := flag.String("otlp-endpoint", envOr("OTEL_EXPORTER_OTLP_ENDPOINT", ""), "OTLP gRPC endpoint for Jaeger")
	syncWrites := flag.Bool("sync-writes", os.Getenv("VEGA_SYNC_WRITES") == "true", "fsync WAL and ValueLog on every write")
	flag.Parse()

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	shutdownTracer, err := telemetry.InitTracer(ctx, "vega-server", *otlpEndpoint)
	if err != nil {
		log.Fatalf("init tracer: %v", err)
	}
	defer func() {
		sCtx, sCancel := context.WithTimeout(context.Background(), 3*time.Second)
		defer sCancel()
		_ = shutdownTracer(sCtx)
	}()

	cfg := engine.DefaultConfig(*dataDir)
	cfg.GCThresholdBytes = *gcThresholdBytes
	cfg.InlineThreshold = *inlineThreshold
	cfg.SyncWrites = *syncWrites

	eng, err := engine.Open(cfg)
	if err != nil {
		log.Fatalf("open engine: %v", err)
	}

	lis, err := net.Listen("tcp", *grpcAddr)
	if err != nil {
		_ = eng.Close()
		log.Fatalf("listen %s: %v", *grpcAddr, err)
	}

	gs := server.NewGRPCServer(eng)
	log.Printf("Vega gRPC server listening on %s (dataDir=%s, gcThreshold=%dB)", *grpcAddr, *dataDir, *gcThresholdBytes)

	errCh := make(chan error, 1)
	go func() {
		errCh <- gs.Serve(lis)
	}()

	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, syscall.SIGINT, syscall.SIGTERM)

	select {
	case sig := <-sigCh:
		log.Printf("received %v, shutting down gracefully...", sig)
		gs.GracefulStop()
		if err := eng.Close(); err != nil {
			log.Printf("engine close error: %v", err)
		}
	case err := <-errCh:
		if err != nil {
			_ = eng.Close()
			log.Fatalf("gRPC serve error: %v", err)
		}
	}
}
