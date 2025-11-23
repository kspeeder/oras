package main

import (
	"context"
	"fmt"
	"io"
	"math"
	"os"
	"path/filepath"
	"strconv"

	"github.com/opencontainers/go-digest"
	ocispec "github.com/opencontainers/image-spec/specs-go/v1"
	"oras.land/oras-go/v2/content/file"
)

func addFiles(ctx context.Context, store *file.Store, paths []string, chunkSize int64, cfg *packageConfig) ([]ocispec.Descriptor, error) {
	var layers []ocispec.Descriptor
	for _, path := range paths {
		descs, entry, err := addFile(ctx, store, path, chunkSize)
		if err != nil {
			return nil, err
		}
		layers = append(layers, descs...)
		cfg.Files = append(cfg.Files, entry)
	}
	return layers, nil
}

func addFile(ctx context.Context, store *file.Store, path string, chunkSize int64) ([]ocispec.Descriptor, fileEntry, error) {
	info, err := os.Stat(path)
	if err != nil {
		return nil, fileEntry{}, fmt.Errorf("stat %q: %w", path, err)
	}
	if info.IsDir() {
		return nil, fileEntry{}, fmt.Errorf("%q is a directory; only files are supported", path)
	}
	entry := fileEntry{
		Name:      filepath.Base(path),
		Size:      info.Size(),
		ChunkSize: chunkSize,
		MediaType: chunkMediaType,
	}

	if info.Size() <= chunkSize {
		desc, err := store.Add(ctx, entry.Name, chunkMediaType, path)
		if err != nil {
			return nil, fileEntry{}, fmt.Errorf("add %q to store: %w", path, err)
		}
		desc.Annotations = addChunkAnnotations(desc.Annotations, entry.Name, 0, 1, entry.Size)
		entry.Chunks = []fileChunk{{
			Digest: desc.Digest.String(),
			Size:   desc.Size,
			Index:  0,
		}}
		entry.TotalChunk = 1
		return []ocispec.Descriptor{desc}, entry, nil
	}

	f, err := os.Open(path)
	if err != nil {
		return nil, fileEntry{}, fmt.Errorf("open %q: %w", path, err)
	}
	defer func() { _ = f.Close() }()

	var (
		offset     int64
		chunkIndex int
		layers     []ocispec.Descriptor
	)
	totalChunks := int((info.Size() + chunkSize - 1) / chunkSize)
	for offset < info.Size() {
		currentSize := int64(math.Min(float64(chunkSize), float64(info.Size()-offset)))
		chunkName := fmt.Sprintf("%s.part-%05d", entry.Name, chunkIndex)

		section := io.NewSectionReader(f, offset, currentSize)
		digester := digest.Canonical.Digester()
		if _, err := io.Copy(digester.Hash(), section); err != nil {
			return nil, fileEntry{}, fmt.Errorf("hash chunk %q: %w", chunkName, err)
		}
		desc := ocispec.Descriptor{
			MediaType: chunkMediaType,
			Digest:    digester.Digest(),
			Size:      currentSize,
		}
		desc.Annotations = addChunkAnnotations(desc.Annotations, entry.Name, chunkIndex, totalChunks, info.Size())

		reader := io.NewSectionReader(f, offset, currentSize)
		if err := store.Push(ctx, desc, reader); err != nil {
			return nil, fileEntry{}, fmt.Errorf("push chunk %q: %w", chunkName, err)
		}

		layers = append(layers, desc)
		entry.Chunks = append(entry.Chunks, fileChunk{
			Digest: desc.Digest.String(),
			Size:   desc.Size,
			Index:  chunkIndex,
		})

		offset += currentSize
		chunkIndex++
	}
	entry.TotalChunk = totalChunks
	return layers, entry, nil
}

func addChunkAnnotations(base map[string]string, filename string, index, total int, totalSize int64) map[string]string {
	if base == nil {
		base = map[string]string{}
	}
	if base[ocispec.AnnotationTitle] == "" {
		base[ocispec.AnnotationTitle] = fmt.Sprintf("%s.part-%05d", filename, index)
	}
	base["linkease.original"] = filename
	base["linkease.chunk.index"] = strconv.Itoa(index)
	base["linkease.chunk.total"] = strconv.Itoa(total)
	base["linkease.total.size"] = strconv.FormatInt(totalSize, 10)
	return base
}
