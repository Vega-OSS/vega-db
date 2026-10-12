// Package client provides the official Go SDK client for Vega's internal gRPC API.
package client

import (
	"context"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"

	vegav1 "github.com/Vega-DB/vega/proto/vega/v1"
)

// Client wraps a gRPC connection to a Vega server.
type Client struct {
	conn *grpc.ClientConn
	rpc  vegav1.VegaKVServiceClient
}

// Connect dials a Vega gRPC server at addr.
func Connect(addr string) (*Client, error) {
	conn, err := grpc.NewClient(addr, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		return nil, err
	}
	return &Client{
		conn: conn,
		rpc:  vegav1.NewVegaKVServiceClient(conn),
	}, nil
}

// Put writes a key-value pair and returns its assigned SeqID.
func (c *Client) Put(ctx context.Context, key, value []byte) (uint64, error) {
	resp, err := c.rpc.Put(ctx, &vegav1.PutRequest{Key: key, Value: value})
	if err != nil {
		return 0, err
	}
	return resp.SeqId, nil
}

// Get retrieves the value for key and whether it was found.
func (c *Client) Get(ctx context.Context, key []byte) ([]byte, bool, error) {
	resp, err := c.rpc.Get(ctx, &vegav1.GetRequest{Key: key})
	if err != nil {
		return nil, false, err
	}
	return resp.Value, resp.Found, nil
}

// Delete removes key and returns its tombstone SeqID.
func (c *Client) Delete(ctx context.Context, key []byte) (uint64, error) {
	resp, err := c.rpc.Delete(ctx, &vegav1.DeleteRequest{Key: key})
	if err != nil {
		return 0, err
	}
	return resp.SeqId, nil
}

// Scan returns key-value pairs in [startKey, endKey] up to limit.
func (c *Client) Scan(ctx context.Context, startKey, endKey []byte, limit uint32) ([]*vegav1.KeyValue, error) {
	resp, err := c.rpc.Scan(ctx, &vegav1.ScanRequest{
		StartKey: startKey,
		EndKey:   endKey,
		Limit:    limit,
	})
	if err != nil {
		return nil, err
	}
	return resp.Items, nil
}

// Stats returns live engine and GC statistics.
func (c *Client) Stats(ctx context.Context) (*vegav1.StatsResponse, error) {
	return c.rpc.Stats(ctx, &vegav1.StatsRequest{})
}

// TriggerGC requests a background garbage collection round.
func (c *Client) TriggerGC(ctx context.Context) (*vegav1.TriggerGCResponse, error) {
	return c.rpc.TriggerGC(ctx, &vegav1.TriggerGCRequest{})
}

// Close closes the underlying gRPC connection.
func (c *Client) Close() error {
	return c.conn.Close()
}
