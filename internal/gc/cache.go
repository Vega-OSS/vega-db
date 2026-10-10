package gc

import (
	"container/list"
	"sync"
)

// InlineCache is a thread-safe, byte-bounded LRU cache for small values
// stored in SortedFile, avoiding disk seeks on hot point lookups.
type InlineCache struct {
	mu       sync.Mutex
	maxBytes int64
	curBytes int64
	items    map[string]*list.Element
	order    *list.List
	hits     uint64
	misses   uint64
}

type cacheEntry struct {
	key string
	val []byte
}

// NewInlineCache creates an InlineCache bounded to maxBytes.
// If maxBytes <= 0, caching is disabled.
func NewInlineCache(maxBytes int64) *InlineCache {
	return &InlineCache{
		maxBytes: maxBytes,
		items:    make(map[string]*list.Element),
		order:    list.New(),
	}
}

// Get retrieves a copy of the cached value for key, if present.
func (c *InlineCache) Get(key string) ([]byte, bool) {
	if c == nil || c.maxBytes <= 0 {
		return nil, false
	}
	c.mu.Lock()
	defer c.mu.Unlock()

	if el, ok := c.items[key]; ok {
		c.order.MoveToFront(el)
		c.hits++
		v := el.Value.(cacheEntry).val
		cp := make([]byte, len(v))
		copy(cp, v)
		return cp, true
	}
	c.misses++
	return nil, false
}

// Put inserts or updates a key-value pair in the cache, evicting LRU entries if needed.
func (c *InlineCache) Put(key string, val []byte) {
	if c == nil || c.maxBytes <= 0 {
		return
	}
	entryBytes := int64(len(key) + len(val))
	if entryBytes > c.maxBytes {
		return
	}

	c.mu.Lock()
	defer c.mu.Unlock()

	cp := make([]byte, len(val))
	copy(cp, val)

	if el, ok := c.items[key]; ok {
		old := el.Value.(cacheEntry)
		c.curBytes -= int64(len(old.key) + len(old.val))
		el.Value = cacheEntry{key: key, val: cp}
		c.curBytes += entryBytes
		c.order.MoveToFront(el)
	} else {
		el := c.order.PushFront(cacheEntry{key: key, val: cp})
		c.items[key] = el
		c.curBytes += entryBytes
	}

	for c.curBytes > c.maxBytes && c.order.Len() > 0 {
		back := c.order.Back()
		if back == nil {
			break
		}
		c.order.Remove(back)
		evicted := back.Value.(cacheEntry)
		delete(c.items, evicted.key)
		c.curBytes -= int64(len(evicted.key) + len(evicted.val))
	}
}

// Stats returns (hits, misses, currentBytes).
func (c *InlineCache) Stats() (uint64, uint64, int64) {
	if c == nil {
		return 0, 0, 0
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.hits, c.misses, c.curBytes
}
