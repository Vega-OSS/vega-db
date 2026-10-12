// Package server implements the Vega gRPC server wrapping the storage engine
// with OpenTelemetry span instrumentation.
package server

import (
	"context"
	"errors"

	"go.opentelemetry.io/contrib/instrumentation/google.golang.org/grpc/otelgrpc"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/trace"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	"github.com/Vega-DB/vega/internal/engine"
	vegav1 "github.com/Vega-DB/vega/proto/vega/v1"
)

var tracer = otel.Tracer("vega/server")

// Server implements vegav1.VegaKVServiceServer backed by an *engine.Engine.
type Server struct {
	vegav1.UnimplementedVegaKVServiceServer
	eng *engine.Engine
}

// New creates a new gRPC Server backed by eng.
func New(eng *engine.Engine) *Server {
	return &Server{eng: eng}
}

// NewGRPCServer constructs a *grpc.Server with OpenTelemetry instrumentation
// and registers the VegaKVServiceServer.
func NewGRPCServer(eng *engine.Engine) *grpc.Server {
	gs := grpc.NewServer(
		grpc.StatsHandler(otelgrpc.NewServerHandler()),
	)
	vegav1.RegisterVegaKVServiceServer(gs, New(eng))
	return gs
}

func (s *Server) Put(ctx context.Context, req *vegav1.PutRequest) (*vegav1.PutResponse, error) {
	if len(req.Key) == 0 {
		return nil, status.Error(codes.InvalidArgument, "key must not be empty")
	}
	ctx, span := tracer.Start(ctx, "engine.Put", trace.WithAttributes(
		attribute.Int("kv.key_bytes", len(req.Key)),
		attribute.Int("kv.value_bytes", len(req.Value)),
	))
	defer span.End()

	if err := s.eng.Put(ctx, req.Key, req.Value); err != nil {
		span.RecordError(err)
		return nil, status.Errorf(codes.Internal, "put failed: %v", err)
	}
	return &vegav1.PutResponse{SeqId: s.eng.LatestSeqID()}, nil
}

func (s *Server) Get(ctx context.Context, req *vegav1.GetRequest) (*vegav1.GetResponse, error) {
	if len(req.Key) == 0 {
		return nil, status.Error(codes.InvalidArgument, "key must not be empty")
	}
	st := s.eng.Stats()
	ctx, span := tracer.Start(ctx, "engine.Get", trace.WithAttributes(
		attribute.String("kv.gc_phase", string(st.Phase)),
		attribute.Int("kv.gc_round", st.GCRound),
	))
	defer span.End()

	val, err := s.eng.Get(ctx, req.Key)
	if errors.Is(err, engine.ErrKeyNotFound) {
		span.SetAttributes(attribute.Bool("kv.found", false))
		return &vegav1.GetResponse{Found: false}, nil
	}
	if err != nil {
		span.RecordError(err)
		return nil, status.Errorf(codes.Internal, "get failed: %v", err)
	}
	span.SetAttributes(attribute.Bool("kv.found", true), attribute.Int("kv.value_bytes", len(val)))
	return &vegav1.GetResponse{Value: val, Found: true}, nil
}

func (s *Server) Delete(ctx context.Context, req *vegav1.DeleteRequest) (*vegav1.DeleteResponse, error) {
	if len(req.Key) == 0 {
		return nil, status.Error(codes.InvalidArgument, "key must not be empty")
	}
	ctx, span := tracer.Start(ctx, "engine.Delete")
	defer span.End()

	if err := s.eng.Delete(ctx, req.Key); err != nil {
		span.RecordError(err)
		return nil, status.Errorf(codes.Internal, "delete failed: %v", err)
	}
	return &vegav1.DeleteResponse{SeqId: s.eng.LatestSeqID()}, nil
}

func (s *Server) Scan(ctx context.Context, req *vegav1.ScanRequest) (*vegav1.ScanResponse, error) {
	ctx, span := tracer.Start(ctx, "engine.Scan")
	defer span.End()

	kvs, err := s.eng.Scan(ctx, req.StartKey, req.EndKey)
	if err != nil {
		span.RecordError(err)
		return nil, status.Errorf(codes.Internal, "scan failed: %v", err)
	}
	limit := int(req.Limit)
	if limit > 0 && len(kvs) > limit {
		kvs = kvs[:limit]
	}
	items := make([]*vegav1.KeyValue, 0, len(kvs))
	for _, kv := range kvs {
		items = append(items, &vegav1.KeyValue{
			Key:   kv.Key,
			Value: kv.Value,
		})
	}
	span.SetAttributes(attribute.Int("kv.scan_count", len(items)))
	return &vegav1.ScanResponse{Items: items}, nil
}

func (s *Server) Stats(ctx context.Context, _ *vegav1.StatsRequest) (*vegav1.StatsResponse, error) {
	_, span := tracer.Start(ctx, "engine.Stats")
	defer span.End()

	st := s.eng.Stats()
	return &vegav1.StatsResponse{
		Phase:             string(st.Phase),
		GcRound:           int32(st.GCRound),
		GcInProgress:      st.GCInProgress,
		LatestSeqId:       st.LatestSeqID,
		SafeGcWatermark:   st.SafeGCWatermark,
		ActiveVlogBytes:   st.ActiveVLogBytes,
		SortedFileBytes:   st.SortedFileBytes,
		SortedSparseCount: int32(st.SortedSparseCount),
		MemtableBytes:     st.MemTableBytes,
		MemtableKeys:      st.MemTableKeys,
		L0Sstables:        int32(st.L0SSTables),
		L1Sstables:        int32(st.L1SSTables),
		TotalSstBytes:     st.TotalSSTBytes,
		PutCount:          st.PutCount,
		GetCount:          st.GetCount,
		DeleteCount:       st.DeleteCount,
		ScanCount:         st.ScanCount,
		SortedCacheHits:   st.SortedCacheHits,
		SortedCacheMisses: st.SortedCacheMisses,
	}, nil
}

func (s *Server) TriggerGC(ctx context.Context, _ *vegav1.TriggerGCRequest) (*vegav1.TriggerGCResponse, error) {
	_, span := tracer.Start(ctx, "engine.TriggerGC")
	defer span.End()

	err := s.eng.TriggerGC()
	if errors.Is(err, engine.ErrGCInProgress) {
		return &vegav1.TriggerGCResponse{Started: false, Message: "GC already in progress"}, nil
	}
	if err != nil {
		span.RecordError(err)
		return &vegav1.TriggerGCResponse{Started: false, Message: err.Error()}, nil
	}
	return &vegav1.TriggerGCResponse{Started: true, Message: "GC round started"}, nil
}

func (s *Server) Health(ctx context.Context, _ *vegav1.HealthRequest) (*vegav1.HealthResponse, error) {
	st := s.eng.Stats()
	return &vegav1.HealthResponse{
		Status: "SERVING",
		Phase:  string(st.Phase),
	}, nil
}
