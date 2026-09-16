// Package vlog implements the append-only Value Log for WiscKey/Nezha
// key-value separation, supporting concurrent pread lookups, torn-tail
// crash recovery, and SeqID-based speculative tail truncation.
package vlog
