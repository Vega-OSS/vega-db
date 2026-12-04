# Nezha Consensus Readiness

## 1. SafeGCWatermark (`commit-point`)

GC only compacts ValueLog segments with `MaxSeqID <= SafeGCWatermark`.

## 2. Speculative Rollback (`RollbackTo`)

On leader deposition, `Engine.RollbackTo(commitPoint)` truncates uncommitted ValueLog records.

