package bloom

import (
	"encoding/binary"
	"errors"
	"hash/fnv"
	"math"
)

var (
	// ErrInvalidFilterData is returned when unmarshaling malformed Bloom filter bytes.
	ErrInvalidFilterData = errors.New("bloom: invalid serialized filter data")
)

// Filter is a probabilistic set membership structure with zero false negatives
// and a configurable false-positive rate.
type Filter struct {
	bits []byte
	m    uint64 // total number of bits
	k    uint64 // number of hash functions
	n    uint64 // number of inserted items
}

// New creates a Bloom filter sized for expectedItems and target false-positive rate fpRate.
func New(expectedItems uint64, fpRate float64) *Filter {
	if expectedItems == 0 {
		expectedItems = 1
	}
	if fpRate <= 0 || fpRate >= 1 {
		fpRate = 0.01
	}

	// m = - (n * ln(p)) / (ln(2)^2)
	mFloat := -float64(expectedItems) * math.Log(fpRate) / (math.Ln2 * math.Ln2)
	m := uint64(math.Ceil(mFloat))
	if m < 64 {
		m = 64
	}

	// k = (m / n) * ln(2)
	kFloat := (float64(m) / float64(expectedItems)) * math.Ln2
	k := uint64(math.Round(kFloat))
	if k < 1 {
		k = 1
	}
	if k > 30 {
		k = 30
	}

	byteLen := (m + 7) / 8
	return &Filter{
		bits: make([]byte, byteLen),
		m:    byteLen * 8,
		k:    k,
	}
}

// hashPair computes two independent 64-bit hashes for double hashing.
func hashPair(key []byte) (uint64, uint64) {
	h1 := fnv.New64a()
	_, _ = h1.Write(key)
	a := h1.Sum64()

	h2 := fnv.New64()
	_, _ = h2.Write(key)
	b := h2.Sum64()
	if b == 0 {
		b = 0x9e3779b97f4a7c15
	}
	return a, b
}

// Add inserts key into the Bloom filter.
func (f *Filter) Add(key []byte) {
	h1, h2 := hashPair(key)
	for i := uint64(0); i < f.k; i++ {
		idx := (h1 + i*h2) % f.m
		f.bits[idx>>3] |= 1 << (idx & 7)
	}
	f.n++
}

// MayContain reports whether key might be in the set (false positives possible,
// false negatives impossible).
func (f *Filter) MayContain(key []byte) bool {
	if f.m == 0 {
		return false
	}
	h1, h2 := hashPair(key)
	for i := uint64(0); i < f.k; i++ {
		idx := (h1 + i*h2) % f.m
		if (f.bits[idx>>3] & (1 << (idx & 7))) == 0 {
			return false
		}
	}
	return true
}
