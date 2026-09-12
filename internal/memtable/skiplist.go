package memtable

import (
	"bytes"
	"math/rand"
	"sync/atomic"
)

const (
	// DefaultMaxLevel is the maximum height of a node in the SkipList.
	DefaultMaxLevel = 16
	// DefaultProbability is the promotion probability for each level (25%).
	DefaultProbability = 0.25
)

// Node represents a single node in the SkipList.
type Node struct {
	Key     []byte
	Value   []byte
	forward []*Node
}

// NewNode creates a new SkipList node with a specified level height.
func NewNode(key, value []byte, level int) *Node {
	return &Node{
		Key:     key,
		Value:   value,
		forward: make([]*Node, level),
	}
}

// SkipList is a probabilistic ordered in-memory data structure.
// It provides O(log N) average time complexity for search, insertion, and deletion.
type SkipList struct {
	head      *Node
	maxLevel  int
	level     int
	p         float64
	length    int64
	sizeBytes uint64
}

// NewSkipList creates a new SkipList with default max level (16).
func NewSkipList() *SkipList {
	return NewSkipListWithMaxLevel(DefaultMaxLevel)
}

// NewSkipListWithMaxLevel creates a new SkipList with a custom maximum level.
func NewSkipListWithMaxLevel(maxLevel int) *SkipList {
	if maxLevel <= 0 {
		maxLevel = DefaultMaxLevel
	}
	head := NewNode(nil, nil, maxLevel)
	return &SkipList{
		head:     head,
		maxLevel: maxLevel,
		level:    1,
		p:        DefaultProbability,
	}
}

// randomLevel generates a random height for a new node based on probability p (0.25).
// Uses fast bitwise checking (2 zero bits = 25% probability per level increment).
func (s *SkipList) randomLevel() int {
	lvl := 1
	for lvl < s.maxLevel && (rand.Uint32()&0x3) == 0 {
		lvl++
	}
	return lvl
}


// findGreaterOrEqual searches for the first node with key >= target.
// It returns the candidate node and a slice of predecessor nodes at each level.
func (s *SkipList) findGreaterOrEqual(key []byte) (*Node, []*Node) {
	preds := make([]*Node, s.maxLevel)
	curr := s.head

	for i := s.level - 1; i >= 0; i-- {
		for curr.forward[i] != nil && bytes.Compare(curr.forward[i].Key, key) < 0 {
			curr = curr.forward[i]
		}
		preds[i] = curr
	}

	// Move to level 0 next pointer to get the candidate node (>= key)
	curr = curr.forward[0]
	return curr, preds
}

// Insert adds a key-value pair to the SkipList or updates an existing key's value.
func (s *SkipList) Insert(key, value []byte) {
	curr, preds := s.findGreaterOrEqual(key)

	// Check if key already exists in the list (exact match)
	if curr != nil && bytes.Equal(curr.Key, key) {
		// Overwrite existing value
		oldValLen := len(curr.Value)
		curr.Value = make([]byte, len(value))
		copy(curr.Value, value)

		// Adjust sizeBytes: subtract old value len, add new value len
		delta := int64(len(value)) - int64(oldValLen)
		if delta > 0 {
			atomic.AddUint64(&s.sizeBytes, uint64(delta))
		} else if delta < 0 {
			atomic.AddUint64(&s.sizeBytes, ^uint64(-delta-1))
		}
		return
	}

	// Key does not exist — generate random height and create new node
	newLevel := s.randomLevel()
	if newLevel > s.level {
		for i := s.level; i < newLevel; i++ {
			preds[i] = s.head
		}
		s.level = newLevel
	}

	newNode := NewNode(key, value, newLevel)
	for i := 0; i < newLevel; i++ {
		newNode.forward[i] = preds[i].forward[i]
		preds[i].forward[i] = newNode
	}

	// Update counters
	atomic.AddInt64(&s.length, 1)
	atomic.AddUint64(&s.sizeBytes, uint64(len(key)+len(value)))
}

// Len returns the atomic count of unique key-value pairs stored.
func (s *SkipList) Len() int64 {
	return atomic.LoadInt64(&s.length)
}

// SizeBytes returns the approximate total memory size of stored keys and values.
func (s *SkipList) SizeBytes() uint64 {
	return atomic.LoadUint64(&s.sizeBytes)
}

// MaxLevel returns the maximum height allowed for nodes.
func (s *SkipList) MaxLevel() int {
	return s.maxLevel
}

// Search looks up a key in the SkipList.
// Returns a copy of the value bytes and true if found, nil and false otherwise.
func (s *SkipList) Search(key []byte) ([]byte, bool) {
	curr, _ := s.findGreaterOrEqual(key)
	if curr != nil && bytes.Equal(curr.Key, key) {
		valCopy := make([]byte, len(curr.Value))
		copy(valCopy, curr.Value)
		return valCopy, true
	}
	return nil, false
}

// Delete removes a key and its value from the SkipList.
// Returns true if the key existed and was deleted, false otherwise.
func (s *SkipList) Delete(key []byte) bool {
	curr, preds := s.findGreaterOrEqual(key)
	if curr == nil || !bytes.Equal(curr.Key, key) {
		return false
	}

	// Splice out node from all levels it belongs to
	for i := 0; i < len(curr.forward); i++ {
		preds[i].forward[i] = curr.forward[i]
	}

	// Reduce current level if top levels are now empty
	for s.level > 1 && s.head.forward[s.level-1] == nil {
		s.level--
	}

	// Update counters
	atomic.AddInt64(&s.length, -1)
	entrySize := uint64(len(curr.Key) + len(curr.Value))
	atomic.AddUint64(&s.sizeBytes, ^uint64(entrySize-1))

	return true
}

// Iterator defines the interface for scanning SkipList entries in sorted key order.
type Iterator interface {
	Valid() bool
	Next()
	Key() []byte
	Value() []byte
	SeekToFirst()
	Seek(key []byte)
}

type skipListIterator struct {
	sl   *SkipList
	curr *Node
}

// NewIterator creates a new Iterator over the SkipList.
func (s *SkipList) NewIterator() Iterator {
	return &skipListIterator{sl: s, curr: nil}
}

func (it *skipListIterator) Valid() bool {
	return it.curr != nil
}

func (it *skipListIterator) Next() {
	if it.curr != nil {
		it.curr = it.curr.forward[0]
	}
}

func (it *skipListIterator) Key() []byte {
	if it.curr != nil {
		return it.curr.Key
	}
	return nil
}

func (it *skipListIterator) Value() []byte {
	if it.curr != nil {
		return it.curr.Value
	}
	return nil
}

func (it *skipListIterator) SeekToFirst() {
	it.curr = it.sl.head.forward[0]
}

func (it *skipListIterator) Seek(key []byte) {
	curr, _ := it.sl.findGreaterOrEqual(key)
	it.curr = curr
}


