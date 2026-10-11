// Package engine implements the top-level Vega KV-separated storage engine,
// combining an LSM key-offset index, append-only ValueLog, Nezha 3-phase
// background garbage collection, crash recovery, and consensus-ready watermark hooks.
package engine
