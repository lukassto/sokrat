package e2e

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const unsortedList = "\\begin{acronym}[EU]\\itemsep0pt\n" +
	"\t\\acro{zoll}[Zoll]{Zollverein}\n" +
	"\t\\acro{oepnv}[ÖPNV]{Öffentlicher Nahverkehr}\n" +
	"\t\\acro{eu}[EU]{European Union}\n" +
	"\t\\acro{aerzte}[Ärzte]{Ärzteverband}\n" +
	"\\end{acronym}\n"

const sortedList = "\\begin{acronym}[Ärzte]\\itemsep0pt\n" +
	"\t\\acro{aerzte}[Ärzte]{Ärzteverband}\n" +
	"\t\\acro{eu}[EU]{European Union}\n" +
	"\t\\acro{oepnv}[ÖPNV]{Öffentlicher Nahverkehr}\n" +
	"\t\\acro{zoll}[Zoll]{Zollverein}\n" +
	"\\end{acronym}\n"

// project writes files (slash paths) below a fresh temp dir and returns it.
func project(t *testing.T, files map[string]string) string {
	t.Helper()
	dir := t.TempDir()
	for name, content := range files {
		write(t, filepath.Join(dir, filepath.FromSlash(name)), content)
	}
	return dir
}

func write(t *testing.T, path, content string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

func read(t *testing.T, path string) string {
	t.Helper()
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

func mustContain(t *testing.T, what, got string, wants ...string) {
	t.Helper()
	for _, w := range wants {
		if !strings.Contains(got, w) {
			t.Errorf("%s: missing %q in %q", what, w, got)
		}
	}
}

func mustCode(t *testing.T, r result, want int) {
	t.Helper()
	if r.Code != want {
		t.Fatalf("exit code %d, want %d\nstdout: %s\nstderr: %s", r.Code, want, r.Stdout, r.Stderr)
	}
}
