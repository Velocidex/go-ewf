package parser

import (
	"bytes"
	"compress/zlib"
	"testing"

	ntfsparser "www.velocidex.com/golang/go-ntfs/parser"
)

func TestReadChunkDecompressesWhenReadAtReturnsEOFAndGuardsNegativeSize(t *testing.T) {
	want := []byte("forensic-ewf-last-chunk-payload")
	var zbuf bytes.Buffer
	zw := zlib.NewWriter(&zbuf)
	if _, err := zw.Write(want); err != nil {
		t.Fatal(err)
	}
	if err := zw.Close(); err != nil {
		t.Fatal(err)
	}
	compressed := zbuf.Bytes()

	lru, err := ntfsparser.NewLRU(4, nil, "test")
	if err != nil {
		t.Fatal(err)
	}
	ewf := &EWFFile{
		ChunkSize:      int64(len(want)),
		NumberOfChunks: 1,
		TotalImageSize: int64(len(want)),
		lru:            lru,
		Tables: []chunk{
			{
				reader:     bytes.NewReader(compressed),
				compressed: true,
				offset:     0,
				size:       int64(len(compressed) + 64),
			},
		},
	}

	got := make([]byte, len(want))
	n, err := ewf.ReadAt(got, 0)
	if err != nil {
		t.Fatalf("ReadAt unexpected error: %v", err)
	}
	if n != len(want) || !bytes.Equal(got, want) {
		t.Fatalf("ReadAt got n=%d %q, want n=%d %q", n, got, len(want), want)
	}

	// Negative chunk.size on a corrupt table must not panic in make([]byte, chunk.size).
	negLRU, err := ntfsparser.NewLRU(4, nil, "test-neg")
	if err != nil {
		t.Fatal(err)
	}
	neg := &EWFFile{
		ChunkSize:      int64(len(want)),
		NumberOfChunks: 1,
		TotalImageSize: int64(len(want)),
		lru:            negLRU,
		Tables: []chunk{
			{
				reader:     bytes.NewReader(compressed),
				compressed: true,
				offset:     0,
				size:       -1,
			},
		},
	}
	negBuf := make([]byte, len(want))
	if _, err := neg.ReadAt(negBuf, 0); err != nil {
		t.Fatalf("negative chunk size returned error: %v", err)
	}
}
