package main

import (
	"errors"
	"flag"
)

func parseOptions() (uploaderOptions, error) {
	var opts uploaderOptions
	flag.StringVar(&opts.Reference, "ref", "", "destination reference, e.g. ghcr.io/owner/repo:tag")
	flag.StringVar(&opts.Username, "username", getenvDefault("GHCR_USERNAME", getenvDefault("GITHUB_ACTOR", "")), "registry username (defaults to GHCR_USERNAME or GITHUB_ACTOR)")
	flag.StringVar(&opts.Password, "password", getenvDefault("GHCR_PASSWORD", getenvDefault("GITHUB_TOKEN", "")), "registry password or token (defaults to GHCR_PASSWORD or GITHUB_TOKEN)")
	chunkSize := flag.Int64("chunk-size-mb", defaultChunkSizeMB, "max chunk size in MB for each layer")
	flag.BoolVar(&opts.PlainHTTP, "plain-http", false, "use plain HTTP when connecting to the registry")
	flag.Parse()

	opts.Files = flag.Args()
	opts.ChunkSize = *chunkSize * 1024 * 1024

	if opts.Reference == "" {
		return opts, errors.New("destination reference is required")
	}
	if opts.ChunkSize <= 0 {
		return opts, errors.New("chunk size must be positive")
	}
	if len(opts.Files) == 0 {
		return opts, errors.New("at least one file path is required")
	}
	return opts, nil
}
