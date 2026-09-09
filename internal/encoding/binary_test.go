package encoding_test

import (
	"math"
	"testing"

	"github.com/Vega-DB/vega/internal/encoding"
)

func TestPutUvarint(t *testing.T) {
	tests := []struct {
		name         string
		val          uint64
		expectedLen  int
	}{
		{"zero", 0, 1},
		{"one byte max", 127, 1},
		{"two byte min", 128, 2},
		{"two byte max", 16383, 2},
		{"three byte min", 16384, 3},
		{"max uint32", math.MaxUint32, 5},
		{"max uint64", math.MaxUint64, 10},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			buf := make([]byte, 10)
			n := encoding.PutUvarint(buf, tt.val)
			if n != tt.expectedLen {
				t.Errorf("PutUvarint(%d) length = %d; want %d", tt.val, n, tt.expectedLen)
			}
			calculatedSize := encoding.UvarintSize(tt.val)
			if calculatedSize != tt.expectedLen {
				t.Errorf("UvarintSize(%d) = %d; want %d", tt.val, calculatedSize, tt.expectedLen)
			}
		})
	}
}

func TestUvarintRoundtrip(t *testing.T) {
	values := []uint64{
		0, 1, 127, 128, 255, 256, 16383, 16384,
		math.MaxUint32, math.MaxUint64 - 1, math.MaxUint64,
	}

	for _, val := range values {
		buf := make([]byte, 10)
		nWritten := encoding.PutUvarint(buf, val)
		decodedVal, nRead, err := encoding.Uvarint(buf[:nWritten])
		if err != nil {
			t.Fatalf("Uvarint decoding error for %d: %v", val, err)
		}
		if nWritten != nRead {
			t.Errorf("written len %d != read len %d for %d", nWritten, nRead, val)
		}
		if val != decodedVal {
			t.Errorf("decoded val %d != original val %d", decodedVal, val)
		}
	}
}

func TestUvarintErrors(t *testing.T) {
	t.Run("empty buffer", func(t *testing.T) {
		_, _, err := encoding.Uvarint([]byte{})
		if err != encoding.ErrBufferTooSmall {
			t.Errorf("expected ErrBufferTooSmall, got %v", err)
		}
	})

	t.Run("truncated varint", func(t *testing.T) {
		buf := make([]byte, 10)
		_ = encoding.PutUvarint(buf, math.MaxUint64) // requires 10 bytes
		_, _, err := encoding.Uvarint(buf[:3])       // truncate to 3 bytes
		if err != encoding.ErrBufferTooSmall {
			t.Errorf("expected ErrBufferTooSmall, got %v", err)
		}
	})

	t.Run("overflow varint", func(t *testing.T) {
		overflowBuf := []byte{0x80, 0x80, 0x80, 0x80, 0x80, 0x80, 0x80, 0x80, 0x80, 0x80, 0x01} // 11 bytes all continuation bits set
		_, _, err := encoding.Uvarint(overflowBuf)
		if err != encoding.ErrVarintOverflow {
			t.Errorf("expected ErrVarintOverflow, got %v", err)
		}
	})
}

