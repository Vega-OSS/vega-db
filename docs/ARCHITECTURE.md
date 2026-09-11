# Vega Architecture

This document describes the internal architecture of the Vega KV store.

## Overview

Vega is a single-node, WiscKey-inspired key-value store built from scratch in Go.
It uses an LSM (Log-Structured Merge) tree with key-value separation for reduced write amplification.

## Storage Engine

### Write Path

```
Client Put(key, value)
    │
    ▼
┌──────────────┐
│  WAL Append  │  ← crash safety: fsync to disk before acknowledging
└──────┬───────┘
       │
       ▼
┌──────────────────┐     ┌──────────────────┐
│  MemTable Insert │────▶│  vLog Append     │  ← if value > 256 bytes
│  (skip list)     │     │  (returns offset)│
└──────┬───────────┘     └──────────────────┘
       │ when MemTable full
       ▼
┌──────────────────┐
│  Flush to SSTable│  ← sorted, immutable file with bloom filter
└──────────────────┘
```

### Read Path

```
Client Get(key)
    │
    ▼
MemTable (active) → Immutable MemTables → L0 SSTables → L1 → L2 → ...
    │                                          │
    │ Bloom filter check per SSTable           │
    │ (skip if "definitely not here")          │
    │                                          │
    └── if value is vLog pointer ──────────────▶ vLog random read
```

## Component Map

| Package | Responsibility |
|---|---|
| `internal/encoding` | Binary serialization primitives |
| `internal/memtable` | In-memory sorted write buffer (skip list) |
| `internal/wal` | Write-ahead log for crash recovery |
| `internal/bloom` | Bloom filter for SSTable read optimization |
| `internal/sstable` | Sorted String Table file format |
| `internal/vlog` | Value log for WiscKey key-value separation |
| `internal/lsm` | LSM tree orchestration, compaction, flush |
| `internal/engine` | Top-level storage engine API |
| `internal/server` | gRPC server and request handling |

## File Formats

See individual package documentation in `internal/` for wire format details.

## Design Decisions

See [Implementation Plan](../ARCHITECTURE_DECISIONS.md) for rationale behind all design choices.
