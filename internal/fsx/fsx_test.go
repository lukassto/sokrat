package fsx

import (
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
