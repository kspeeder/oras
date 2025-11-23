package main

import (
	"context"
	"errors"
	"fmt"
	"time"

	"oras.land/oras-go/v2"
	"oras.land/oras-go/v2/content/memory"
	"oras.land/oras-go/v2/registry"
	"oras.land/oras-go/v2/registry/remote"
	"oras.land/oras/internal/contentutil"
)

func upload(ctx context.Context, opts uploaderOptions) error {
	ref, err := registry.ParseReference(opts.Reference)
	if err != nil {
		return fmt.Errorf("parse reference: %w", err)
	}
	if ref.Reference == "" {
		return fmt.Errorf("reference %q must include a tag or digest", opts.Reference)
	}

	repo, err := remote.NewRepository(fmt.Sprintf("%s/%s", ref.Registry, ref.Repository))
	if err != nil {
		return fmt.Errorf("create repository: %w", err)
	}
	repo.Client = authClient(opts.Username, opts.Password)
	repo.PlainHTTP = opts.PlainHTTP

	store, err := newFileStore()
	if err != nil {
		return fmt.Errorf("init file store: %w", err)
	}
	defer func() { _ = store.Close() }()

	pkgCfg := packageConfig{
		Version:         "1.0.0",
		ArtifactType:    artifactType,
		CreatedAt:       time.Now().UTC(),
		ChunkSize:       opts.ChunkSize,
		FriendlyMessage: defaultFriendlyMessage,
	}

	layers, err := addFiles(ctx, store, opts.Files, opts.ChunkSize, &pkgCfg)
	if err != nil {
		return err
	}
	if len(layers) == 0 {
		return errors.New("no layers prepared for push")
	}

	configDesc, err := pushConfig(ctx, store, pkgCfg)
	if err != nil {
		return err
	}

	packOpts := oras.PackManifestOptions{
		ConfigDescriptor: &configDesc,
		ConfigAnnotations: map[string]string{
			"linkease.message": defaultFriendlyMessage,
		},
		ManifestAnnotations: map[string]string{
			"org.opencontainers.image.description": defaultFriendlyMessage,
			"linkease.format.version":              pkgCfg.Version,
		},
		Layers: layers,
	}

	mem := memory.New()
	root, err := oras.PackManifest(ctx, mem, oras.PackManifestVersion1_1, artifactType, packOpts)
	if err != nil {
		return fmt.Errorf("pack manifest: %w", err)
	}
	if err := mem.Tag(ctx, root, root.Digest.String()); err != nil {
		return fmt.Errorf("tag manifest in memory: %w", err)
	}

	union := contentutil.MultiReadOnlyTarget(mem, store)
	copyOpts := oras.DefaultCopyOptions
	copyOpts.Concurrency = 4
	copyOpts.PreCopy = logPush
	copyOpts.PostCopy = logPushed

	if _, err := oras.Copy(ctx, union, root.Digest.String(), repo, ref.Reference, copyOpts); err != nil {
		return fmt.Errorf("push to %s: %w", opts.Reference, err)
	}

	fmt.Printf("Pushed %s\n", opts.Reference)
	fmt.Printf("Digest: %s\n", root.Digest.String())
	fmt.Printf("Layers: %d, Files: %d\n", len(layers), len(pkgCfg.Files))
	return nil
}
