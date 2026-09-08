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
