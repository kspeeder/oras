# File Uploader Design (LinkEase to GHCR)

This document explains how `cmd/fileUploader` packages one or more local files into a custom OCI artifact and pushes it to GHCR using `oras-go`.

## Goals
- Store arbitrary files (including single files >5 GB) in GHCR as OCI artifacts.
- Split large files into ~200 MB layers to avoid oversized blobs.
- Keep a small custom config/layer metadata so Docker pulls fail with a friendly message, signaling that this is not a Docker image.

## Artifact layout
- **Artifact type:** `application/vnd.linkease.file-package.v1` (set on manifest).
- **Config media type:** `application/vnd.linkease.file-package.config.v1+json`.
- **Layer media type:** `application/vnd.linkease.file-package.chunk.v1+octet-stream`.
- **Manifest annotations:** include `org.opencontainers.image.description` and `linkease.format.version` with a friendly incompatibility message.
- **Config annotations:** `linkease.message` repeats the friendly message to make `docker pull` error text obvious.

### Config payload (`packageConfig`)
```json
{
  "version": "1.0.0",
  "artifactType": "application/vnd.linkease.file-package.v1",
  "createdAt": "RFC3339 timestamp",
  "chunkSize": 209715200,
  "friendlyMessage": "This artifact stores LinkEase files and is not a Docker image. Use the LinkEase uploader to pull it instead of docker pull.",
  "files": [
    {
      "name": "my.iso",
      "size": 1234567890,
      "chunkSize": 209715200,
      "mediaType": "application/vnd.linkease.file-package.chunk.v1+octet-stream",
      "totalChunk": 7,
      "chunks": [
        { "digest": "sha256:...", "size": 209715200, "index": 0 },
        ...
      ]
    }
  ]
}
```

### Layer annotations
Each chunk layer carries:
- `org.opencontainers.image.title`: `${filename}.part-00000`
- `linkease.original`: original file name
+- `linkease.chunk.index` / `linkease.chunk.total`: chunk numbering
|- `linkease.total.size`: full file size

This keeps reconstruction information in the manifest graph without a separate index file.

## Flow
1. Parse CLI flags:
   - `-ref`: required destination (`ghcr.io/<owner>/<repo>:<tag>`).
   - `-chunk-size-mb`: max chunk size (default 200 MB).
   - `-username` / `-password`: fall back to `GHCR_USERNAME`/`GHCR_PASSWORD` or `GITHUB_ACTOR`/`GITHUB_TOKEN`.
   - Remaining args are file paths.
2. Build a temporary `file.Store` for blobs and a memory store for the manifest.
3. For each file:
   - If size ≤ chunk size: add as single layer with chunk annotations.
   - If larger: stream into temporary chunk files (~chunk size), add each chunk as a layer, record digests/sizes in `fileEntry`.
4. Assemble `packageConfig` and push it as a config blob (`configMediaType`).
5. Pack an OCI v1.1 manifest with `oras.PackManifest`, artifact type set, config + layers attached.
6. Copy graph to GHCR via `oras.Copy` with the provided credentials. Friendly progress messages are printed for blobs and manifest.

## Friendly Docker failure behavior
- Using a non-Docker config media type and artifact type prevents Docker from treating the artifact as an image.
- Manifest/config annotations carry a clear message so `docker pull` surfaces the incompatibility instead of a silent failure.

## Usage example
```bash
go run ./cmd/fileUploader \
  -ref ghcr.io/OWNER/REPO:example \
  -username "$GITHUB_ACTOR" \
  -password "$GITHUB_TOKEN" \
  /path/to/small.bin /path/to/huge.iso
```

## Notes and limits
- Only file inputs are supported (directories must be pre-packaged).
- Chunk data is streamed directly from the source file using offset/length reads—no temp files are created—so disk overhead stays minimal.
- Concurrency is fixed at 4 for pushes; adjust in code if registry limits differ.

## Module layout (for readability & testing)
- `main.go`: Entry point; wires option parsing and upload execution.
- `options.go`: CLI flag parsing and option validation.
- `types.go`: Constants and shared data structures (file metadata, config schema, options).
- `util.go`: Small helpers (env defaults).
- `auth.go`: Registry auth client builder.
- `store.go`: File store initialization.
- `config.go`: Build and push manifest config blob.
- `chunk.go`: File chunking, annotations, and adding blobs to the store (streaming reads, no temp files).
- `uploader.go`: Orchestrates packing manifest, pushing to GHCR, and progress callbacks; supports `-plain-http` for non-TLS registries.
- `logging.go`: Push/log hooks for copy progress.
