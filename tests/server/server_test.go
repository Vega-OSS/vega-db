package server_test

import (
	"bytes"
	"context"
	"encoding/json"
	"net"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/Vega-DB/vega/internal/engine"
	"github.com/Vega-DB/vega/internal/proxy"
	"github.com/Vega-DB/vega/internal/server"
	"github.com/Vega-DB/vega/pkg/client"
	vegav1 "github.com/Vega-DB/vega/proto/vega/v1"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

func TestGRPCAndRESTProxyEndToEnd(t *testing.T) {
	cfg := engine.DefaultConfig(t.TempDir())
	cfg.GCThresholdBytes = 16 * 1024
	eng, err := engine.Open(cfg)
	if err != nil {
		t.Fatalf("Open engine failed: %v", err)
	}
	defer eng.Close()

	lis, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("Listen failed: %v", err)
	}
	gs := server.NewGRPCServer(eng)
	go func() { _ = gs.Serve(lis) }()
	defer gs.GracefulStop()

	// 1. Test Go SDK gRPC Client
	cli, err := client.Connect(lis.Addr().String())
	if err != nil {
		t.Fatalf("client.Connect failed: %v", err)
	}
	defer cli.Close()

	ctx := context.Background()
	if _, err := cli.Put(ctx, []byte("alpha"), []byte("one")); err != nil {
		t.Fatalf("gRPC Put failed: %v", err)
	}
	val, found, err := cli.Get(ctx, []byte("alpha"))
	if err != nil || !found || string(val) != "one" {
		t.Fatalf("gRPC Get failed: found=%v val=%q err=%v", found, val, err)
	}

	// 2. Test REST -> gRPC Proxy Sidecar
	conn, err := grpc.NewClient(lis.Addr().String(), grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		t.Fatalf("dial proxy failed: %v", err)
	}
	defer conn.Close()

	p := proxy.NewFromClient(vegav1.NewVegaKVServiceClient(conn))
	ts := httptest.NewServer(p.Handler())
	defer ts.Close()

	// PUT via REST
	putBody := bytes.NewBufferString(`{"value":"hello-from-rest"}`)
	req, _ := http.NewRequest(http.MethodPut, ts.URL+"/api/v1/kv/beta", putBody)
	req.Header.Set("Content-Type", "application/json")
	resp, err := http.DefaultClient.Do(req)
	if err != nil || resp.StatusCode != http.StatusOK {
		t.Fatalf("REST PUT failed: resp=%v err=%v", resp, err)
	}
	_ = resp.Body.Close()

	// GET via REST
	getResp, err := http.Get(ts.URL + "/api/v1/kv/beta")
	if err != nil || getResp.StatusCode != http.StatusOK {
		t.Fatalf("REST GET failed: resp=%v err=%v", getResp, err)
	}
	var got struct {
		Key   string `json:"key"`
		Value string `json:"value"`
		Found bool   `json:"found"`
	}
	if err := json.NewDecoder(getResp.Body).Decode(&got); err != nil {
		t.Fatalf("decode GET failed: %v", err)
	}
	_ = getResp.Body.Close()
	if !got.Found || got.Value != "hello-from-rest" {
		t.Fatalf("unexpected REST GET body: %+v", got)
	}

	// Stats via REST
	stResp, err := http.Get(ts.URL + "/api/v1/stats")
	if err != nil || stResp.StatusCode != http.StatusOK {
		t.Fatalf("REST Stats failed: resp=%v err=%v", stResp, err)
	}
	_ = stResp.Body.Close()
}
