package engine

import "github.com/Vega-DB/vega/internal/gc"

// Config configures the Vega storage engine.
type Config struct {
	DataDir             string
	InlineThreshold     int    // Values <= InlineThreshold bytes are stored inline in LSM
	GCThresholdBytes    int64  // Active ValueLog size threshold to trigger background GC
	MemTableSize        uint64 // MemTable flush threshold in bytes
	L0CompactionTrigger int    // L0 SSTable count triggering L0->L1 compaction
	SparseBlockBytes    int64  // Sparse index block granularity in SortedFile
	InlineCacheBytes    int64  // Bounded LRU cache size for SortedFile small values
	SyncWrites          bool   // fsync WAL and ValueLog on every write
	AutoCommitWatermark bool   // In single-node mode, advance SafeGCWatermark on every write
}

// DefaultConfig returns production-sensible defaults for single-node Vega.
func DefaultConfig(dataDir string) Config {
	return Config{
		DataDir:             dataDir,
		InlineThreshold:     256,
		GCThresholdBytes:    64 * 1024 * 1024, // 64 MB
		MemTableSize:        4 * 1024 * 1024,  // 4 MB
		L0CompactionTrigger: 4,
		SparseBlockBytes:    gc.DefaultIndexBlockBytes,
		InlineCacheBytes:    16 * 1024 * 1024, // 16 MB
		SyncWrites:          false,
		AutoCommitWatermark: true,
	}
}

// Stats captures live storage engine and GC telemetry.
type Stats struct {
	Phase             gc.Phase `json:"phase"`
	GCRound           int      `json:"gc_round"`
	GCInProgress      bool     `json:"gc_in_progress"`
	LatestSeqID       uint64   `json:"latest_seq_id"`
	SafeGCWatermark   uint64   `json:"safe_gc_watermark"`
	ActiveVLogBytes   int64    `json:"active_vlog_bytes"`
	SortedFileBytes   int64    `json:"sorted_file_bytes"`
	SortedSparseCount int      `json:"sorted_sparse_count"`
	MemTableBytes     uint64   `json:"memtable_bytes"`
	MemTableKeys      int64    `json:"memtable_keys"`
	L0SSTables        int      `json:"l0_sstables"`
	L1SSTables        int      `json:"l1_sstables"`
	TotalSSTBytes     int64    `json:"total_sst_bytes"`
	PutCount          uint64   `json:"put_count"`
	GetCount          uint64   `json:"get_count"`
	DeleteCount       uint64   `json:"delete_count"`
	ScanCount         uint64   `json:"scan_count"`
	SortedCacheHits   uint64   `json:"sorted_cache_hits"`
	SortedCacheMisses uint64   `json:"sorted_cache_misses"`
}
