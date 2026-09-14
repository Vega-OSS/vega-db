// Package wal implements a crash-safe, CRC32-checksummed Write-Ahead Log
// for persisting MemTable mutations and supporting torn-tail truncation on recovery.
package wal
