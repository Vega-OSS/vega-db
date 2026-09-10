package encoding

// EncodedEntrySize returns the byte size required to encode an entry with keyLen and valueLen.
func EncodedEntrySize(keyLen, valueLen int) int {
	return UvarintSize(uint64(keyLen)) + UvarintSize(uint64(valueLen)) + keyLen + valueLen
}

// EncodeEntry serializes a key and value into a length-prefixed byte slice.
// Wire format: [key_len uvarint][val_len uvarint][key bytes][val bytes]
func EncodeEntry(key, value []byte) []byte {
	size := EncodedEntrySize(len(key), len(value))
	buf := make([]byte, size)
	n := EncodeEntryTo(buf, key, value)
	return buf[:n]
}

// EncodeEntryTo serializes a key and value into the provided destination buffer.
// It returns the number of bytes written. Panics if dst buffer is too small.
func EncodeEntryTo(dst, key, value []byte) int {
	offset := 0
	offset += PutUvarint(dst[offset:], uint64(len(key)))
	offset += PutUvarint(dst[offset:], uint64(len(value)))
	copy(dst[offset:], key)
	offset += len(key)
	copy(dst[offset:], value)
	offset += len(value)
	return offset
}

// DecodeEntry deserializes a key and value from data.
// It returns key, value, number of bytes consumed, and any error encountered.
func DecodeEntry(data []byte) (key []byte, value []byte, bytesRead int, err error) {
	if len(data) == 0 {
		return nil, nil, 0, ErrBufferTooSmall
	}

	offset := 0
	keyLen, n, err := Uvarint(data[offset:])
	if err != nil {
		return nil, nil, 0, err
	}
	offset += n

	valLen, n, err := Uvarint(data[offset:])
	if err != nil {
		return nil, nil, 0, err
	}
	offset += n

	totalLen := offset + int(keyLen) + int(valLen)
	if len(data) < totalLen {
		return nil, nil, 0, ErrBufferTooSmall
	}

	key = data[offset : offset+int(keyLen)]
	offset += int(keyLen)

	value = data[offset : offset+int(valLen)]
	offset += int(valLen)

	return key, value, offset, nil
}
