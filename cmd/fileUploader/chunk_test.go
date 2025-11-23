package main

import (
	"bytes"
	"context"
	"os"
	"path/filepath"
	"strconv"
	"testing"

	"oras.land/oras-go/v2/content"
	"oras.land/oras-go/v2/content/file"
)

func TestAddFile_SingleChunk(t *testing.T) {
	ctx := context.Background()
	store := newTestStore(t)
	data := []byte("hello world")
	path := writeTempFile(t, data)

	descs, entry, err := addFile(ctx, store, path, int64(len(data)+10))
	if err != nil {
		t.Fatalf("addFile returned error: %v", err)
	}
	if len(descs) != 1 {
		t.Fatalf("expected 1 descriptor, got %d", len(descs))
	}
	if entry.TotalChunk != 1 || len(entry.Chunks) != 1 {
		t.Fatalf("expected single chunk metadata, got total=%d len=%d", entry.TotalChunk, len(entry.Chunks))
	}
	if descs[0].MediaType != chunkMediaType {
		t.Fatalf("unexpected media type: %s", descs[0].MediaType)
	}
	contentBytes, err := content.FetchAll(ctx, store, descs[0])
	if err != nil {
		t.Fatalf("fetch chunk content: %v", err)
	}
	if !bytes.Equal(contentBytes, data) {
		t.Fatalf("chunk data mismatch")
	}
}

func TestAddFile_MultiChunk(t *testing.T) {
	ctx := context.Background()
	store := newTestStore(t)
	chunkSize := int64(64)
	totalSize := int64(170)
	data := make([]byte, totalSize)
	for i := range data {
		data[i] = byte(i % 251)
	}
	path := writeTempFile(t, data)

	descs, entry, err := addFile(ctx, store, path, chunkSize)
	if err != nil {
		t.Fatalf("addFile returned error: %v", err)
	}
	wantChunks := int((totalSize + chunkSize - 1) / chunkSize)
	if len(descs) != wantChunks {
		t.Fatalf("expected %d descriptors, got %d", wantChunks, len(descs))
	}
	if entry.TotalChunk != wantChunks || len(entry.Chunks) != wantChunks {
		t.Fatalf("expected %d chunk metadata entries, got total=%d len=%d", wantChunks, entry.TotalChunk, len(entry.Chunks))
	}

	var offset int64
	for i, desc := range descs {
		if desc.MediaType != chunkMediaType {
			t.Fatalf("chunk %d unexpected media type: %s", i, desc.MediaType)
		}
		if got := desc.Annotations["linkease.chunk.index"]; got != strconv.Itoa(i) {
			t.Fatalf("chunk %d annotation index = %s, want %d", i, got, i)
		}
		contentBytes, err := content.FetchAll(ctx, store, desc)
		if err != nil {
			t.Fatalf("fetch chunk %d: %v", i, err)
		}
		want := data[offset : offset+desc.Size]
		if !bytes.Equal(contentBytes, want) {
			t.Fatalf("chunk %d data mismatch", i)
		}
		offset += desc.Size
	}
}

func TestAddFilesAggregates(t *testing.T) {
	ctx := context.Background()
	store := newTestStore(t)
	cfg := packageConfig{}
	file1 := writeTempFile(t, []byte("abc"))
	file2 := writeTempFile(t, bytes.Repeat([]byte("z"), 5))

	descs, err := addFiles(ctx, store, []string{file1, file2}, 10, &cfg)
	if err != nil {
		t.Fatalf("addFiles error: %v", err)
	}
	if len(descs) != 2 {
		t.Fatalf("expected 2 descriptors, got %d", len(descs))
	}
	if len(cfg.Files) != 2 {
		t.Fatalf("expected 2 file entries, got %d", len(cfg.Files))
	}
	if cfg.Files[0].Name != filepath.Base(file1) || cfg.Files[1].Name != filepath.Base(file2) {
		t.Fatalf("file entries names mismatch: %#v", cfg.Files)
	}
}

func TestAddChunkAnnotations(t *testing.T) {
	ann := addChunkAnnotations(nil, "foo.txt", 2, 3, 100)
	if ann["linkease.chunk.index"] != "2" || ann["linkease.chunk.total"] != "3" {
		t.Fatalf("chunk index annotations incorrect: %+v", ann)
	}
	if ann["linkease.total.size"] != "100" {
		t.Fatalf("total size annotation incorrect: %+v", ann)
	}
	if ann["linkease.original"] != "foo.txt" {
		t.Fatalf("original name annotation incorrect: %+v", ann)
	}
	if ann["org.opencontainers.image.title"] == "" {
		t.Fatalf("expected title annotation to be set")
	}
}

func newTestStore(t *testing.T) *file.Store {
	t.Helper()
	store, err := file.New(t.TempDir())
	if err != nil {
		t.Fatalf("create file store: %v", err)
	}
	return store
}

func writeTempFile(t *testing.T, data []byte) string {
	t.Helper()
	f, err := os.CreateTemp("", "chunk-test-*")
	if err != nil {
		t.Fatalf("create temp file: %v", err)
	}
	if _, err := f.Write(data); err != nil {
		f.Close()
		t.Fatalf("write temp file: %v", err)
	}
	if err := f.Close(); err != nil {
		t.Fatalf("close temp file: %v", err)
	}
	return f.Name()
}
