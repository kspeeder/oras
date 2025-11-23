package main

import (
	"time"
)

const (
	defaultChunkSizeMB     = 200
	artifactType           = "application/vnd.linkease.file-package.v1"
	configMediaType        = "application/vnd.linkease.file-package.config.v1+json"
	chunkMediaType         = "application/vnd.linkease.file-package.chunk.v1+octet-stream"
	defaultFriendlyMessage = "This artifact stores LinkEase files and is not a Docker image. Use the LinkEase uploader to pull it instead of docker pull."
)

type fileChunk struct {
	Digest string `json:"digest"`
	Size   int64  `json:"size"`
	Index  int    `json:"index"`
}

type fileEntry struct {
	Name       string      `json:"name"`
	Size       int64       `json:"size"`
	ChunkSize  int64       `json:"chunkSize"`
	Chunks     []fileChunk `json:"chunks"`
	MediaType  string      `json:"mediaType"`
	TotalChunk int         `json:"totalChunk"`
}

type packageConfig struct {
	Version         string      `json:"version"`
	ArtifactType    string      `json:"artifactType"`
	CreatedAt       time.Time   `json:"createdAt"`
	ChunkSize       int64       `json:"chunkSize"`
	FriendlyMessage string      `json:"friendlyMessage"`
	Files           []fileEntry `json:"files"`
}

type uploaderOptions struct {
	Reference string
	Username  string
	Password  string
	ChunkSize int64
	Files     []string
	PlainHTTP bool
}
