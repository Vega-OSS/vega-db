package engine

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"sync"
	"sync/atomic"

	"github.com/Vega-DB/vega/internal/gc"
	"github.com/Vega-DB/vega/internal/lsm"
	"github.com/Vega-DB/vega/internal/vlog"
)

var (
	// ErrKeyNotFound is returned when a key does not exist or has been deleted.
	ErrKeyNotFound = errors.New("engine: key not found")
	// ErrGCInProgress is returned when a manual GC is requested while one is running.
	ErrGCInProgress = errors.New("engine: garbage collection already in progress")
	// ErrWatermarkViolation is returned if RollbackTo attempts to cross SafeGCWatermark.
	ErrWatermarkViolation = errors.New("engine: cannot rollback past SafeGCWatermark")
)

// KV represents a single key-value pair returned by Scan.
type KV struct {
	Key   []byte
	Value []byte
}

// Engine is the top-level Nezha-inspired KV-separated storage engine.
type Engine struct {
	cfg       Config
	statePath string

	mu           sync.RWMutex
	phase        gc.Phase
	round        int
	gcInProgress bool

	activeVLog *vlog.ValueLog
	activeLSM  *lsm.LSM

	oldVLog *vlog.ValueLog
	oldLSM  *lsm.LSM

	sortedFile *gc.SortedFile

	nextFileID      uint64
	nextSeq         atomic.Uint64
	safeGCWatermark atomic.Uint64

	putCount    atomic.Uint64
	getCount    atomic.Uint64
	deleteCount atomic.Uint64
	scanCount   atomic.Uint64

	gcWg   sync.WaitGroup
	closed atomic.Bool
}

// Open initializes or recovers an Engine from cfg.DataDir.
func Open(cfg Config) (*Engine, error) {
	if cfg.DataDir == "" {
		return nil, errors.New("engine: DataDir is required")
	}
	if cfg.InlineThreshold <= 0 {
		cfg.InlineThreshold = 256
	}
	if cfg.SparseBlockBytes <= 0 {
		cfg.SparseBlockBytes = gc.DefaultIndexBlockBytes
	}
	if err := os.MkdirAll(filepath.Join(cfg.DataDir, "vlog"), 0o755); err != nil {
		return nil, err
	}
	if err := os.MkdirAll(filepath.Join(cfg.DataDir, "lsm"), 0o755); err != nil {
		return nil, err
	}

	e := &Engine{
		cfg:       cfg,
		statePath: filepath.Join(cfg.DataDir, "kv_state.json"),
	}

	st, exists, err := gc.LoadState(e.statePath)
	if err != nil {
		return nil, err
	}

	if !exists {
		e.phase = gc.PhasePreGC
		e.round = 0
		e.nextFileID = 1

		vPath := filepath.Join(cfg.DataDir, "vlog", fmt.Sprintf("vlog_%06d.log", e.nextFileID))
		lDir := filepath.Join(cfg.DataDir, "lsm", fmt.Sprintf("lsm_%06d", e.nextFileID))
		e.nextFileID++

		vl, err := vlog.Open(vPath, 1, cfg.SyncWrites)
		if err != nil {
			return nil, err
		}
		lm, err := e.openLSM(lDir)
		if err != nil {
			_ = vl.Close()
			return nil, err
		}
		e.activeVLog = vl
		e.activeLSM = lm

		if err := e.persistStateLocked(); err != nil {
			_ = vl.Close()
			_ = lm.Close()
			return nil, err
		}
		return e, nil
	}

	// Recover existing state
	e.phase = st.Phase
	e.round = st.Round
	e.nextFileID = st.NextFileID
	e.safeGCWatermark.Store(st.SafeGCWatermark)

	activeID := uint64(e.round + 1)
	vl, err := vlog.Open(st.ActiveVLog, activeID, cfg.SyncWrites)
	if err != nil {
		return nil, err
	}
	lm, err := e.openLSM(st.ActiveLSMDir)
	if err != nil {
		_ = vl.Close()
		return nil, err
	}
	e.activeVLog = vl
	e.activeLSM = lm

	maxSeq := lm.MaxSeqID()
	if vl.MaxSeqID() > maxSeq {
		maxSeq = vl.MaxSeqID()
	}

	if st.SortedFile != "" {
		if _, statErr := os.Stat(st.SortedFile); statErr == nil {
			sf, err := gc.OpenSortedFile(st.SortedFile, cfg.SparseBlockBytes, cfg.InlineCacheBytes)
			if err != nil {
				_ = vl.Close()
				_ = lm.Close()
				return nil, err
			}
			e.sortedFile = sf
		}
	}

	if st.Phase == gc.PhaseDuringGC && st.OldVLog != "" && st.OldLSMDir != "" {
		oldVL, err := vlog.Open(st.OldVLog, uint64(e.round), cfg.SyncWrites)
		if err != nil {
			_ = vl.Close()
			_ = lm.Close()
			return nil, err
		}
		oldLM, err := e.openLSM(st.OldLSMDir)
		if err != nil {
			_ = oldVL.Close()
			_ = vl.Close()
			_ = lm.Close()
			return nil, err
		}
		e.oldVLog = oldVL
		e.oldLSM = oldLM
		if oldLM.MaxSeqID() > maxSeq {
			maxSeq = oldLM.MaxSeqID()
		}
		e.nextSeq.Store(maxSeq)
		e.gcInProgress = true
		e.gcWg.Add(1)
		go e.runGCMigration()
	} else {
		e.nextSeq.Store(maxSeq)
	}

	return e, nil
}

func (e *Engine) openLSM(dir string) (*lsm.LSM, error) {
	return lsm.Open(lsm.Options{
		Dir:                 dir,
		MemTableSize:        e.cfg.MemTableSize,
		L0CompactionTrigger: e.cfg.L0CompactionTrigger,
		SyncWAL:             e.cfg.SyncWrites,
	})
}

func (e *Engine) persistStateLocked() error {
	st := gc.State{
		Phase:           e.phase,
		Round:           e.round,
		ActiveVLog:      e.activeVLog.Path(),
		ActiveLSMDir:    e.activeLSMDir(),
		SafeGCWatermark: e.safeGCWatermark.Load(),
		NextFileID:      e.nextFileID,
	}
	if e.sortedFile != nil {
		st.SortedFile = e.sortedFile.Path
	}
	if e.phase == gc.PhaseDuringGC && e.oldVLog != nil && e.oldLSM != nil {
		st.OldVLog = e.oldVLog.Path()
		st.OldLSMDir = e.oldLSMDir()
	}
	return gc.SaveState(e.statePath, st)
}

func (e *Engine) activeLSMDir() string {
	return filepath.Join(e.cfg.DataDir, "lsm", fmt.Sprintf("lsm_%06d", e.activeVLog.FileID()))
}

func (e *Engine) oldLSMDir() string {
	if e.oldVLog == nil {
		return ""
	}
	return filepath.Join(e.cfg.DataDir, "lsm", fmt.Sprintf("lsm_%06d", e.oldVLog.FileID()))
}

// Put writes or updates a key-value pair using key-value separation for values
// larger than InlineThreshold.
func (e *Engine) Put(ctx context.Context, key, value []byte) error {
	if e.closed.Load() {
		return os.ErrClosed
	}
	if err := ctx.Err(); err != nil {
		return err
	}

	e.mu.RLock()
	seqID := e.nextSeq.Add(1)
	vl := e.activeVLog
	lm := e.activeLSM

	var err error
	if len(value) <= e.cfg.InlineThreshold {
		err = lm.PutInline(seqID, key, value)
	} else {
		var ptr vlog.Pointer
		ptr, err = vl.Append(seqID, vlog.FlagPut, key, value)
		if err == nil {
			err = lm.PutPointer(seqID, key, ptr)
		}
	}
	e.mu.RUnlock()

	if err != nil {
		return err
	}
	e.putCount.Add(1)
	if e.cfg.AutoCommitWatermark {
		e.SetCommitPoint(seqID)
	}
	e.maybeTriggerGC()
	return nil
}

// Delete inserts a tombstone for key.
func (e *Engine) Delete(ctx context.Context, key []byte) error {
	if e.closed.Load() {
		return os.ErrClosed
	}
	if err := ctx.Err(); err != nil {
		return err
	}

	e.mu.RLock()
	seqID := e.nextSeq.Add(1)
	lm := e.activeLSM
	err := lm.Delete(seqID, key)
	e.mu.RUnlock()

	if err != nil {
		return err
	}
	e.deleteCount.Add(1)
	if e.cfg.AutoCommitWatermark {
		e.SetCommitPoint(seqID)
	}
	return nil
}

// Get retrieves the value for key using Nezha's 3-phase parallel lookup.
func (e *Engine) Get(ctx context.Context, key []byte) ([]byte, error) {
	if e.closed.Load() {
		return nil, os.ErrClosed
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	e.getCount.Add(1)

	e.mu.RLock()
	phase := e.phase
	activeLM := e.activeLSM
	activeVL := e.activeVLog
	oldLM := e.oldLSM
	oldVL := e.oldVLog
	sf := e.sortedFile
	e.mu.RUnlock()

	switch phase {
	case gc.PhasePreGC:
		val, found, tombstone, err := lookupInModule(activeLM, activeVL, key)
		if err != nil {
			return nil, err
		}
		if tombstone || !found {
			return nil, ErrKeyNotFound
		}
		return val, nil

	case gc.PhaseDuringGC:
		type res struct {
			val       []byte
			found     bool
			tombstone bool
			err       error
		}
		chActive := make(chan res, 1)
		chOld := make(chan res, 1)
		chSorted := make(chan res, 1)

		go func() {
			v, f, t, err := lookupInModule(activeLM, activeVL, key)
			chActive <- res{v, f, t, err}
		}()
		go func() {
			if oldLM == nil {
				chOld <- res{}
				return
			}
			v, f, t, err := lookupInModule(oldLM, oldVL, key)
			chOld <- res{v, f, t, err}
		}()
		go func() {
			if sf == nil {
				chSorted <- res{}
				return
			}
			v, f, err := sf.Get(key)
			chSorted <- res{v, f, false, err}
		}()

		rAct := <-chActive
		if rAct.err != nil {
			return nil, rAct.err
		}
		if rAct.tombstone {
			return nil, ErrKeyNotFound
		}
		if rAct.found {
			return rAct.val, nil
		}

		rOld := <-chOld
		if rOld.err != nil {
			return nil, rOld.err
		}
		if rOld.tombstone {
			return nil, ErrKeyNotFound
		}
		if rOld.found {
			return rOld.val, nil
		}

		rSort := <-chSorted
		if rSort.err != nil {
			return nil, rSort.err
		}
		if rSort.found {
			return rSort.val, nil
		}
		return nil, ErrKeyNotFound

	case gc.PhasePostGC:
		type res struct {
			val       []byte
			found     bool
			tombstone bool
			err       error
		}
		chActive := make(chan res, 1)
		chSorted := make(chan res, 1)

		go func() {
			v, f, t, err := lookupInModule(activeLM, activeVL, key)
			chActive <- res{v, f, t, err}
		}()
		go func() {
			if sf == nil {
				chSorted <- res{}
				return
			}
			v, f, err := sf.Get(key)
			chSorted <- res{v, f, false, err}
		}()

		rAct := <-chActive
		if rAct.err != nil {
			return nil, rAct.err
		}
		if rAct.tombstone {
			return nil, ErrKeyNotFound
		}
		if rAct.found {
			return rAct.val, nil
		}

		rSort := <-chSorted
		if rSort.err != nil {
			return nil, rSort.err
		}
		if rSort.found {
			return rSort.val, nil
		}
		return nil, ErrKeyNotFound
	}
	return nil, ErrKeyNotFound
}

func lookupInModule(lm *lsm.LSM, vl *vlog.ValueLog, key []byte) ([]byte, bool, bool, error) {
	dv, found, err := lm.Get(key)
	if err != nil || !found {
		return nil, false, false, err
	}
	switch dv.Tag {
	case lsm.TagTombstone:
		return nil, false, true, nil
	case lsm.TagInline:
		return dv.Inline, true, false, nil
	case lsm.TagPointer:
		rec, err := vl.ReadAt(dv.Pointer.Offset, dv.Pointer.Size)
		if err != nil {
			return nil, false, false, err
		}
		return rec.Value, true, false, nil
	default:
		return nil, false, false, lsm.ErrInvalidValueEncoding
	}
}

// Scan returns all live key-value pairs in [startKey, endKey] sorted by key,
// executing parallel lookups across the active GC phase modules.
func (e *Engine) Scan(ctx context.Context, startKey, endKey []byte) ([]KV, error) {
	if e.closed.Load() {
		return nil, os.ErrClosed
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	e.scanCount.Add(1)

	e.mu.RLock()
	phase := e.phase
	activeLM := e.activeLSM
	activeVL := e.activeVLog
	oldLM := e.oldLSM
	oldVL := e.oldVLog
	sf := e.sortedFile
	e.mu.RUnlock()

	type scanRes struct {
		items map[string][]byte
		tomb  map[string]bool
		err   error
	}

	scanModule := func(lm *lsm.LSM, vl *vlog.ValueLog) scanRes {
		entries, err := lm.Scan(startKey, endKey)
		if err != nil {
			return scanRes{err: err}
		}
		items := make(map[string][]byte, len(entries))
		for _, ent := range entries {
			if ent.Value.Tag == lsm.TagInline {
				items[string(ent.Key)] = ent.Value.Inline
			} else if ent.Value.Tag == lsm.TagPointer {
				rec, err := vl.ReadAt(ent.Value.Pointer.Offset, ent.Value.Pointer.Size)
				if err != nil {
					return scanRes{err: err}
				}
				items[string(ent.Key)] = rec.Value
			}
		}
		return scanRes{items: items}
	}

	merged := make(map[string][]byte)

	switch phase {
	case gc.PhasePreGC:
		r := scanModule(activeLM, activeVL)
		if r.err != nil {
			return nil, r.err
		}
		merged = r.items

	case gc.PhaseDuringGC:
		chAct := make(chan scanRes, 1)
		chOld := make(chan scanRes, 1)
		chSort := make(chan scanRes, 1)

		go func() { chAct <- scanModule(activeLM, activeVL) }()
		go func() {
			if oldLM == nil {
				chOld <- scanRes{}
				return
			}
			chOld <- scanModule(oldLM, oldVL)
		}()
		go func() {
			if sf == nil {
				chSort <- scanRes{}
				return
			}
			recs, err := sf.Scan(startKey, endKey)
			if err != nil {
				chSort <- scanRes{err: err}
				return
			}
			m := make(map[string][]byte, len(recs))
			for _, rec := range recs {
				m[string(rec.Key)] = rec.Value
			}
			chSort <- scanRes{items: m}
		}()

		rSort := <-chSort
		rOld := <-chOld
		rAct := <-chAct
		if rSort.err != nil {
			return nil, rSort.err
		}
		if rOld.err != nil {
			return nil, rOld.err
		}
		if rAct.err != nil {
			return nil, rAct.err
		}
		for k, v := range rSort.items {
			merged[k] = v
		}
		for k, v := range rOld.items {
			merged[k] = v
		}
		for k, v := range rAct.items {
			merged[k] = v
		}

	case gc.PhasePostGC:
		chAct := make(chan scanRes, 1)
		chSort := make(chan scanRes, 1)
		go func() { chAct <- scanModule(activeLM, activeVL) }()
		go func() {
			if sf == nil {
				chSort <- scanRes{}
				return
			}
			recs, err := sf.Scan(startKey, endKey)
			if err != nil {
				chSort <- scanRes{err: err}
				return
			}
			m := make(map[string][]byte, len(recs))
			for _, rec := range recs {
				m[string(rec.Key)] = rec.Value
			}
			chSort <- scanRes{items: m}
		}()
		rSort := <-chSort
		rAct := <-chAct
		if rSort.err != nil {
			return nil, rSort.err
		}
		if rAct.err != nil {
			return nil, rAct.err
		}
		for k, v := range rSort.items {
			merged[k] = v
		}
		for k, v := range rAct.items {
			merged[k] = v
		}
	}

	keys := make([]string, 0, len(merged))
	for k := range merged {
		// Check if activeLSM has a tombstone shadowing an older value in old/sorted.
		if phase != gc.PhasePreGC {
			dv, ok, err := activeLM.Get([]byte(k))
			if err == nil && ok && dv.Tag == lsm.TagTombstone {
				continue
			}
		}
		keys = append(keys, k)
	}
	sort.Strings(keys)

	out := make([]KV, 0, len(keys))
	for _, k := range keys {
		out = append(out, KV{Key: []byte(k), Value: merged[k]})
	}
	return out, nil
}

// SetCommitPoint advances SafeGCWatermark (called automatically in single-node mode,
// or by Stanford Nezha's CommitInstruction in multinode mode).
func (e *Engine) SetCommitPoint(seqID uint64) {
	for {
		cur := e.safeGCWatermark.Load()
		if seqID <= cur {
			return
		}
		if e.safeGCWatermark.CompareAndSwap(cur, seqID) {
			return
		}
	}
}

// CommitPoint returns the current SafeGCWatermark.
func (e *Engine) CommitPoint() uint64 {
	return e.safeGCWatermark.Load()
}

// LatestSeqID returns the highest SeqID assigned by the engine.
func (e *Engine) LatestSeqID() uint64 {
	return e.nextSeq.Load()
}

// RollbackTo truncates uncommitted ValueLog records above seqID.
// Enforces that seqID >= SafeGCWatermark so committed/GC-eligible state is never lost.
func (e *Engine) RollbackTo(seqID uint64) error {
	if seqID < e.safeGCWatermark.Load() {
		return ErrWatermarkViolation
	}
	e.mu.Lock()
	defer e.mu.Unlock()
	if err := e.activeVLog.TruncateAfterSeqID(seqID); err != nil {
		return err
	}
	e.nextSeq.Store(seqID)
	return nil
}

// Stats returns a snapshot of engine and GC metrics.
func (e *Engine) Stats() Stats {
	e.mu.RLock()
	defer e.mu.RUnlock()

	lsmStats := e.activeLSM.Stats()
	var sortedBytes int64
	var sparseCount int
	var cacheHits, cacheMisses uint64
	if e.sortedFile != nil {
		sortedBytes = e.sortedFile.FileSize
		sparseCount = len(e.sortedFile.Sparse)
		cacheHits, cacheMisses, _ = e.sortedFile.Cache.Stats()
	}

	return Stats{
		Phase:             e.phase,
		GCRound:           e.round,
		GCInProgress:      e.gcInProgress,
		LatestSeqID:       e.nextSeq.Load(),
		SafeGCWatermark:   e.safeGCWatermark.Load(),
		ActiveVLogBytes:   e.activeVLog.Size(),
		SortedFileBytes:   sortedBytes,
		SortedSparseCount: sparseCount,
		MemTableBytes:     lsmStats.MemTableBytes,
		MemTableKeys:      lsmStats.MemTableKeys,
		L0SSTables:        lsmStats.L0Count,
		L1SSTables:        lsmStats.L1Count,
		TotalSSTBytes:     lsmStats.TotalSSTBytes,
		PutCount:          e.putCount.Load(),
		GetCount:          e.getCount.Load(),
		DeleteCount:       e.deleteCount.Load(),
		ScanCount:         e.scanCount.Load(),
		SortedCacheHits:   cacheHits,
		SortedCacheMisses: cacheMisses,
	}
}

// Close waits for any in-flight background GC, persists state, and closes all files.
func (e *Engine) Close() error {
	if !e.closed.CompareAndSwap(false, true) {
		return nil
	}
	e.gcWg.Wait()

	e.mu.Lock()
	defer e.mu.Unlock()
	_ = e.persistStateLocked()
	if e.activeVLog != nil {
		_ = e.activeVLog.Close()
	}
	if e.activeLSM != nil {
		_ = e.activeLSM.Close()
	}
	if e.oldVLog != nil {
		_ = e.oldVLog.Close()
	}
	if e.oldLSM != nil {
		_ = e.oldLSM.Close()
	}
	return nil
}
