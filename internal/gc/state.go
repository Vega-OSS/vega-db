package gc

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
)

// Phase represents the current Nezha 3-phase GC lifecycle state.
type Phase string

const (
	// PhasePreGC means only Active Storage exists (before the first GC round).
	PhasePreGC Phase = "pre_gc"
	// PhaseDuringGC means writes are routed to New Storage while Old Storage is compacting.
	PhaseDuringGC Phase = "during_gc"
	// PhasePostGC means New Storage and Final Compacted Storage (SortedFile) are both active.
	PhasePostGC Phase = "post_gc"
)

// State is atomically persisted to kv_state.json at GC transitions so interrupted
// GC rounds can be safely resumed or redone after a crash.
type State struct {
	Phase           Phase  `json:"phase"`
	Round           int    `json:"round"`
	ActiveVLog      string `json:"active_vlog"`
	ActiveLSMDir    string `json:"active_lsm_dir"`
	OldVLog         string `json:"old_vlog,omitempty"`
	OldLSMDir       string `json:"old_lsm_dir,omitempty"`
	SortedFile      string `json:"sorted_file,omitempty"`
	SafeGCWatermark uint64 `json:"safe_gc_watermark"`
	NextFileID      uint64 `json:"next_file_id"`
}

// SaveState atomically writes State to path using write-temp + fsync + rename.
func SaveState(path string, st State) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return fmt.Errorf("gc: mkdir state dir: %w", err)
	}
	data, err := json.MarshalIndent(st, "", "  ")
	if err != nil {
		return fmt.Errorf("gc: marshal state: %w", err)
	}
	tmp := path + ".tmp"
	f, err := os.OpenFile(tmp, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o644)
	if err != nil {
		return fmt.Errorf("gc: create tmp state: %w", err)
	}
	if _, err := f.Write(data); err != nil {
		_ = f.Close()
		_ = os.Remove(tmp)
		return fmt.Errorf("gc: write tmp state: %w", err)
	}
	if err := f.Sync(); err != nil {
		_ = f.Close()
		_ = os.Remove(tmp)
		return fmt.Errorf("gc: sync tmp state: %w", err)
	}
	if err := f.Close(); err != nil {
		_ = os.Remove(tmp)
		return fmt.Errorf("gc: close tmp state: %w", err)
	}
	if err := os.Rename(tmp, path); err != nil {
		return fmt.Errorf("gc: rename state: %w", err)
	}
	return nil
}

// LoadState reads State from path. Returns (State{}, false, nil) if not found.
func LoadState(path string) (State, bool, error) {
	data, err := os.ReadFile(path)
	if os.IsNotExist(err) {
		return State{}, false, nil
	}
	if err != nil {
		return State{}, false, fmt.Errorf("gc: read state: %w", err)
	}
	var st State
	if err := json.Unmarshal(data, &st); err != nil {
		return State{}, false, fmt.Errorf("gc: unmarshal state: %w", err)
	}
	return st, true, nil
}
