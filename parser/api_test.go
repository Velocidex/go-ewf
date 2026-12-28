package parser

import (
	"bytes"
	"encoding/binary"
	"testing"

	"www.velocidex.com/golang/go-ntfs/parser"
)

func TestReadAtHandlesShortUncompressedChunkAndZeroChunkSize(t *testing.T) {
	cache, err := parser.NewLRU(4, nil, "test")
	if err != nil {
		t.Fatal(err)
	}

	// Zero ChunkSize must not divide by zero.
	zero := &EWFFile{ChunkSize: 0, TotalImageSize: 16, lru: cache}
	if n, err := zero.ReadAt(make([]byte, 8), 0); err != nil || n != 0 {
		t.Fatalf("expected (0, nil) for ChunkSize=0, got (%d, %v)", n, err)
	}

	// Uncompressed chunk shorter than ChunkSize must not panic in ReadAt.
	short := &EWFFile{
		ChunkSize:      16,
		TotalImageSize: 16,
		lru:            cache,
		Tables: []chunk{{
			reader:     bytes.NewReader([]byte("abcd")),
			compressed: false,
			offset:     0,
			size:       16,
		}},
	}
	buf := make([]byte, 16)
	n, err := short.ReadAt(buf, 0)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if string(buf[:n]) != "abcd" {
		t.Fatalf("expected %q, got %q", "abcd", string(buf[:n]))
	}
}

func TestParseTableUpdatesFirstChunkSize(t *testing.T) {
	// Section descriptor (76 bytes) + table header (24 bytes) + 2 entries (8 bytes).
	raw := make([]byte, 76+24+12)
	binary.LittleEndian.PutUint32(raw[76:80], 2)   // Number_of_entries = 2
	binary.LittleEndian.PutUint64(raw[84:92], 100) // Base_offset = 100
	binary.LittleEndian.PutUint32(raw[100:104], 0x80000010)
	binary.LittleEndian.PutUint32(raw[104:108], 0x80000030)

	prof := NewEWFProfile()
	desc := prof.EWF_section_descriptor_v1(bytes.NewReader(raw), 0)
	ewf := &EWFFile{ChunkSize: 32768}
	if err := parseTable(ewf, desc); err != nil {
		t.Fatalf("parseTable failed: %v", err)
	}
	if len(ewf.Tables) != 2 {
		t.Fatalf("expected 2 chunks, got %d", len(ewf.Tables))
	}
	if ewf.Tables[0].size != 0x20 {
		t.Fatalf("expected first chunk size 0x20, got %#x", ewf.Tables[0].size)
	}
}
