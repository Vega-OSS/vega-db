package engine

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"

	"github.com/Vega-DB/vega/internal/gc"
	"github.com/Vega-DB/vega/internal/lsm"
	"github.com/Vega-DB/vega/internal/vlog"
)

func (e *Engine) maybeTriggerGC() {
	if e.cfg.GCThresholdBytes <= 0 || e.closed.Load() {
		return
	}
	e.mu.RLock()
	shouldTrigger := !e.gcInProgress &&
		e.activeVLog.Size() >= e.cfg.GCThresholdBytes &&
		e.activeVLog.MaxSeqID() <= e.safeGCWatermark.Load()
	e.mu.RUnlock()

	if shouldTrigger {
		_ = e.TriggerGC()
	}
}

// TriggerGC initiates a Nezha 3-phase background garbage collection round.
func (e *Engine) TriggerGC() error {
	if e.closed.Load() {
		return os.ErrClosed
	}

	e.mu.Lock()
	if e.gcInProgress {
		e.mu.Unlock()
		return ErrGCInProgress
	}
	// Ensure all entries in activeVLog are committed <= SafeGCWatermark.
	if e.activeVLog.MaxSeqID() > e.safeGCWatermark.Load() {
		e.mu.Unlock()
		return ErrWatermarkViolation
	}

	newID := e.nextFileID
	e.nextFileID++
	newVPath := filepath.Join(e.cfg.DataDir, "vlog", fmt.Sprintf("vlog_%06d.log", newID))
	newLDir := filepath.Join(e.cfg.DataDir, "lsm", fmt.Sprintf("lsm_%06d", newID))

	newVL, err := vlog.Open(newVPath, newID, e.cfg.SyncWrites)
	if err != nil {
		e.mu.Unlock()
		return err
	}
	newLM, err := e.openLSM(newLDir)
	if err != nil {
		_ = newVL.Close()
		e.mu.Unlock()
		return err
	}

	// Atomically switch Active -> Old and New -> Active.
	e.oldVLog = e.activeVLog
	e.oldLSM = e.activeLSM
	e.activeVLog = newVL
	e.activeLSM = newLM
	e.round++
	e.phase = gc.PhaseDuringGC
	e.gcInProgress = true

	if err := e.persistStateLocked(); err != nil {
		e.mu.Unlock()
		return err
	}

	e.gcWg.Add(1)
	e.mu.Unlock()

	go e.runGCMigration()
	return nil
}

// WaitGC blocks until any in-flight background GC round completes.
func (e *Engine) WaitGC() {
	e.gcWg.Wait()
}

func (e *Engine) runGCMigration() {
	defer e.gcWg.Done()

	e.mu.RLock()
	round := e.round
	oldLM := e.oldLSM
	oldVL := e.oldVLog
	prevSF := e.sortedFile
	e.mu.RUnlock()

	sortedPath := filepath.Join(e.cfg.DataDir, "vlog", fmt.Sprintf("sorted_%06d.vlog", round))
	sw, err := gc.NewSortedWriter(sortedPath, e.cfg.SparseBlockBytes, e.cfg.InlineCacheBytes, e.cfg.InlineThreshold)
	if err != nil {
		e.abortGC()
		return
	}

	if err := e.mergeIntoSorted(oldLM, oldVL, prevSF, sw); err != nil {
		sw.Abort()
		e.abortGC()
		return
	}

	newSF, err := sw.Finish()
	if err != nil {
		sw.Abort()
		e.abortGC()
		return
	}

	// Transition to Post-GC and persist state BEFORE deleting obsolete files.
	e.mu.Lock()
	oldVPath := oldVL.Path()
	oldLDir := e.oldLSMDir()
	var prevSortedPath string
	if prevSF != nil {
		prevSortedPath = prevSF.Path
	}

	_ = oldVL.Close()
	_ = oldLM.Close()
	e.oldVLog = nil
	e.oldLSM = nil
	e.sortedFile = newSF
	e.phase = gc.PhasePostGC
	e.gcInProgress = false
	_ = e.persistStateLocked()
	e.mu.Unlock()

	// Clean up obsolete files
	_ = os.Remove(oldVPath)
	_ = os.RemoveAll(oldLDir)
	if prevSortedPath != "" && prevSortedPath != newSF.Path {
		_ = os.Remove(prevSortedPath)
	}
}

func (e *Engine) abortGC() {
	e.mu.Lock()
	e.gcInProgress = false
	e.mu.Unlock()
}

func (e *Engine) mergeIntoSorted(oldLM *lsm.LSM, oldVL *vlog.ValueLog, prevSF *gc.SortedFile, sw *gc.SortedWriter) error {
	oldEntries, err := oldLM.Scan(nil, nil)
	if err != nil {
		return err
	}

	var prevRecs []vlog.Record
	if prevSF != nil {
		if err := prevSF.ScanAll(func(rec vlog.Record) error {
			prevRecs = append(prevRecs, rec)
			return nil
		}); err != nil {
			return err
		}
	}

	resolveOld := func(ent lsm.KeyEntry) ([]byte, error) {
		if ent.Value.Tag == lsm.TagInline {
			return ent.Value.Inline, nil
		}
		rec, err := oldVL.ReadAt(ent.Value.Pointer.Offset, ent.Value.Pointer.Size)
		if err != nil {
			return nil, err
		}
		return rec.Value, nil
	}

	// 2-way streaming merge in ascending key order.
	i, j := 0, 0
	for i < len(oldEntries) && j < len(prevRecs) {
		cmp := bytes.Compare(oldEntries[i].Key, prevRecs[j].Key)
		if cmp < 0 {
			val, err := resolveOld(oldEntries[i])
			if err != nil {
				return err
			}
			if err := sw.Write(oldEntries[i].Value.SeqID, oldEntries[i].Key, val); err != nil {
				return err
			}
			i++
		} else if cmp > 0 {
			// Check if oldLM has a tombstone for prevRecs[j].Key
			dv, ok, err := oldLM.Get(prevRecs[j].Key)
			if err != nil {
				return err
			}
			if !ok || dv.Tag != lsm.TagTombstone {
				if err := sw.Write(prevRecs[j].SeqID, prevRecs[j].Key, prevRecs[j].Value); err != nil {
					return err
				}
			}
			j++
		} else {
			// Same key: oldEntries[i] is newer than prevRecs[j]
			val, err := resolveOld(oldEntries[i])
			if err != nil {
				return err
			}
			if err := sw.Write(oldEntries[i].Value.SeqID, oldEntries[i].Key, val); err != nil {
				return err
			}
			i++
			j++
		}
	}

	for ; i < len(oldEntries); i++ {
		val, err := resolveOld(oldEntries[i])
		if err != nil {
			return err
		}
		if err := sw.Write(oldEntries[i].Value.SeqID, oldEntries[i].Key, val); err != nil {
			return err
		}
	}

	for ; j < len(prevRecs); j++ {
		dv, ok, err := oldLM.Get(prevRecs[j].Key)
		if err != nil {
			return err
		}
		if !ok || dv.Tag != lsm.TagTombstone {
			if err := sw.Write(prevRecs[j].SeqID, prevRecs[j].Key, prevRecs[j].Value); err != nil {
				return err
			}
		}
	}

	return nil
}
