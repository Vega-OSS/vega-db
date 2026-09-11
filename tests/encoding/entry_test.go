package encoding_test

import (
	"bytes"
	"testing"

	"github.com/Vega-DB/vega/internal/encoding"
)

func TestEncodeDecodeEntry(t *testing.T) {
	tests := []struct {
		name  string
		key   []byte
		value []byte
	}{
		{"normal kv", []byte("user:1001"), []byte("Arjun")},
		{"empty value", []byte("tombstone_key"), []byte("")},
		{"empty key", []byte(""), []byte("value_only")},
		{"both empty", []byte(""), []byte("")},
		{"binary data", []byte{0x00, 0xFF, 0xFE, 0x12}, []byte{0xDE, 0xAD, 0xBE, 0xEF}},
		{"large value 64KB", []byte("large_key"), bytes.Repeat([]byte("V"), 64*1024)},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			encoded := encoding.EncodeEntry(tt.key, tt.value)

			expectedSize := encoding.EncodedEntrySize(len(tt.key), len(tt.value))
			if len(encoded) != expectedSize {
				t.Errorf("Encoded len = %d; want %d", len(encoded), expectedSize)
			}

			keyGot, valGot, nRead, err := encoding.DecodeEntry(encoded)
			if err != nil {
				t.Fatalf("DecodeEntry error: %v", err)
			}
			if nRead != len(encoded) {
				t.Errorf("bytesRead = %d; want %d", nRead, len(encoded))
			}
			if !bytes.Equal(keyGot, tt.key) {
				t.Errorf("key = %q; want %q", keyGot, tt.key)
			}
			if !bytes.Equal(valGot, tt.value) {
				t.Errorf("value len = %d; want %d", len(valGot), len(tt.value))
			}
		})
	}
}

func TestDecodeEntryTruncated(t *testing.T) {
	key := []byte("user:42")
	val := []byte("hello world")
	encoded := encoding.EncodeEntry(key, val)

	// Try decoding truncated slices of different lengths
	for i := 0; i < len(encoded)-1; i++ {
		_, _, _, err := encoding.DecodeEntry(encoded[:i])
		if err == nil {
			t.Errorf("expected error when decoding truncated buffer at len %d, got nil", i)
		}
	}
}
