package main

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"

	ocispec "github.com/opencontainers/image-spec/specs-go/v1"
	"oras.land/oras-go/v2/content"
	"oras.land/oras-go/v2/content/file"
)

func pushConfig(ctx context.Context, store *file.Store, cfg packageConfig) (ocispec.Descriptor, error) {
	payload, err := json.MarshalIndent(cfg, "", "  ")
	if err != nil {
		return ocispec.Descriptor{}, fmt.Errorf("marshal config: %w", err)
	}
	desc := content.NewDescriptorFromBytes(configMediaType, payload)
	if err := store.Push(ctx, desc, bytes.NewReader(payload)); err != nil {
		return ocispec.Descriptor{}, fmt.Errorf("push config blob: %w", err)
	}
	return desc, nil
}
