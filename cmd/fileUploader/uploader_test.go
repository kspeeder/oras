package main

import (
	"context"
	"encoding/json"
	"fmt"
	"net"
	"os"
	"path/filepath"
	"testing"
	"time"

	ocispec "github.com/opencontainers/image-spec/specs-go/v1"
	"oras.land/oras-go/v2/content"
	"oras.land/oras-go/v2/registry"
	"oras.land/oras-go/v2/registry/remote"
)

var testRegistryHost = getenvDefault("UPLOADER_TEST_REGISTRY", "192.168.30.244:5000")

func TestUploadIntegrationPlainHTTP(t *testing.T) {
	if err := ensureRegistryAvailable(testRegistryHost); err != nil {
		t.Skipf("skip integration: registry %s not reachable: %v", testRegistryHost, err)
	}

	ctx := context.Background()
	tmpFile := writeTempFileIntegration(t, []byte("integration upload data"))

	ref := fmt.Sprintf("%s/linkease/uploader-test:%d", testRegistryHost, time.Now().UnixNano())
	opts := uploaderOptions{
		Reference: ref,
		ChunkSize: defaultChunkSizeMB * 1024 * 1024,
		Files:     []string{tmpFile},
		PlainHTTP: true,
	}

	if err := upload(ctx, opts); err != nil {
		t.Fatalf("upload returned error: %v", err)
	}

	parsed, err := registry.ParseReference(ref)
	if err != nil {
		t.Fatalf("parse reference: %v", err)
	}
	repo, err := remote.NewRepository(fmt.Sprintf("%s/%s", parsed.Registry, parsed.Repository))
	if err != nil {
		t.Fatalf("new repository: %v", err)
	}
	repo.PlainHTTP = true

	desc, err := repo.Resolve(ctx, parsed.Reference)
	if err != nil {
		t.Fatalf("resolve manifest: %v", err)
	}
	manifestBytes, err := content.FetchAll(ctx, repo, desc)
	if err != nil {
		t.Fatalf("fetch manifest: %v", err)
	}
	var manifest ocispec.Manifest
	if err := json.Unmarshal(manifestBytes, &manifest); err != nil {
		t.Fatalf("unmarshal manifest: %v", err)
	}
	if manifest.ArtifactType != artifactType {
		t.Fatalf("artifact type mismatch: got %s", manifest.ArtifactType)
	}
	if len(manifest.Layers) != 1 {
		t.Fatalf("expected 1 layer, got %d", len(manifest.Layers))
	}

	layer := manifest.Layers[0]
	layerData, err := content.FetchAll(ctx, repo, layer)
	if err != nil {
		t.Fatalf("fetch layer: %v", err)
	}
	original, err := os.ReadFile(tmpFile)
	if err != nil {
		t.Fatalf("read original file: %v", err)
	}
	if string(layerData) != string(original) {
		t.Fatalf("layer data mismatch")
	}
}

func ensureRegistryAvailable(addr string) error {
	dialer := &net.Dialer{Timeout: 2 * time.Second}
	_, err := dialer.Dial("tcp", addr)
	return err
}

func writeTempFileIntegration(t *testing.T, data []byte) string {
	t.Helper()
	f, err := os.CreateTemp("", "uploader-test-*")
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
	return filepath.Clean(f.Name())
}
