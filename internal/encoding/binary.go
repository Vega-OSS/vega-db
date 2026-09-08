package encoding

import (
	"encoding/binary"
)

// PutUvarint encodes a uint64 into buf using variable-length encoding (varint)
// and returns the number of bytes written.
// If the buffer is too small, PutUvarint panics.
func PutUvarint(buf []byte, v uint64) int {
	return binary.PutUvarint(buf, v)
}

// UvarintSize returns the number of bytes needed to encode v as a uvarint.
func UvarintSize(v uint64) int {
	i := 0
	for v >= 0x80 {
		v >>= 7
		i++
	}
	return i + 1
}
