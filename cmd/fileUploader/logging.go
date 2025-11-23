package main

import (
	"context"
	"fmt"

	ocispec "github.com/opencontainers/image-spec/specs-go/v1"
)

func logPush(ctx context.Context, desc ocispec.Descriptor) error {
	if desc.MediaType == ocispec.MediaTypeImageManifest {
		fmt.Printf("Preparing manifest %s\n", desc.Digest)
		return nil
	}
	fmt.Printf("Uploading %s (%d bytes)\n", desc.Digest, desc.Size)
	return nil
}

func logPushed(ctx context.Context, desc ocispec.Descriptor) error {
	if desc.MediaType == ocispec.MediaTypeImageManifest {
		fmt.Printf("Uploaded manifest %s\n", desc.Digest)
		return nil
	}
	fmt.Printf("Uploaded %s\n", desc.Digest)
	return nil
}
