package main

import (
	"oras.land/oras-go/v2/content/file"
)

func newFileStore() (*file.Store, error) {
	return file.New("")
}
