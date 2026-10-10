package lsm

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"

	"github.com/Vega-DB/vega/internal/memtable"
	"github.com/Vega-DB/vega/internal/sstable"
	"github.com/Vega-DB/vega/internal/vlog"
	"github.com/Vega-DB/vega/internal/wal"
)

const (
	defaultMemTableSize        = 4 * 1024 * 1024 // 4 MB
	defaultL0CompactionTrigger = 4
	defaultBloomFPR            = 0.01
)

// Options configures an LSM instance.
type Options struct {
	Dir                 string
	MemTableSize        uint64
	L0CompactionTrigger int
	SyncWAL             bool
	BloomFPR            float64
}

// KeyEntry pairs a key with its decoded LSM value.
type KeyEntry struct {
	Key   []byte
	Value DecodedValue
}

// Stats reports runtime metrics for an LSM instance.
type Stats struct {
	MemTableBytes uint64
	MemTableKeys  int64
	L0Count       int
	L1Count       int
	TotalSSTBytes int64
}

// LSM is a thread-safe Log-Structured Merge-tree index.
type LSM struct {
	mu          sync.RWMutex
	opts        Options
	active      *memtable.SkipList
	imm         []*memtable.SkipList
	walFile     *wal.WAL
	walSeq      uint64
	nextSSTID   atomic.Uint64
	l0          []*sstable.Table // newest last
	l1          []*sstable.Table // non-overlapping sorted tables
	maxSeqID    uint64
	closed      bool
}

// Open opens or recovers an LSM instance in opts.Dir.
func Open(opts Options) (*LSM, error) {
	if opts.MemTableSize == 0 {
		opts.MemTableSize = defaultMemTableSize
	}
	if opts.L0CompactionTrigger <= 0 {
		opts.L0CompactionTrigger = defaultL0CompactionTrigger
	}
	if opts.BloomFPR <= 0 || opts.BloomFPR >= 1 {
		opts.BloomFPR = defaultBloomFPR
	}
	if err := os.MkdirAll(opts.Dir, 0o755); err != nil {
		return nil, fmt.Errorf("lsm: mkdir %s: %w", opts.Dir, err)
	}

	l := &LSM{
		opts:   opts,
		active: memtable.NewSkipList(),
	}

	if err := l.loadSSTables(); err != nil {
		return nil, err
	}
	if err := l.recoverWALs(); err != nil {
		_ = l.closeTables()
		return nil, err
	}
	return l, nil
}

func (l *LSM) loadSSTables() error {
	entries, err := os.ReadDir(l.opts.Dir)
	if err != nil {
		return fmt.Errorf("lsm: readdir %s: %w", l.opts.Dir, err)
	}

	type sstMeta struct {
		level int
		id    uint64
		path  string
	}
	var metas []sstMeta
	var maxID uint64

	for _, e := range entries {
		if e.IsDir() || !strings.HasSuffix(e.Name(), ".sst") {
			continue
		}
		// Format: L<level>_<id>.sst
		base := strings.TrimSuffix(e.Name(), ".sst")
		parts := strings.Split(base, "_")
		if len(parts) != 2 || !strings.HasPrefix(parts[0], "L") {
			continue
		}
		lvl, err1 := strconv.Atoi(strings.TrimPrefix(parts[0], "L"))
		id, err2 := strconv.ParseUint(parts[1], 10, 64)
		if err1 != nil || err2 != nil {
			continue
		}
		if id > maxID {
			maxID = id
		}
		metas = append(metas, sstMeta{
			level: lvl,
			id:    id,
			path:  filepath.Join(l.opts.Dir, e.Name()),
		})
	}
	l.nextSSTID.Store(maxID)

	sort.Slice(metas, func(i, j int) bool {
		return metas[i].id < metas[j].id
	})

	for _, m := range metas {
		tbl, err := sstable.Open(m.path)
		if err != nil {
			_ = l.closeTables()
			return fmt.Errorf("lsm: open sstable %s: %w", m.path, err)
		}
		if m.level == 0 {
			l.l0 = append(l.l0, tbl)
		} else {
			l.l1 = append(l.l1, tbl)
		}
	}
	return nil
}

func (l *LSM) recoverWALs() error {
	entries, err := os.ReadDir(l.opts.Dir)
	if err != nil {
		return err
	}
	var walPaths []string
	var maxWALSeq uint64
	for _, e := range entries {
		if e.IsDir() || !strings.HasSuffix(e.Name(), ".wal") {
			continue
		}
		base := strings.TrimSuffix(e.Name(), ".wal")
		seq, err := strconv.ParseUint(base, 10, 64)
		if err == nil && seq > maxWALSeq {
			maxWALSeq = seq
		}
		walPaths = append(walPaths, filepath.Join(l.opts.Dir, e.Name()))
	}
	sort.Strings(walPaths)

	for _, p := range walPaths {
		recs, err := wal.Replay(p)
		if err != nil {
			return fmt.Errorf("lsm: replay wal %s: %w", p, err)
		}
		for _, r := range recs {
			if r.SeqID > l.maxSeqID {
				l.maxSeqID = r.SeqID
			}
			if r.Type == wal.RecordDelete {
				l.active.Insert(r.Key, EncodeTombstone(r.SeqID))
			} else {
				l.active.Insert(r.Key, r.Value)
			}
		}
	}

	l.walSeq = maxWALSeq + 1
	policy := wal.SyncNever
	if l.opts.SyncWAL {
		policy = wal.SyncAlways
	}
	walPath := filepath.Join(l.opts.Dir, fmt.Sprintf("%06d.wal", l.walSeq))
	w, err := wal.Open(walPath, policy)
	if err != nil {
		return err
	}
	l.walFile = w
	return nil
}

// PutInline inserts a small value directly into the LSM index.
func (l *LSM) PutInline(seqID uint64, key, val []byte) error {
	return l.putEncoded(seqID, key, EncodeInline(seqID, val))
}

// PutPointer inserts a ValueLog pointer into the LSM index.
func (l *LSM) PutPointer(seqID uint64, key []byte, ptr vlog.Pointer) error {
	return l.putEncoded(seqID, key, EncodePointer(seqID, ptr))
}

// Delete inserts a tombstone for key at seqID.
func (l *LSM) Delete(seqID uint64, key []byte) error {
	encoded := EncodeTombstone(seqID)
	l.mu.Lock()
	defer l.mu.Unlock()
	if l.closed {
		return os.ErrClosed
	}
	if err := l.walFile.Append(wal.Record{
		SeqID: seqID,
		Type:  wal.RecordDelete,
		Key:   key,
	}); err != nil {
		return err
	}
	l.active.Insert(key, encoded)
	if seqID > l.maxSeqID {
		l.maxSeqID = seqID
	}
	return l.maybeRotateAndFlushLocked()
}

func (l *LSM) putEncoded(seqID uint64, key, encodedVal []byte) error {
	l.mu.Lock()
	defer l.mu.Unlock()
	if l.closed {
		return os.ErrClosed
	}
	if err := l.walFile.Append(wal.Record{
		SeqID: seqID,
		Type:  wal.RecordPut,
		Key:   key,
		Value: encodedVal,
	}); err != nil {
		return err
	}
	l.active.Insert(key, encodedVal)
	if seqID > l.maxSeqID {
		l.maxSeqID = seqID
	}
	return l.maybeRotateAndFlushLocked()
}

func (l *LSM) maybeRotateAndFlushLocked() error {
	if l.active.SizeBytes() < l.opts.MemTableSize {
		return nil
	}
	return l.flushLocked()
}

// Flush persists the current active MemTable to an L0 SSTable and rotates the WAL.
func (l *LSM) Flush() error {
	l.mu.Lock()
	defer l.mu.Unlock()
	if l.closed {
		return os.ErrClosed
	}
	return l.flushLocked()
}

func (l *LSM) flushLocked() error {
	if l.active.Len() == 0 {
		return nil
	}

	sstID := l.nextSSTID.Add(1)
	sstPath := filepath.Join(l.opts.Dir, fmt.Sprintf("L0_%06d.sst", sstID))
	b, err := sstable.NewBuilder(sstPath, uint64(l.active.Len()), l.opts.BloomFPR)
	if err != nil {
		return err
	}

	it := l.active.NewIterator()
	for it.SeekToFirst(); it.Valid(); it.Next() {
		if err := b.Add(it.Key(), it.Value()); err != nil {
			b.Abort()
			return err
		}
	}
	if err := b.Finish(); err != nil {
		return err
	}

	tbl, err := sstable.Open(sstPath)
	if err != nil {
		return err
	}
	l.l0 = append(l.l0, tbl)

	// Rotate WAL and remove old WALs
	oldWALPath := l.walFile.Path()
	_ = l.walFile.Close()

	l.walSeq++
	policy := wal.SyncNever
	if l.opts.SyncWAL {
		policy = wal.SyncAlways
	}
	newWALPath := filepath.Join(l.opts.Dir, fmt.Sprintf("%06d.wal", l.walSeq))
	w, err := wal.Open(newWALPath, policy)
	if err != nil {
		return err
	}
	l.walFile = w
	l.active = memtable.NewSkipList()
	_ = os.Remove(oldWALPath)

	if len(l.l0) >= l.opts.L0CompactionTrigger {
		return l.compactL0ToL1Locked()
	}
	return nil
}

// Compact triggers L0 -> L1 compaction.
func (l *LSM) Compact() error {
	l.mu.Lock()
	defer l.mu.Unlock()
	if l.closed {
		return os.ErrClosed
	}
	return l.compactL0ToL1Locked()
}

func (l *LSM) compactL0ToL1Locked() error {
	if len(l.l0) == 0 {
		return nil
	}

	// Merge all L0 and L1 tables, keeping the newest entry (highest SeqID) per key
	// and dropping tombstones since L1 is the bottom level.
	merged := make(map[string]DecodedValue)
	var oldPaths []string

	processTable := func(tbl *sstable.Table) error {
		it := tbl.NewIterator()
		for it.SeekToFirst(); it.Valid(); it.Next() {
			dv, err := DecodeValue(it.Value())
			if err != nil {
				return err
			}
			k := string(it.Key())
			if existing, ok := merged[k]; !ok || dv.SeqID >= existing.SeqID {
				merged[k] = dv
			}
		}
		return it.Err()
	}

	for _, tbl := range l.l1 {
		if err := processTable(tbl); err != nil {
			return err
		}
		oldPaths = append(oldPaths, tbl.Path())
	}
	for _, tbl := range l.l0 {
		if err := processTable(tbl); err != nil {
			return err
		}
		oldPaths = append(oldPaths, tbl.Path())
	}

	keys := make([]string, 0, len(merged))
	for k, dv := range merged {
		if dv.Tag == TagTombstone {
			continue
		}
		keys = append(keys, k)
	}
	sort.Strings(keys)

	var newL1 []*sstable.Table
	if len(keys) > 0 {
		sstID := l.nextSSTID.Add(1)
		sstPath := filepath.Join(l.opts.Dir, fmt.Sprintf("L1_%06d.sst", sstID))
		b, err := sstable.NewBuilder(sstPath, uint64(len(keys)), l.opts.BloomFPR)
		if err != nil {
			return err
		}
		for _, k := range keys {
			dv := merged[k]
			var enc []byte
			if dv.Tag == TagInline {
				enc = EncodeInline(dv.SeqID, dv.Inline)
			} else {
				enc = EncodePointer(dv.SeqID, dv.Pointer)
			}
			if err := b.Add([]byte(k), enc); err != nil {
				b.Abort()
				return err
			}
		}
		if err := b.Finish(); err != nil {
			return err
		}
		tbl, err := sstable.Open(sstPath)
		if err != nil {
			return err
		}
		newL1 = append(newL1, tbl)
	}

	for _, tbl := range l.l0 {
		_ = tbl.Close()
	}
	for _, tbl := range l.l1 {
		_ = tbl.Close()
	}
	l.l0 = nil
	l.l1 = newL1

	for _, p := range oldPaths {
		_ = os.Remove(p)
	}
	return nil
}

// Get looks up key across active MemTable, immutable MemTables, L0, and L1.
func (l *LSM) Get(key []byte) (DecodedValue, bool, error) {
	l.mu.RLock()
	defer l.mu.RUnlock()
	if l.closed {
		return DecodedValue{}, false, os.ErrClosed
	}

	if raw, ok := l.active.Search(key); ok {
		dv, err := DecodeValue(raw)
		return dv, true, err
	}
	for i := len(l.imm) - 1; i >= 0; i-- {
		if raw, ok := l.imm[i].Search(key); ok {
			dv, err := DecodeValue(raw)
			return dv, true, err
		}
	}
	for i := len(l.l0) - 1; i >= 0; i-- {
		raw, ok, err := l.l0[i].Get(key)
		if err != nil {
			return DecodedValue{}, false, err
		}
		if ok {
			dv, err := DecodeValue(raw)
			return dv, true, err
		}
	}
	for _, tbl := range l.l1 {
		raw, ok, err := tbl.Get(key)
		if err != nil {
			return DecodedValue{}, false, err
		}
		if ok {
			dv, err := DecodeValue(raw)
			return dv, true, err
		}
	}
	return DecodedValue{}, false, nil
}

// Scan returns all live (non-tombstone) entries in [startKey, endKey] sorted by key.
// If endKey is empty, it scans through the largest key.
func (l *LSM) Scan(startKey, endKey []byte) ([]KeyEntry, error) {
	l.mu.RLock()
	defer l.mu.RUnlock()
	if l.closed {
		return nil, os.ErrClosed
	}

	merged := make(map[string]DecodedValue)
	inRange := func(k []byte) bool {
		if len(startKey) > 0 && bytes.Compare(k, startKey) < 0 {
			return false
		}
		if len(endKey) > 0 && bytes.Compare(k, endKey) > 0 {
			return false
		}
		return true
	}

	scanTable := func(tbl *sstable.Table) error {
		it := tbl.NewIterator()
		if len(startKey) > 0 {
			it.Seek(startKey)
		} else {
			it.SeekToFirst()
		}
		for ; it.Valid(); it.Next() {
			k := it.Key()
			if len(endKey) > 0 && bytes.Compare(k, endKey) > 0 {
				break
			}
			dv, err := DecodeValue(it.Value())
			if err != nil {
				return err
			}
			ks := string(k)
			if existing, ok := merged[ks]; !ok || dv.SeqID >= existing.SeqID {
				merged[ks] = dv
			}
		}
		return it.Err()
	}

	for _, tbl := range l.l1 {
		if err := scanTable(tbl); err != nil {
			return nil, err
		}
	}
	for _, tbl := range l.l0 {
		if err := scanTable(tbl); err != nil {
			return nil, err
		}
	}
	for _, sl := range l.imm {
		it := sl.NewIterator()
		if len(startKey) > 0 {
			it.Seek(startKey)
		} else {
			it.SeekToFirst()
		}
		for ; it.Valid(); it.Next() {
			k := it.Key()
			if !inRange(k) {
				if len(endKey) > 0 && bytes.Compare(k, endKey) > 0 {
					break
				}
				continue
			}
			dv, err := DecodeValue(it.Value())
			if err != nil {
				return nil, err
			}
			ks := string(k)
			if existing, ok := merged[ks]; !ok || dv.SeqID >= existing.SeqID {
				merged[ks] = dv
			}
		}
	}
	{
		it := l.active.NewIterator()
		if len(startKey) > 0 {
			it.Seek(startKey)
		} else {
			it.SeekToFirst()
		}
		for ; it.Valid(); it.Next() {
			k := it.Key()
			if !inRange(k) {
				if len(endKey) > 0 && bytes.Compare(k, endKey) > 0 {
					break
				}
				continue
			}
			dv, err := DecodeValue(it.Value())
			if err != nil {
				return nil, err
			}
			ks := string(k)
			if existing, ok := merged[ks]; !ok || dv.SeqID >= existing.SeqID {
				merged[ks] = dv
			}
		}
	}

	keys := make([]string, 0, len(merged))
	for k, dv := range merged {
		if dv.Tag == TagTombstone {
			continue
		}
		keys = append(keys, k)
	}
	sort.Strings(keys)

	res := make([]KeyEntry, 0, len(keys))
	for _, k := range keys {
		res = append(res, KeyEntry{
			Key:   []byte(k),
			Value: merged[k],
		})
	}
	return res, nil
}

// MaxSeqID returns the highest SeqID recorded in this LSM instance.
func (l *LSM) MaxSeqID() uint64 {
	l.mu.RLock()
	defer l.mu.RUnlock()
	return l.maxSeqID
}

// Stats returns current LSM size and table metrics.
func (l *LSM) Stats() Stats {
	l.mu.RLock()
	defer l.mu.RUnlock()
	var totalSST int64
	for _, t := range l.l0 {
		totalSST += t.FileSize()
	}
	for _, t := range l.l1 {
		totalSST += t.FileSize()
	}
	return Stats{
		MemTableBytes: l.active.SizeBytes(),
		MemTableKeys:  l.active.Len(),
		L0Count:       len(l.l0),
		L1Count:       len(l.l1),
		TotalSSTBytes: totalSST,
	}
}

func (l *LSM) closeTables() error {
	for _, t := range l.l0 {
		_ = t.Close()
	}
	for _, t := range l.l1 {
		_ = t.Close()
	}
	return nil
}

// Close flushes the WAL and closes all open SSTables.
func (l *LSM) Close() error {
	l.mu.Lock()
	defer l.mu.Unlock()
	if l.closed {
		return nil
	}
	l.closed = true
	if l.walFile != nil {
		_ = l.walFile.Close()
	}
	return l.closeTables()
}
