package main

import (
	"context"
	"fmt"
	"os"
)

func main() {
	ctx := context.Background()
	opts, err := parseOptions()
	if err != nil {
		fmt.Fprintf(os.Stderr, "invalid options: %v\n", err)
		os.Exit(1)
	}
	if err := upload(ctx, opts); err != nil {
		fmt.Fprintf(os.Stderr, "upload failed: %v\n", err)
		os.Exit(1)
	}
}
