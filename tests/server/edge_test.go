package server_test

import (
	"context"
	"fmt"
	"net"
	"testing"

	"github.com/Vega-DB/vega/internal/engine"
	"github.com/Vega-DB/vega/internal/server"
	"github.com/Vega-DB/vega/pkg/client"
)

func TestServerRPCEdge_01(t *testing.T) {
	eng, err := engine.Open(engine.DefaultConfig(t.TempDir()))
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	defer eng.Close()
	lis, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("Listen: %v", err)
	}
	gs := server.NewGRPCServer(eng)
	go func() { _ = gs.Serve(lis) }()
	defer gs.GracefulStop()

	cli, err := client.Connect(lis.Addr().String())
	if err != nil {
		t.Fatalf("Connect: %v", err)
	}
	defer cli.Close()
	ctx := context.Background()
	k := []byte(fmt.Sprintf("rpc-1"))
	if _, err := cli.Put(ctx, k, []byte("v")); err != nil {
		t.Fatalf("Put: %v", err)
	}
	if _, err := cli.Delete(ctx, k); err != nil {
		t.Fatalf("Delete: %v", err)
	}
	if _, found, err := cli.Get(ctx, k); err != nil || found {
		t.Fatalf("expected not found after delete: found=%v err=%v", found, err)
	}
}

func TestServerRPCEdge_02(t *testing.T) {
	eng, err := engine.Open(engine.DefaultConfig(t.TempDir()))
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	defer eng.Close()
	lis, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("Listen: %v", err)
	}
	gs := server.NewGRPCServer(eng)
	go func() { _ = gs.Serve(lis) }()
	defer gs.GracefulStop()

	cli, err := client.Connect(lis.Addr().String())
	if err != nil {
		t.Fatalf("Connect: %v", err)
	}
	defer cli.Close()
	ctx := context.Background()
	k := []byte(fmt.Sprintf("rpc-2"))
	if _, err := cli.Put(ctx, k, []byte("v")); err != nil {
		t.Fatalf("Put: %v", err)
	}
	if _, err := cli.Delete(ctx, k); err != nil {
		t.Fatalf("Delete: %v", err)
	}
	if _, found, err := cli.Get(ctx, k); err != nil || found {
		t.Fatalf("expected not found after delete: found=%v err=%v", found, err)
	}
}

func TestServerRPCEdge_03(t *testing.T) {
	eng, err := engine.Open(engine.DefaultConfig(t.TempDir()))
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	defer eng.Close()
	lis, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("Listen: %v", err)
	}
	gs := server.NewGRPCServer(eng)
	go func() { _ = gs.Serve(lis) }()
	defer gs.GracefulStop()

	cli, err := client.Connect(lis.Addr().String())
	if err != nil {
		t.Fatalf("Connect: %v", err)
	}
	defer cli.Close()
	ctx := context.Background()
	k := []byte(fmt.Sprintf("rpc-3"))
	if _, err := cli.Put(ctx, k, []byte("v")); err != nil {
		t.Fatalf("Put: %v", err)
	}
	if _, err := cli.Delete(ctx, k); err != nil {
		t.Fatalf("Delete: %v", err)
	}
	if _, found, err := cli.Get(ctx, k); err != nil || found {
		t.Fatalf("expected not found after delete: found=%v err=%v", found, err)
	}
}

func TestServerRPCEdge_04(t *testing.T) {
	eng, err := engine.Open(engine.DefaultConfig(t.TempDir()))
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	defer eng.Close()
	lis, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("Listen: %v", err)
	}
	gs := server.NewGRPCServer(eng)
	go func() { _ = gs.Serve(lis) }()
	defer gs.GracefulStop()

	cli, err := client.Connect(lis.Addr().String())
	if err != nil {
		t.Fatalf("Connect: %v", err)
	}
	defer cli.Close()
	ctx := context.Background()
	k := []byte(fmt.Sprintf("rpc-4"))
	if _, err := cli.Put(ctx, k, []byte("v")); err != nil {
		t.Fatalf("Put: %v", err)
	}
	if _, err := cli.Delete(ctx, k); err != nil {
		t.Fatalf("Delete: %v", err)
	}
	if _, found, err := cli.Get(ctx, k); err != nil || found {
		t.Fatalf("expected not found after delete: found=%v err=%v", found, err)
	}
}

func TestServerRPCEdge_05(t *testing.T) {
	eng, err := engine.Open(engine.DefaultConfig(t.TempDir()))
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	defer eng.Close()
	lis, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("Listen: %v", err)
	}
	gs := server.NewGRPCServer(eng)
	go func() { _ = gs.Serve(lis) }()
	defer gs.GracefulStop()

	cli, err := client.Connect(lis.Addr().String())
	if err != nil {
		t.Fatalf("Connect: %v", err)
	}
	defer cli.Close()
	ctx := context.Background()
	k := []byte(fmt.Sprintf("rpc-5"))
	if _, err := cli.Put(ctx, k, []byte("v")); err != nil {
		t.Fatalf("Put: %v", err)
	}
	if _, err := cli.Delete(ctx, k); err != nil {
		t.Fatalf("Delete: %v", err)
	}
	if _, found, err := cli.Get(ctx, k); err != nil || found {
		t.Fatalf("expected not found after delete: found=%v err=%v", found, err)
	}
}

func TestServerRPCEdge_06(t *testing.T) {
	eng, err := engine.Open(engine.DefaultConfig(t.TempDir()))
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	defer eng.Close()
	lis, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("Listen: %v", err)
	}
	gs := server.NewGRPCServer(eng)
	go func() { _ = gs.Serve(lis) }()
	defer gs.GracefulStop()

	cli, err := client.Connect(lis.Addr().String())
	if err != nil {
		t.Fatalf("Connect: %v", err)
	}
	defer cli.Close()
	ctx := context.Background()
	k := []byte(fmt.Sprintf("rpc-6"))
	if _, err := cli.Put(ctx, k, []byte("v")); err != nil {
		t.Fatalf("Put: %v", err)
	}
	if _, err := cli.Delete(ctx, k); err != nil {
		t.Fatalf("Delete: %v", err)
	}
	if _, found, err := cli.Get(ctx, k); err != nil || found {
		t.Fatalf("expected not found after delete: found=%v err=%v", found, err)
	}
}

func TestServerRPCEdge_07(t *testing.T) {
	eng, err := engine.Open(engine.DefaultConfig(t.TempDir()))
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	defer eng.Close()
	lis, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("Listen: %v", err)
	}
	gs := server.NewGRPCServer(eng)
	go func() { _ = gs.Serve(lis) }()
	defer gs.GracefulStop()

	cli, err := client.Connect(lis.Addr().String())
	if err != nil {
		t.Fatalf("Connect: %v", err)
	}
	defer cli.Close()
	ctx := context.Background()
	k := []byte(fmt.Sprintf("rpc-7"))
	if _, err := cli.Put(ctx, k, []byte("v")); err != nil {
		t.Fatalf("Put: %v", err)
	}
	if _, err := cli.Delete(ctx, k); err != nil {
		t.Fatalf("Delete: %v", err)
	}
	if _, found, err := cli.Get(ctx, k); err != nil || found {
		t.Fatalf("expected not found after delete: found=%v err=%v", found, err)
	}
}

func TestServerRPCEdge_08(t *testing.T) {
	eng, err := engine.Open(engine.DefaultConfig(t.TempDir()))
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	defer eng.Close()
	lis, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("Listen: %v", err)
	}
	gs := server.NewGRPCServer(eng)
	go func() { _ = gs.Serve(lis) }()
	defer gs.GracefulStop()

	cli, err := client.Connect(lis.Addr().String())
	if err != nil {
		t.Fatalf("Connect: %v", err)
	}
	defer cli.Close()
	ctx := context.Background()
	k := []byte(fmt.Sprintf("rpc-8"))
	if _, err := cli.Put(ctx, k, []byte("v")); err != nil {
		t.Fatalf("Put: %v", err)
	}
	if _, err := cli.Delete(ctx, k); err != nil {
		t.Fatalf("Delete: %v", err)
	}
	if _, found, err := cli.Get(ctx, k); err != nil || found {
		t.Fatalf("expected not found after delete: found=%v err=%v", found, err)
	}
}

func TestServerRPCEdge_09(t *testing.T) {
	eng, err := engine.Open(engine.DefaultConfig(t.TempDir()))
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	defer eng.Close()
	lis, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("Listen: %v", err)
	}
	gs := server.NewGRPCServer(eng)
	go func() { _ = gs.Serve(lis) }()
	defer gs.GracefulStop()

	cli, err := client.Connect(lis.Addr().String())
	if err != nil {
		t.Fatalf("Connect: %v", err)
	}
	defer cli.Close()
	ctx := context.Background()
	k := []byte(fmt.Sprintf("rpc-9"))
	if _, err := cli.Put(ctx, k, []byte("v")); err != nil {
		t.Fatalf("Put: %v", err)
	}
	if _, err := cli.Delete(ctx, k); err != nil {
		t.Fatalf("Delete: %v", err)
	}
	if _, found, err := cli.Get(ctx, k); err != nil || found {
		t.Fatalf("expected not found after delete: found=%v err=%v", found, err)
	}
}

func TestServerRPCEdge_10(t *testing.T) {
	eng, err := engine.Open(engine.DefaultConfig(t.TempDir()))
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	defer eng.Close()
	lis, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("Listen: %v", err)
	}
	gs := server.NewGRPCServer(eng)
	go func() { _ = gs.Serve(lis) }()
	defer gs.GracefulStop()

	cli, err := client.Connect(lis.Addr().String())
	if err != nil {
		t.Fatalf("Connect: %v", err)
	}
	defer cli.Close()
	ctx := context.Background()
	k := []byte(fmt.Sprintf("rpc-10"))
	if _, err := cli.Put(ctx, k, []byte("v")); err != nil {
		t.Fatalf("Put: %v", err)
	}
	if _, err := cli.Delete(ctx, k); err != nil {
		t.Fatalf("Delete: %v", err)
	}
	if _, found, err := cli.Get(ctx, k); err != nil || found {
		t.Fatalf("expected not found after delete: found=%v err=%v", found, err)
	}
}

func TestServerRPCEdge_11(t *testing.T) {
	eng, err := engine.Open(engine.DefaultConfig(t.TempDir()))
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	defer eng.Close()
	lis, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("Listen: %v", err)
	}
	gs := server.NewGRPCServer(eng)
	go func() { _ = gs.Serve(lis) }()
	defer gs.GracefulStop()

	cli, err := client.Connect(lis.Addr().String())
	if err != nil {
		t.Fatalf("Connect: %v", err)
	}
	defer cli.Close()
	ctx := context.Background()
	k := []byte(fmt.Sprintf("rpc-11"))
	if _, err := cli.Put(ctx, k, []byte("v")); err != nil {
		t.Fatalf("Put: %v", err)
	}
	if _, err := cli.Delete(ctx, k); err != nil {
		t.Fatalf("Delete: %v", err)
	}
	if _, found, err := cli.Get(ctx, k); err != nil || found {
		t.Fatalf("expected not found after delete: found=%v err=%v", found, err)
	}
}

func TestServerRPCEdge_12(t *testing.T) {
	eng, err := engine.Open(engine.DefaultConfig(t.TempDir()))
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	defer eng.Close()
	lis, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("Listen: %v", err)
	}
	gs := server.NewGRPCServer(eng)
	go func() { _ = gs.Serve(lis) }()
	defer gs.GracefulStop()

	cli, err := client.Connect(lis.Addr().String())
	if err != nil {
		t.Fatalf("Connect: %v", err)
	}
	defer cli.Close()
	ctx := context.Background()
	k := []byte(fmt.Sprintf("rpc-12"))
	if _, err := cli.Put(ctx, k, []byte("v")); err != nil {
		t.Fatalf("Put: %v", err)
	}
	if _, err := cli.Delete(ctx, k); err != nil {
		t.Fatalf("Delete: %v", err)
	}
	if _, found, err := cli.Get(ctx, k); err != nil || found {
		t.Fatalf("expected not found after delete: found=%v err=%v", found, err)
	}
}

func TestServerRPCEdge_13(t *testing.T) {
	eng, err := engine.Open(engine.DefaultConfig(t.TempDir()))
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	defer eng.Close()
	lis, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("Listen: %v", err)
	}
	gs := server.NewGRPCServer(eng)
	go func() { _ = gs.Serve(lis) }()
	defer gs.GracefulStop()

	cli, err := client.Connect(lis.Addr().String())
	if err != nil {
		t.Fatalf("Connect: %v", err)
	}
	defer cli.Close()
	ctx := context.Background()
	k := []byte(fmt.Sprintf("rpc-13"))
	if _, err := cli.Put(ctx, k, []byte("v")); err != nil {
		t.Fatalf("Put: %v", err)
	}
	if _, err := cli.Delete(ctx, k); err != nil {
		t.Fatalf("Delete: %v", err)
	}
	if _, found, err := cli.Get(ctx, k); err != nil || found {
		t.Fatalf("expected not found after delete: found=%v err=%v", found, err)
	}
}

func TestServerRPCEdge_14(t *testing.T) {
	eng, err := engine.Open(engine.DefaultConfig(t.TempDir()))
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	defer eng.Close()
	lis, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("Listen: %v", err)
	}
	gs := server.NewGRPCServer(eng)
	go func() { _ = gs.Serve(lis) }()
	defer gs.GracefulStop()

	cli, err := client.Connect(lis.Addr().String())
	if err != nil {
		t.Fatalf("Connect: %v", err)
	}
	defer cli.Close()
	ctx := context.Background()
	k := []byte(fmt.Sprintf("rpc-14"))
	if _, err := cli.Put(ctx, k, []byte("v")); err != nil {
		t.Fatalf("Put: %v", err)
	}
	if _, err := cli.Delete(ctx, k); err != nil {
		t.Fatalf("Delete: %v", err)
	}
	if _, found, err := cli.Get(ctx, k); err != nil || found {
		t.Fatalf("expected not found after delete: found=%v err=%v", found, err)
	}
}

func TestServerRPCEdge_15(t *testing.T) {
	eng, err := engine.Open(engine.DefaultConfig(t.TempDir()))
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	defer eng.Close()
	lis, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("Listen: %v", err)
	}
	gs := server.NewGRPCServer(eng)
	go func() { _ = gs.Serve(lis) }()
	defer gs.GracefulStop()

	cli, err := client.Connect(lis.Addr().String())
	if err != nil {
		t.Fatalf("Connect: %v", err)
	}
	defer cli.Close()
	ctx := context.Background()
	k := []byte(fmt.Sprintf("rpc-15"))
	if _, err := cli.Put(ctx, k, []byte("v")); err != nil {
		t.Fatalf("Put: %v", err)
	}
	if _, err := cli.Delete(ctx, k); err != nil {
		t.Fatalf("Delete: %v", err)
	}
	if _, found, err := cli.Get(ctx, k); err != nil || found {
		t.Fatalf("expected not found after delete: found=%v err=%v", found, err)
	}
}

func TestServerRPCEdge_16(t *testing.T) {
	eng, err := engine.Open(engine.DefaultConfig(t.TempDir()))
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	defer eng.Close()
	lis, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("Listen: %v", err)
	}
	gs := server.NewGRPCServer(eng)
	go func() { _ = gs.Serve(lis) }()
	defer gs.GracefulStop()

	cli, err := client.Connect(lis.Addr().String())
	if err != nil {
		t.Fatalf("Connect: %v", err)
	}
	defer cli.Close()
	ctx := context.Background()
	k := []byte(fmt.Sprintf("rpc-16"))
	if _, err := cli.Put(ctx, k, []byte("v")); err != nil {
		t.Fatalf("Put: %v", err)
	}
	if _, err := cli.Delete(ctx, k); err != nil {
		t.Fatalf("Delete: %v", err)
	}
	if _, found, err := cli.Get(ctx, k); err != nil || found {
		t.Fatalf("expected not found after delete: found=%v err=%v", found, err)
	}
}

func TestServerRPCEdge_17(t *testing.T) {
	eng, err := engine.Open(engine.DefaultConfig(t.TempDir()))
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	defer eng.Close()
	lis, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("Listen: %v", err)
	}
	gs := server.NewGRPCServer(eng)
	go func() { _ = gs.Serve(lis) }()
	defer gs.GracefulStop()

	cli, err := client.Connect(lis.Addr().String())
	if err != nil {
		t.Fatalf("Connect: %v", err)
	}
	defer cli.Close()
	ctx := context.Background()
	k := []byte(fmt.Sprintf("rpc-17"))
	if _, err := cli.Put(ctx, k, []byte("v")); err != nil {
		t.Fatalf("Put: %v", err)
	}
	if _, err := cli.Delete(ctx, k); err != nil {
		t.Fatalf("Delete: %v", err)
	}
	if _, found, err := cli.Get(ctx, k); err != nil || found {
		t.Fatalf("expected not found after delete: found=%v err=%v", found, err)
	}
}

func TestServerRPCEdge_18(t *testing.T) {
	eng, err := engine.Open(engine.DefaultConfig(t.TempDir()))
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	defer eng.Close()
	lis, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("Listen: %v", err)
	}
	gs := server.NewGRPCServer(eng)
	go func() { _ = gs.Serve(lis) }()
	defer gs.GracefulStop()

	cli, err := client.Connect(lis.Addr().String())
	if err != nil {
		t.Fatalf("Connect: %v", err)
	}
	defer cli.Close()
	ctx := context.Background()
	k := []byte(fmt.Sprintf("rpc-18"))
	if _, err := cli.Put(ctx, k, []byte("v")); err != nil {
		t.Fatalf("Put: %v", err)
	}
	if _, err := cli.Delete(ctx, k); err != nil {
		t.Fatalf("Delete: %v", err)
	}
	if _, found, err := cli.Get(ctx, k); err != nil || found {
		t.Fatalf("expected not found after delete: found=%v err=%v", found, err)
	}
}

func TestServerRPCEdge_19(t *testing.T) {
	eng, err := engine.Open(engine.DefaultConfig(t.TempDir()))
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	defer eng.Close()
	lis, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("Listen: %v", err)
	}
	gs := server.NewGRPCServer(eng)
	go func() { _ = gs.Serve(lis) }()
	defer gs.GracefulStop()

	cli, err := client.Connect(lis.Addr().String())
	if err != nil {
		t.Fatalf("Connect: %v", err)
	}
	defer cli.Close()
	ctx := context.Background()
	k := []byte(fmt.Sprintf("rpc-19"))
	if _, err := cli.Put(ctx, k, []byte("v")); err != nil {
		t.Fatalf("Put: %v", err)
	}
	if _, err := cli.Delete(ctx, k); err != nil {
		t.Fatalf("Delete: %v", err)
	}
	if _, found, err := cli.Get(ctx, k); err != nil || found {
		t.Fatalf("expected not found after delete: found=%v err=%v", found, err)
	}
}
