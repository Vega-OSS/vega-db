# Nezha Consensus Readiness

## 1. SafeGCWatermark (`commit-point`)

GC only compacts ValueLog segments with `MaxSeqID <= SafeGCWatermark`.

