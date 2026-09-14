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

// splitmix64 mixes a 64-bit value to ensure independent bit avalanche.
func splitmix64(x uint64) uint64 {
	x += 0x9e3779b97f4a7c15
	x = (x ^ (x >> 30)) * 0xbf58476d1ce4e5b9
	x = (x ^ (x >> 27)) * 0x94d049bb133111eb
	return x ^ (x >> 31)
}

// hashPair computes two independent 64-bit hashes for double hashing.
func hashPair(key []byte) (uint64, uint64) {
	h1 := fnv.New64a()
	_, _ = h1.Write(key)
	a := h1.Sum64()
	b := splitmix64(a ^ 0x517cc1b727220a95)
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

// Len returns the number of keys added to the filter.
func (f *Filter) Len() uint64 {
	return f.n
}

// BitCount returns the total number of bits in the filter.
func (f *Filter) BitCount() uint64 {
	return f.m
}

// HashCount returns the number of hash probes per key.
func (f *Filter) HashCount() uint64 {
	return f.k
}

// EstimatedFPR returns the estimated false-positive rate given the current item count.
func (f *Filter) EstimatedFPR() float64 {
	if f.m == 0 {
		return 1.0
	}
	exp := -float64(f.k*f.n) / float64(f.m)
	return math.Pow(1.0-math.Exp(exp), float64(f.k))
}

// Reset clears all bits and resets the inserted item count.
func (f *Filter) Reset() {
	for i := range f.bits {
		f.bits[i] = 0
	}
	f.n = 0
}

// MarshalBinary encodes the filter into a portable byte slice:
// [m:8][k:8][n:8][bits...]
func (f *Filter) MarshalBinary() ([]byte, error) {
	buf := make([]byte, 24+len(f.bits))
	binary.BigEndian.PutUint64(buf[0:8], f.m)
	binary.BigEndian.PutUint64(buf[8:16], f.k)
	binary.BigEndian.PutUint64(buf[16:24], f.n)
	copy(buf[24:], f.bits)
	return buf, nil
}

// UnmarshalBinary decodes a filter from bytes produced by MarshalBinary.
func UnmarshalBinary(data []byte) (*Filter, error) {
	if len(data) < 24 {
		return nil, ErrInvalidFilterData
	}
	m := binary.BigEndian.Uint64(data[0:8])
	k := binary.BigEndian.Uint64(data[8:16])
	n := binary.BigEndian.Uint64(data[16:24])
	if m == 0 || k == 0 || m%8 != 0 {
		return nil, ErrInvalidFilterData
	}
	expectedBytes := int(m / 8)
	if len(data) != 24+expectedBytes {
		return nil, ErrInvalidFilterData
	}
	bits := make([]byte, expectedBytes)
	copy(bits, data[24:])
	return &Filter{
		bits: bits,
		m:    m,
		k:    k,
		n:    n,
	}, nil
}
