package e2e

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestAddRefusesEntriesThatWouldCorruptTheList(t *testing.T) {
	t.Parallel()
	dir := project(t, map[string]string{"abbr.tex": sortedList})
	for _, args := range [][]string{
		{"p%", "P}", "a { b"},
		{"x", "X", "50% off"},
		{"", "E", "e"},
		{"k,2", "K", "k"},
	} {
		r := sokrat(t, dir, nil, append([]string{"add", "--file", "abbr.tex"}, args...)...)
		mustCode(t, r, 2)
		mustContain(t, "stderr", r.Stderr, "cannot add the entry")
	}
	if got := read(t, filepath.Join(dir, "abbr.tex")); got != sortedList {
		t.Fatalf("file changed:\n%s", got)
	}
	r := sokrat(t, dir, nil, "add", "--lang", "ru", "--file", "abbr.tex", "k,2", "K", "k")
	mustCode(t, r, 2)
	mustContain(t, "stderr", r.Stderr, "не удаётся добавить запись")
}

func TestSortKeepsTextOutsideTheListByteForByte(t *testing.T) {
	t.Parallel()
	src := "head\r\n\\begin{acronym}\n\t\\acro{b}{B}\n\t\\acro{a}{A}\n\\end{acronym}\r\ntail\r\n"
	dir := project(t, map[string]string{"abbr.tex": src})
	mustCode(t, sokrat(t, dir, nil, "sort", "abbr.tex"), 0)
	got := read(t, filepath.Join(dir, "abbr.tex"))
	if !strings.HasPrefix(got, "head\r\n") || !strings.HasSuffix(got, "\\end{acronym}\r\ntail\r\n") {
		t.Fatalf("text outside the list changed: %q", got)
	}
}

func TestSortFollowsSymlink(t *testing.T) {
	t.Parallel()
	dir := project(t, map[string]string{"real.tex": "\\begin{acronym}\n\t\\acro{b}{B}\n\t\\acro{a}{A}\n\\end{acronym}\n"})
	if err := os.Symlink("real.tex", filepath.Join(dir, "link.tex")); err != nil {
		t.Skip("symlinks are not available")
	}
	mustCode(t, sokrat(t, dir, nil, "sort", "link.tex"), 0)
	if fi, err := os.Lstat(filepath.Join(dir, "link.tex")); err != nil || fi.Mode()&os.ModeSymlink == 0 {
		t.Fatalf("link was replaced: %v %v", fi, err)
	}
	mustContain(t, "target", read(t, filepath.Join(dir, "real.tex")), "\\acro{a}{A}\n\t\\acro{b}{B}")
}

func TestCheckFindsMultiLineUsesAndSkipsVerb(t *testing.T) {
	t.Parallel()
	dir := project(t, map[string]string{
		"abbr.tex": "\\begin{acronym}\n\\acro{f}{Fee}\n\\acro{g}{Gee}\n\\end{acronym}\n",
		"main.tex": "\\ac{\nf} and \\ac{g}\n\\verb|\\ac{ghost}| \\\\ac{text}\n",
	})
	r := sokrat(t, dir, nil, "check")
	mustCode(t, r, 0)
	mustContain(t, "stdout", r.Stdout, "2 acronyms defined")
}

func TestConfigWithUnreadableDefinitionCommandIsRejected(t *testing.T) {
	t.Parallel()
	dir := project(t, map[string]string{
		"abbr.tex":     sortedList,
		".sokrat.toml": "[format]\ndefinition_command = \"newacronym\"\n",
	})
	mustCode(t, sokrat(t, dir, nil, "sort"), 2)
}

func TestEntryOnTheBeginLineIsAnError(t *testing.T) {
	t.Parallel()
	dir := project(t, map[string]string{"abbr.tex": "\\begin{acronym}\\acro{b}{B}\n\\acro{a}{A}\n\\end{acronym}\n"})
	r := sokrat(t, dir, nil, "sort", "abbr.tex")
	mustCode(t, r, 3)
	mustContain(t, "stderr", r.Stderr, "on the \\begin line")
}

func TestWatchRejectsNegativeDelay(t *testing.T) {
	t.Parallel()
	dir := project(t, map[string]string{"abbr.tex": sortedList})
	mustCode(t, sokrat(t, dir, nil, "watch", "--delay=-1s", "abbr.tex"), 2)
}
