# Vega

**Vega** is a pure-Go, Nezha-inspired key-value separated storage engine with 3-phase adaptive garbage collection, internal gRPC API, REST->gRPC transcoding proxy sidecar, and OpenTelemetry tracing.

## Core Architecture

- **MemTable:** SkipList in memory for fast ordered writes.
- **WAL:** CRC32-checksummed Write-Ahead Log with torn-tail recovery.
- **ValueLog (`vLog`):** Append-only value log for large values (`> InlineThreshold`), with `SeqID` bounds and `TruncateAfterSeqID` for future Nezha speculative rollback.
- **LSM Index:** Pure-Go leveled SSTables with 4 KB data blocks and embedded Bloom filters.
- **3-Phase Nezha GC:** `Pre-GC` -> `During-GC` -> `Post-GC` with `SortedFile`, 4 KB `SparseIndex`, bounded `InlineCache`, and `SafeGCWatermark`.
- **gRPC + REST Proxy Sidecar:** `vegaserver` (gRPC `:9090`) and `vegaproxy` (REST `:8080`) with W3C TraceContext + OTLP/Jaeger export.

## Quickstart

```bash
make build
make test
make race
docker compose up --build
```
