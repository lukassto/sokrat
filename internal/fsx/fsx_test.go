package fsx

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"testing"
)

func TestWriteFileReplacesAtomicallyAndKeepsMode(t *testing.T) {
	t.Parallel()
	p := filepath.Join(t.TempDir(), "f.tex")
	if err := os.WriteFile(p, []byte("old"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := (OS{}).WriteFile(p, []byte("new")); err != nil {
		t.Fatal(err)
	}
	b, _ := os.ReadFile(p)
	info, _ := os.Stat(p)
	if string(b) != "new" || info.Mode().Perm() != 0o600 {
		t.Fatalf("content=%q mode=%v", b, info.Mode())
	}
	entries, _ := os.ReadDir(filepath.Dir(p))
	if len(entries) != 1 {
		t.Fatalf("temp file left behind: %v", entries)
	}
}

func TestWalkVisitsRegularFilesInOrder(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	for _, n := range []string{"b", "a"} {
		if err := os.WriteFile(filepath.Join(dir, n), nil, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	var got []string
	_ = (OS{}).Walk(dir, func(p string) error { got = append(got, filepath.Base(p)); return nil })
	if len(got) != 2 || got[0] != "a" {
		t.Fatalf("got %v", got)
	}
}

func TestWriteFileCreatesNewFileWith0644(t *testing.T) {
	t.Parallel()
	p := filepath.Join(t.TempDir(), "new.tex")
	if err := (OS{}).WriteFile(p, []byte("x")); err != nil {
		t.Fatal(err)
	}
	info, err := os.Stat(p)
	if err != nil || info.Mode().Perm() != 0o644 {
		t.Fatalf("info=%v err=%v", info, err)
	}
}

func TestWriteFileIntoMissingDirectoryFailsWithoutLeftovers(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	if err := (OS{}).WriteFile(filepath.Join(dir, "missing", "f.tex"), []byte("x")); err == nil {
		t.Fatal("expected an error")
	}
	if entries, _ := os.ReadDir(dir); len(entries) != 0 {
		t.Fatalf("leftovers: %v", entries)
	}
}

func TestStatReportsSizeAndMissingFile(t *testing.T) {
	t.Parallel()
	p := filepath.Join(t.TempDir(), "f")
	if err := os.WriteFile(p, []byte("abc"), 0o644); err != nil {
		t.Fatal(err)
	}
	info, err := (OS{}).Stat(p)
	if err != nil || info.Size != 3 || info.ModTime.IsZero() {
		t.Fatalf("info=%+v err=%v", info, err)
	}
	if _, err := (OS{}).Stat(p + ".none"); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("got %v", err)
	}
}

func TestReadFileMissing(t *testing.T) {
	t.Parallel()
	if _, err := (OS{}).ReadFile(filepath.Join(t.TempDir(), "none")); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("got %v", err)
	}
}

func TestWalkSkipsDirectoriesAndPropagatesErrors(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	if err := os.MkdirAll(filepath.Join(dir, "sub"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "sub", "f"), nil, 0o644); err != nil {
		t.Fatal(err)
	}
	var n int
	if err := (OS{}).Walk(dir, func(string) error { n++; return nil }); err != nil || n != 1 {
		t.Fatalf("n=%d err=%v", n, err)
	}
	sentinel := errors.New("stop")
	if err := (OS{}).Walk(dir, func(string) error { return sentinel }); !errors.Is(err, sentinel) {
		t.Fatalf("got %v", err)
	}
	if err := (OS{}).Walk(filepath.Join(dir, "gone"), func(string) error { return nil }); err == nil {
		t.Fatal("walking a missing root must fail")
	}
}

func TestWriteFileFollowsSymlinkAndKeepsTheLink(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	target := filepath.Join(dir, "real.tex")
	link := filepath.Join(dir, "link.tex")
	if err := os.WriteFile(target, []byte("old"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink("real.tex", link); err != nil {
		t.Skip("symlinks are not available here")
	}
	if err := (OS{}).WriteFile(link, []byte("new")); err != nil {
		t.Fatal(err)
	}
	if fi, err := os.Lstat(link); err != nil || fi.Mode()&os.ModeSymlink == 0 {
		t.Fatalf("link was replaced by a regular file: %v %v", fi, err)
	}
	if b, _ := os.ReadFile(target); string(b) != "new" {
		t.Fatalf("target holds %q", b)
	}
}

func TestWriteFileRefusesReadOnlyTarget(t *testing.T) {
	t.Parallel()
	p := filepath.Join(t.TempDir(), "ro.tex")
	if err := os.WriteFile(p, []byte("keep"), 0o444); err != nil {
		t.Fatal(err)
	}
	if err := (OS{}).WriteFile(p, []byte("new")); !errors.Is(err, fs.ErrPermission) {
		t.Fatalf("want permission error, got %v", err)
	}
	if b, _ := os.ReadFile(p); string(b) != "keep" {
		t.Fatalf("read-only file changed: %q", b)
	}
}
