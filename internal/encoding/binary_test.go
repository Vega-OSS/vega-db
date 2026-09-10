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

func TestFixedWidthRoundtrip(t *testing.T) {
	t.Run("uint32", func(t *testing.T) {
		vals := []uint32{0, 1, 1024, math.MaxUint32 - 1, math.MaxUint32}
		buf := make([]byte, 4)
		for _, v := range vals {
			encoding.PutUint32(buf, v)
			got, err := encoding.Uint32(buf)
			if err != nil {
				t.Fatalf("Uint32(%d) error: %v", v, err)
			}
			if got != v {
				t.Errorf("got uint32 %d, want %d", got, v)
			}
		}
	})

	t.Run("uint64", func(t *testing.T) {
		vals := []uint64{0, 1, 1024, math.MaxUint64 - 1, math.MaxUint64}
		buf := make([]byte, 8)
		for _, v := range vals {
			encoding.PutUint64(buf, v)
			got, err := encoding.Uint64(buf)
			if err != nil {
				t.Fatalf("Uint64(%d) error: %v", v, err)
			}
			if got != v {
				t.Errorf("got uint64 %d, want %d", got, v)
			}
		}
	})

	t.Run("buffer too small", func(t *testing.T) {
		shortBuf := []byte{0x01, 0x02}
		if _, err := encoding.Uint32(shortBuf); err != encoding.ErrBufferTooSmall {
			t.Errorf("Uint32 short buffer expected ErrBufferTooSmall, got %v", err)
		}
		if _, err := encoding.Uint64(shortBuf); err != encoding.ErrBufferTooSmall {
			t.Errorf("Uint64 short buffer expected ErrBufferTooSmall, got %v", err)
		}
	})
}

func TestChecksum(t *testing.T) {
	data1 := []byte("hello vega key-value store")
	data2 := []byte("hello vega key-value store")
	data3 := []byte("hello vega key-value storE") // 1 character difference

	crc1 := encoding.Checksum(data1)
	crc2 := encoding.Checksum(data2)
	crc3 := encoding.Checksum(data3)

	if crc1 != crc2 {
		t.Errorf("determinism failed: CRC(%s) = %d != %d", data1, crc1, crc2)
	}

	if crc1 == crc3 {
		t.Errorf("sensitivity failed: CRC(%s) == CRC(%s) = %d", data1, data3, crc1)
	}

	if err := encoding.VerifyChecksum(data1, crc1); err != nil {
		t.Errorf("VerifyChecksum failed for valid data: %v", err)
	}

	if err := encoding.VerifyChecksum(data1, crc3); err != encoding.ErrChecksumMismatch {
		t.Errorf("VerifyChecksum expected ErrChecksumMismatch, got %v", err)
	}
}



