// Package gc implements Nezha-inspired 3-phase garbage collection components:
// SortedFile compaction, 4KB-block SparseIndex, bounded InlineCache, and
// atomic kv_state.json persistence for crash-safe iterative GC rounds.
package gc
