// Package sstable implements immutable Sorted String Table (SSTable) files
// with 4 KB CRC32-verified data blocks, a binary-searchable block index,
// and an embedded Bloom filter for fast negative lookups.
package sstable
