// Package fsx is the small file system seam of sokrat: reading, atomic
// writing and walking, behind an interface so that callers can be tested.
package fsx

import (
	"io/fs"
	"os"
	"path/filepath"
	"time"
)

// Info is the part of file metadata that change detection needs.
type Info struct {
	ModTime time.Time
	Size    int64
	IsDir   bool
}

// FS is what the rest of the program needs from a file system.
type FS interface {
	// ReadFile returns the content of a file.
	ReadFile(path string) ([]byte, error)
	// WriteFile replaces a file atomically and keeps its permission bits.
	WriteFile(path string, data []byte) error
	// MkdirAll creates a directory and its parents.
	MkdirAll(path string) error
	// Stat returns the modification time and size of a file.
	Stat(path string) (Info, error)
	// Walk calls fn for every regular file below root, in lexical order.
	Walk(root string, fn func(path string) error) error
}

// OS is the real file system.
type OS struct{}

// ReadFile implements FS.
//
//nolint:gosec // Reading the paths the user names is the purpose of this tool.
func (OS) ReadFile(path string) ([]byte, error) { return os.ReadFile(path) }

// WriteFile implements FS. The data goes to a temporary file in the same
// directory first, so an interrupted write never leaves a half file. A
// symlink is followed: the target is rewritten and the link stays. A file
// without write permission is refused, not replaced.
func (OS) WriteFile(path string, data []byte) error {
	if resolved, err := filepath.EvalSymlinks(path); err == nil {
		path = resolved
	}
	mode := fs.FileMode(0o644)
	info, statErr := os.Stat(path)
	if statErr == nil {
		if info.Mode().Perm()&0o200 == 0 {
			return &fs.PathError{Op: "write", Path: path, Err: fs.ErrPermission}
		}
		mode = info.Mode().Perm()
	}
	tmp, err := os.CreateTemp(filepath.Dir(path), ".sokrat-*")
	if err != nil {
		return err
	}
	name := tmp.Name()
	if _, err = tmp.Write(data); err == nil {
		err = tmp.Chmod(mode)
	}
	if cerr := tmp.Close(); err == nil {
		err = cerr
	}
	if err != nil {
		_ = os.Remove(name)
		return err
	}
	if statErr == nil {
		keepOwner(name, info)
	}
	return os.Rename(name, path)
}

// MkdirAll implements FS.
//
//nolint:gosec // Project directories are meant to be readable like the .tex files in them.
func (OS) MkdirAll(path string) error { return os.MkdirAll(path, 0o755) }

// Stat implements FS.
func (OS) Stat(path string) (Info, error) {
	fi, err := os.Stat(path)
	if err != nil {
		return Info{}, err
	}
	return Info{ModTime: fi.ModTime(), Size: fi.Size(), IsDir: fi.IsDir()}, nil
}

// Walk implements FS.
func (OS) Walk(root string, fn func(path string) error) error {
	return filepath.WalkDir(root, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.Type().IsRegular() {
			return fn(p)
		}
		return nil
	})
}
