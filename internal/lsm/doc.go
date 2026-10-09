// Package lsm implements a pure-Go Log-Structured Merge-tree index storing
// inline small values, ValueLog pointers, and SeqID-ordered tombstones across
// MemTables, WAL, and leveled SSTables.
package lsm
