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
