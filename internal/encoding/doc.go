// Package encoding provides binary serialization primitives and wire-format
// encoders/decoders for Vega storage components (WAL, SSTable blocks, vLog entries, manifest edits).
//
// Binary Formats Supported:
//
// 1. Variable-length Unsigned Integers (uvarint):
//    - Uses 7 bits per byte with continuation bit (LEB128).
//    - Encodes uint64 numbers in 1 to 10 bytes.
//    - Used for length prefixes in key-value entries to save disk space.
//
// 2. Fixed-width Big-Endian Integers (uint32, uint64):
//    - Stores 4-byte uint32 or 8-byte uint64 in big-endian byte order.
//    - Used for sequence numbers, block offsets, file offsets, and CRC32 checksums.
//    - Big-endian guarantees that byte-by-byte lexicographical ordering matches numerical ordering.
//
// 3. CRC32 Checksums:
//    - Calculated using IEEE polynomial (crc32.ChecksumIEEE).
//    - Appended to WAL log records, SSTable block footers, and vLog records for detecting disk corruption.
//
// 4. Length-Prefixed Key-Value Pair (EncodedEntry):
//    - Wire format: [key_len uvarint][val_len uvarint][key bytes][val bytes]
//    - Allows zero-allocation scanning and deterministic bounds validation.
package encoding
