# Vega

[![Go Reference](https://pkg.go.dev/badge/github.com/Vega-DB/vega.svg)](https://pkg.go.dev/github.com/Vega-DB/vega)
[![License: MIT](https://img.shields.io/badge/License-MIT-yellow.svg)](https://opensource.org/licenses/MIT)

**Vega** is a pure-Go, high-performance key-value store inspired by **WiscKey** and the **Nezha** storage & consensus architecture. It implements key-value separation with a 3-phase adaptive garbage collection framework, an internal gRPC API, a REST-to-gRPC transcoding proxy sidecar, and OpenTelemetry tracing (Jaeger-compatible)—designed on a single node with clean watermark and rollback hooks for future multi-node **Stanford Nezha** consensus integration.

---

## Key Features

- **Key-Value Separation (`vLog` + LSM):** Values larger than `InlineThreshold` (default `256 B`) are written once to an append-only `ValueLog`, while the pure-Go LSM-tree stores only lightweight `(FileID, Offset, Size, SeqID)` pointers (small values are inlined directly).
- **Nezha 3-Phase Adaptive GC (`Pre-GC` → `During-GC` → `Post-GC`):**
  - Atomically switches incoming writes to **New Storage** when GC triggers.
  - Compacts **Old Storage** (and merges previous `SortedFile` rounds iteratively) into a key-sorted `SortedFile` with a 4 KB-block `SparseIndex` and bounded LRU `InlineCache`.
  - Executes `Get` and `Scan` in parallel across active modules during and after GC.
  - Persists atomic `kv_state.json` transitions for crash-safe, re-entrant GC recovery.
- **Consensus-Ready Watermark & Rollback Hooks:**
  - Every mutation receives a monotonic `SeqID`.
  - `SafeGCWatermark` (`SetCommitPoint`) prevents GC from compacting or deleting uncommitted entries.
  - `RollbackTo(seqID)` and `ValueLog.TruncateAfterSeqID(seqID)` support speculative execution rollback for future Stanford Nezha leader deposition.
- **gRPC + REST Proxy Sidecar + OpenTelemetry:**
  - `vegaserver` (`:9090`): Internal gRPC service (`vega.v1.VegaKVService`).
  - `vegaproxy` (`:8080`): Standalone REST-to-gRPC transcoding sidecar with CORS and W3C TraceContext propagation to Jaeger.

---

## Architecture & Package Map

| Package | Responsibility |
|---|---|
| `internal/encoding` | Varint, big-endian integers, CRC32 IEEE checksums, entry serialization |
| `internal/memtable` | In-memory sorted SkipList write buffer |
| `internal/bloom` | SplitMix64 double-hashing Bloom filter with binary serialization |
| `internal/wal` | CRC32-checksummed Write-Ahead Log with torn-tail crash recovery |
| `internal/vlog` | Append-only `ValueLog` with concurrent `pread` and `TruncateAfterSeqID` |
| `internal/sstable` | Immutable 4 KB-block SSTables with block index and embedded Bloom filter |
| `internal/lsm` | Pure-Go LSM-tree index (MemTable, WAL, L0/L1 compaction, tombstones) |
| `internal/gc` | `SortedFile`, 4 KB `SparseIndex`, LRU `InlineCache`, atomic `kv_state.json` |
| `internal/engine` | Top-level engine, 3-phase parallel `Get`/`Scan`, background GC, watermark hooks |
| `internal/telemetry` | OpenTelemetry OTLP/gRPC tracer and W3C TraceContext propagator |
| `internal/server` | `VegaKVService` gRPC server with span instrumentation |
| `internal/proxy` | REST-to-gRPC transcoding HTTP handler (`vegaproxy`) |
| `pkg/client` | Go SDK gRPC client |

---

## APIs

### Internal gRPC (`vega.v1.VegaKVService` on `:9090`)
- `Put(key, value) -> seq_id`
- `Get(key) -> (value, found)`
- `Delete(key) -> seq_id`
- `Scan(start_key, end_key, limit) -> items[]`
- `Stats() -> StatsResponse`
- `TriggerGC() -> TriggerGCResponse`
- `Health() -> HealthResponse`

### REST Proxy Sidecar (`vegaproxy` on `:8080`)
| Method & Path | Description |
|---|---|
| `PUT /api/v1/kv/{key}` | Insert or update a key (`{"value": "..."}` or raw body) |
| `GET /api/v1/kv/{key}` | Point lookup |
| `DELETE /api/v1/kv/{key}` | Delete key (writes tombstone) |
| `GET /api/v1/scan?start=&end=&limit=` | Ordered range scan |
| `GET /api/v1/stats` | Live engine, LSM, `vLog`, and 3-phase GC metrics |
| `POST /api/v1/gc` | Trigger a background GC round |
| `GET /healthz` | Health & current GC phase check |

---

## Quickstart

### Build & Test Locally

```bash
# Build vegaserver and vegaproxy binaries into bin/
make build

# Run all unit & integration tests
make test

# Run with Go race detector
make race

# Run benchmarks
make bench
```

### Run with Docker Compose

```bash
docker compose up --build
```

- **gRPC Server:** `localhost:9090`
- **REST Proxy:** `http://localhost:8080`

For the full observability & evaluator showcase stack (including **Jaeger** distributed tracing and the live **Demo UI**), see `../vega-demo`.

---

## Documentation

- [Architecture Overview](docs/ARCHITECTURE.md)
- [API Reference](docs/API.md)
- [Nezha Consensus Readiness](docs/NEZHA_CONSENSUS_READINESS.md)

## License

This project is licensed under the MIT License - see the [LICENSE](LICENSE) file for details.
