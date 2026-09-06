# Vega

[![Go Reference](https://pkg.go.dev/badge/github.com/Vega-DB/vega.svg)](https://pkg.go.dev/github.com/Vega-DB/vega)
[![License: MIT](https://img.shields.io/badge/License-MIT-yellow.svg)](https://opensource.org/licenses/MIT)

**Vega** is a high-performance, single-node Key-Value store inspired by WiscKey (LSM tree with key-value separation) built from scratch in Go. It serves as the foundation for a distributed consensus KV store with Raft-coordinated garbage collection.

> 🚧 **Status:** Under active development (Prototype Phase).

## Core Architecture

- **MemTable:** Lock-free Skip List in memory for fast writes and ordered iteration.
- **WAL:** Append-only Write-Ahead Log for durability across crashes.
- **vLog (Value Log):** Separate append-only value log for large values (WiscKey separation) to drastically minimize write amplification factor (WAF).
- **SSTables:** Sorted String Tables organized in leveled hierarchy with block index and Bloom filters.
- **gRPC API:** High-efficiency client-server communication.

## Quickstart

```bash
# Clone the repository
git clone https://github.com/Vega-DB/vega.git
cd vega

# Build the server binary
make build

# Run unit tests
make test
```

## License

This project is licensed under the MIT License - see the [LICENSE](LICENSE) file for details.
