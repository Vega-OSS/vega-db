# Nezha Consensus Readiness

## 1. SafeGCWatermark (`commit-point`)

GC only compacts ValueLog segments with `MaxSeqID <= SafeGCWatermark`.

## 2. Speculative Rollback (`RollbackTo`)

On leader deposition, `Engine.RollbackTo(commitPoint)` truncates uncommitted ValueLog records.

## 3. Follower Execution Model

Followers persist logs and checkpoint at `commit-point` without hot-path execution.
