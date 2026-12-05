// Package proxy implements the REST-to-gRPC transcoding proxy sidecar
// for Vega, propagating OpenTelemetry trace context across HTTP -> gRPC hops.
package proxy

import (
	"encoding/json"
	"io"
	"net/http"
	"strconv"
	"strings"

	"go.opentelemetry.io/contrib/instrumentation/google.golang.org/grpc/otelgrpc"
	"go.opentelemetry.io/contrib/instrumentation/net/http/otelhttp"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"

	vegav1 "github.com/Vega-DB/vega/proto/vega/v1"
)

// Proxy transcodes REST/JSON HTTP requests to Vega's internal gRPC API.
type Proxy struct {
	client vegav1.VegaKVServiceClient
	conn   *grpc.ClientConn
}

// Dial connects to a Vega gRPC server at target and returns a Proxy.
func Dial(target string) (*Proxy, error) {
	conn, err := grpc.NewClient(
		target,
		grpc.WithTransportCredentials(insecure.NewCredentials()),
		grpc.WithStatsHandler(otelgrpc.NewClientHandler()),
	)
	if err != nil {
		return nil, err
	}
	return &Proxy{
		client: vegav1.NewVegaKVServiceClient(conn),
		conn:   conn,
	}, nil
}

// NewFromClient wraps an existing VegaKVServiceClient (useful for testing).
func NewFromClient(client vegav1.VegaKVServiceClient) *Proxy {
	return &Proxy{client: client}
}

// Close closes the underlying gRPC connection if owned by the Proxy.
func (p *Proxy) Close() error {
	if p.conn != nil {
		return p.conn.Close()
	}
	return nil
}

// Handler returns an OpenTelemetry-instrumented http.Handler with CORS enabled.
func (p *Proxy) Handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/healthz", p.handleHealth)
	mux.HandleFunc("/api/v1/stats", p.handleStats)
	mux.HandleFunc("/api/v1/gc", p.handleGC)
	mux.HandleFunc("/api/v1/scan", p.handleScan)
	mux.HandleFunc("/api/v1/kv/", p.handleKV)

	cors := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, PUT, POST, DELETE, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type, traceparent, tracestate")
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		mux.ServeHTTP(w, r)
	})

	return otelhttp.NewHandler(cors, "vega-rest-proxy", otelhttp.WithFilter(func(r *http.Request) bool {
		return r.URL.Path != "/api/v1/stats" && r.URL.Path != "/healthz"
	}))
}

func (p *Proxy) handleHealth(w http.ResponseWriter, r *http.Request) {
	resp, err := p.client.Health(r.Context(), &vegav1.HealthRequest{})
	if err != nil {
		writeJSON(w, http.StatusServiceUnavailable, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{
		"status": resp.Status,
		"phase":  resp.Phase,
	})
}

func (p *Proxy) handleStats(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	resp, err := p.client.Stats(r.Context(), &vegav1.StatsRequest{})
	if err != nil {
		writeJSON(w, http.StatusBadGateway, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, resp)
}

func (p *Proxy) handleGC(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	resp, err := p.client.TriggerGC(r.Context(), &vegav1.TriggerGCRequest{})
	if err != nil {
		writeJSON(w, http.StatusBadGateway, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, resp)
}

func (p *Proxy) handleScan(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	q := r.URL.Query()
	var limit uint32
	if l := q.Get("limit"); l != "" {
		if parsed, err := strconv.ParseUint(l, 10, 32); err == nil {
			limit = uint32(parsed)
		}
	}
	resp, err := p.client.Scan(r.Context(), &vegav1.ScanRequest{
		StartKey: []byte(q.Get("start")),
		EndKey:   []byte(q.Get("end")),
		Limit:    limit,
	})
	if err != nil {
		writeJSON(w, http.StatusBadGateway, map[string]string{"error": err.Error()})
		return
	}
	type itemDTO struct {
		Key   string `json:"key"`
		Value string `json:"value"`
	}
	items := make([]itemDTO, 0, len(resp.Items))
	for _, it := range resp.Items {
		items = append(items, itemDTO{Key: string(it.Key), Value: string(it.Value)})
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"count": len(items),
		"items": items,
	})
}

func (p *Proxy) handleKV(w http.ResponseWriter, r *http.Request) {
	key := strings.TrimPrefix(r.URL.Path, "/api/v1/kv/")
	if key == "" {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "key required"})
		return
	}

	switch r.Method {
	case http.MethodGet:
		resp, err := p.client.Get(r.Context(), &vegav1.GetRequest{Key: []byte(key)})
		if err != nil {
			writeJSON(w, http.StatusBadGateway, map[string]string{"error": err.Error()})
			return
		}
		if !resp.Found {
			writeJSON(w, http.StatusNotFound, map[string]any{"key": key, "found": false})
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{
			"key":   key,
			"value": string(resp.Value),
			"found": true,
		})

	case http.MethodPut:
		body, err := io.ReadAll(io.LimitReader(r.Body, 16*1024*1024))
		if err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
			return
		}
		var payload struct {
			Value string `json:"value"`
		}
		val := body
		if strings.Contains(r.Header.Get("Content-Type"), "application/json") {
			if err := json.Unmarshal(body, &payload); err == nil {
				val = []byte(payload.Value)
			}
		}
		resp, err := p.client.Put(r.Context(), &vegav1.PutRequest{
			Key:   []byte(key),
			Value: val,
		})
		if err != nil {
			writeJSON(w, http.StatusBadGateway, map[string]string{"error": err.Error()})
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{
			"key":    key,
			"seq_id": resp.SeqId,
		})

	case http.MethodDelete:
		resp, err := p.client.Delete(r.Context(), &vegav1.DeleteRequest{Key: []byte(key)})
		if err != nil {
			writeJSON(w, http.StatusBadGateway, map[string]string{"error": err.Error()})
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{
			"key":    key,
			"seq_id": resp.SeqId,
		})

	default:
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
	}
}

func writeJSON(w http.ResponseWriter, code int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(v)
}
