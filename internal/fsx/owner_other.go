//go:build !unix

package fsx

import "io/fs"

// keepOwner is a no-op where file ownership is not a Unix concept.
func keepOwner(string, fs.FileInfo) {}
