package main

import (
	"context"
	"flag"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/Vega-DB/vega/internal/proxy"
	"github.com/Vega-DB/vega/internal/telemetry"
)

func envOr(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}

func main() {
	httpAddr := flag.String("http-addr", envOr("VEGA_HTTP_ADDR", ":8080"), "REST HTTP listen address")
	grpcTarget := flag.String("grpc-target", envOr("VEGA_GRPC_TARGET", "127.0.0.1:9090"), "Vega gRPC server target")
	otlpEndpoint := flag.String("otlp-endpoint", envOr("OTEL_EXPORTER_OTLP_ENDPOINT", ""), "OTLP gRPC endpoint for Jaeger")
	flag.Parse()

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	shutdownTracer, err := telemetry.InitTracer(ctx, "vega-rest-proxy", *otlpEndpoint)
	if err != nil {
		log.Fatalf("init tracer: %v", err)
	}
	defer func() {
		sCtx, sCancel := context.WithTimeout(context.Background(), 3*time.Second)
		defer sCancel()
		_ = shutdownTracer(sCtx)
	}()

	p, err := proxy.Dial(*grpcTarget)
	if err != nil {
		log.Fatalf("dial gRPC target %s: %v", *grpcTarget, err)
	}
	defer p.Close()

	srv := &http.Server{
		Addr:              *httpAddr,
		Handler:           p.Handler(),
		ReadHeaderTimeout: 10 * time.Second,
	}

	log.Printf("Vega REST->gRPC proxy listening on %s (upstream=%s)", *httpAddr, *grpcTarget)

	errCh := make(chan error, 1)
	go func() {
		errCh <- srv.ListenAndServe()
	}()

	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, syscall.SIGINT, syscall.SIGTERM)

	select {
	case sig := <-sigCh:
		log.Printf("received %v, shutting down proxy...", sig)
		sCtx, sCancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer sCancel()
		_ = srv.Shutdown(sCtx)
	case err := <-errCh:
		if err != nil && err != http.ErrServerClosed {
			log.Fatalf("proxy serve error: %v", err)
		}
	}
}
