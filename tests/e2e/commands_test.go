package e2e

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestSortWritesOnceAndIsIdempotent(t *testing.T) {
	t.Parallel()
	dir := project(t, map[string]string{"abbr.tex": unsortedList})
	r := sokrat(t, dir, nil, "sort")
	mustCode(t, r, 0)
	mustContain(t, "stdout", r.Stdout, "abbr.tex: sorted 4 entries")
	if got := read(t, filepath.Join(dir, "abbr.tex")); got != sortedList {
		t.Fatalf("file after sort:\n%s", got)
	}
	r = sokrat(t, dir, nil, "sort")
	mustCode(t, r, 0)
	mustContain(t, "stdout", r.Stdout, "already sorted (4 entries)")
	if got := read(t, filepath.Join(dir, "abbr.tex")); got != sortedList {
		t.Fatalf("second sort changed the file:\n%s", got)
	}
}

func TestSortCheckAndDiffDoNotWrite(t *testing.T) {
	t.Parallel()
	dir := project(t, map[string]string{"abbr.tex": unsortedList})
	r := sokrat(t, dir, nil, "sort", "--check")
	mustCode(t, r, 1)
	mustContain(t, "stdout", r.Stdout, "abbr.tex: not sorted")
	r = sokrat(t, dir, nil, "sort", "--diff")
	mustCode(t, r, 1)
	mustContain(t, "diff", r.Stdout, "--- abbr.tex", "+++ abbr.tex", "+\t\\acro{zoll}")
	if got := read(t, filepath.Join(dir, "abbr.tex")); got != unsortedList {
		t.Fatalf("file was modified:\n%s", got)
	}
	write(t, filepath.Join(dir, "abbr.tex"), sortedList)
	mustCode(t, sokrat(t, dir, nil, "sort", "--check"), 0)
}

func TestSortKeepsCommentsAndCRLF(t *testing.T) {
	t.Parallel()
	src := "\\chapter*{Abbreviations}\r\n\\begin{acronym}[B]\r\n" +
		"\t% the bee\r\n\t\\acro{b}[B]{Bee} % trailing\r\n" +
		"\t\\acro{a}[A]{Ay}\r\n\\end{acronym}\r\n\\clearpage\r\n"
	want := "\\chapter*{Abbreviations}\r\n\\begin{acronym}[A]\r\n" +
		"\t\\acro{a}[A]{Ay}\r\n\t% the bee\r\n\t\\acro{b}[B]{Bee} % trailing\r\n" +
		"\\end{acronym}\r\n\\clearpage\r\n"
	dir := project(t, map[string]string{"abbr.tex": src})
	mustCode(t, sokrat(t, dir, nil, "sort", "abbr.tex"), 0)
	if got := read(t, filepath.Join(dir, "abbr.tex")); got != want {
		t.Fatalf("got %q\nwant %q", got, want)
	}
}

func TestSortOrdersGermanAndCyrillic(t *testing.T) {
	t.Parallel()
	dir := project(t, map[string]string{
		"de.tex": "\\begin{acronym}\n\\acro{z}[Zoll]{z}\n\\acro{u}[Übung]{u}\n\\acro{o}[Öl]{o}\n\\acro{n}[Ofen]{n}\n\\acro{b}[Bund]{b}\n\\acro{a}[Ärzte]{a}\n\\end{acronym}\n",
		"ru.tex": "\\begin{acronym}\n\\acro{c}[ЕЭС]{c}\n\\acro{b}[ёК]{b}\n\\acro{a}[ЕС]{a}\n\\end{acronym}\n",
	})
	mustCode(t, sokrat(t, dir, nil, "sort", "de.tex", "ru.tex"), 0)
	order := func(file string) string {
		var keys []string
		for _, l := range strings.Split(read(t, filepath.Join(dir, file)), "\n") {
			if l = strings.TrimSpace(l); strings.HasPrefix(l, `\acro{`) {
				key, _, _ := strings.Cut(strings.TrimPrefix(l, `\acro{`), "}")
				keys = append(keys, key)
			}
		}
		return strings.Join(keys, " ")
	}
	if got := order("de.tex"); got != "a b n o u z" {
		t.Errorf("German order: %s (Ärzte Bund Ofen Öl Übung Zoll)", got)
	}
	if got := order("ru.tex"); got != "b a c" {
		t.Errorf("Cyrillic order: %s (ёК ЕС ЕЭС)", got)
	}
}

func TestAddInsertsInPlaceAndRejectsDuplicates(t *testing.T) {
	t.Parallel()
	dir := project(t, map[string]string{"abbr.tex": sortedList})
	r := sokrat(t, dir, nil, "add", "--file", "abbr.tex", "bund", "Bund", "Bundesrepublik")
	mustCode(t, r, 0)
	mustContain(t, "stdout", r.Stdout, `added "bund" (Bund), 5 entries`)
	mustContain(t, "file", read(t, filepath.Join(dir, "abbr.tex")),
		"\\acro{aerzte}[Ärzte]{Ärzteverband}\n\t\\acro{bund}[Bund]{Bundesrepublik}\n\t\\acro{eu}")
	r = sokrat(t, dir, nil, "add", "--file", "abbr.tex", "bund", "B", "again")
	mustCode(t, r, 2)
	mustContain(t, "stderr", r.Stderr, `the key "bund" is already defined`)
	mustCode(t, sokrat(t, dir, nil, "add", "only", "two"), 2)
}

func TestCheckReportsAndPassesCleanProjects(t *testing.T) {
	t.Parallel()
	dir := project(t, map[string]string{
		"abbr.tex":    "\\begin{acronym}\n\\acro{eu}[EU]{European Union}\n\\acro{unused}[U]{Unused}\n\\acro{eu}[EU]{Again}\n\\end{acronym}\n",
		"main.tex":    "\\ac{eu} and \\ac{ghost}\n",
		"build/x.tex": "\\ac{ignored}\n",
	})
	r := sokrat(t, dir, nil, "check")
	mustCode(t, r, 1)
	mustContain(t, "stdout", r.Stdout, `duplicate key "eu"`, `undefined acronym "ghost"`, `unused acronym "unused"`)
	if strings.Contains(r.Stdout, "ignored") {
		t.Errorf("excluded directory was scanned: %s", r.Stdout)
	}
	mustContain(t, "stderr", r.Stderr, "1 unused, 1 undefined, 1 duplicate")

	clean := project(t, map[string]string{"abbr.tex": sortedList, "main.tex": "\\ac{eu}\\acs{zoll}\\acl{oepnv}\\ac{aerzte}"})
	r = sokrat(t, clean, nil, "check")
	mustCode(t, r, 0)
	mustContain(t, "stdout", r.Stdout, "4 acronyms defined, no problems found")
}

func TestDoctorExitCodes(t *testing.T) {
	t.Parallel()
	healthy := project(t, map[string]string{"abbr.tex": sortedList, ".sokrat.toml": "language = \"en\"\n"})
	// The release build has a version, so a sorted list with a config is all ok.
	r := sokrat(t, healthy, nil, "doctor")
	mustCode(t, r, 0)
	mustContain(t, "stdout", r.Stdout, "config: .sokrat.toml", "version: "+releaseVersion, "abbr.tex: 4 entries, sorted", "0 warnings, 0 failures")

	warn := project(t, map[string]string{"abbr.tex": unsortedList})
	r = sokrat(t, warn, nil, "doctor")
	mustCode(t, r, 1)
	mustContain(t, "stdout", r.Stdout, "no .sokrat.toml found", "not sorted (run: sokrat sort)")

	broken := project(t, map[string]string{"bad.tex": "\\begin{acronym}\nstray\n\\end{acronym}\n"})
	r = sokrat(t, broken, nil, "doctor")
	mustCode(t, r, 3)
	mustContain(t, "stdout", r.Stdout, "FAIL", "bad.tex:2")
}

func TestConfigAndVersion(t *testing.T) {
	t.Parallel()
	dir := project(t, map[string]string{".sokrat.toml": "[format]\nindent = \"  \"\n"})
	r := sokrat(t, dir, nil, "config")
	mustCode(t, r, 0)
	mustContain(t, "config", r.Stdout, `indent = "  "`, `definition_command = "acro"`, "[sort.fold]")
	r = sokrat(t, dir, nil, "version")
	mustCode(t, r, 0)
	mustContain(t, "version", r.Stdout, "sokrat "+releaseVersion)
	r = runBinary(t, devBinary, dir, nil, "version")
	mustCode(t, r, 0)
	mustContain(t, "dev version", r.Stdout, "sokrat dev")
}

func TestExitCodesOfFailures(t *testing.T) {
	t.Parallel()
	dir := project(t, map[string]string{
		"plain.tex": "no list here",
		"bad.tex":   "\\begin{acronym}\nstray\n\\end{acronym}\n",
		"empty.tex": "text",
	})
	cases := []struct {
		name string
		args []string
		want int
	}{
		{"no arguments", nil, 2},
		{"unknown command", []string{"bogus"}, 2},
		{"unknown flag", []string{"sort", "--nope"}, 2},
		{"missing list file", []string{"sort", "missing.tex"}, 3},
		{"no environment", []string{"sort", "plain.tex"}, 3},
		{"parse error", []string{"sort", "bad.tex"}, 3},
		{"usage with -h", []string{"sort", "-h"}, 0},
		{"help", []string{"help"}, 0},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			mustCode(t, sokrat(t, dir, nil, c.args...), c.want)
		})
	}
	// No list anywhere in the project.
	only := project(t, map[string]string{"main.tex": "text"})
	r := sokrat(t, only, nil, "sort")
	mustCode(t, r, 2)
	mustContain(t, "stderr", r.Stderr, "no file with an acronym list found")
}

func TestSortFromSubdirectoryAndNamedFiles(t *testing.T) {
	t.Parallel()
	dir := project(t, map[string]string{
		".sokrat.toml":      "files = [\"lists/a.tex\"]\n",
		"lists/a.tex":       unsortedList,
		"other.tex":         unsortedList,
		"chapters/main.tex": "\\ac{eu}",
	})
	mustCode(t, sokrat(t, filepath.Join(dir, "chapters"), nil, "sort"), 0)
	if got := read(t, filepath.Join(dir, "lists", "a.tex")); got != sortedList {
		t.Fatalf("configured list not sorted:\n%s", got)
	}
	if got := read(t, filepath.Join(dir, "other.tex")); got != unsortedList {
		t.Fatalf("file outside files was touched:\n%s", got)
	}
	// check finds the configured list although it is outside the working directory.
	r := sokrat(t, filepath.Join(dir, "chapters"), nil, "check")
	if r.Code != 1 || strings.Contains(r.Stdout, `undefined acronym "eu"`) {
		t.Fatalf("check from subdirectory: code %d\n%s", r.Code, r.Stdout)
	}
}

func TestInitSetsAProjectUpEndToEnd(t *testing.T) {
	t.Parallel()
	dir := project(t, nil)
	r := sokrat(t, dir, nil, "init", "--file", "chapters/abbreviation.tex", "--lang", "de")
	mustCode(t, r, 0)
	mustContain(t, "init output", r.Stdout, "chapters/abbreviation.tex: leere Akronymliste angelegt", ".sokrat.toml: geschrieben", "sokrat sort")
	mustContain(t, "config", read(t, filepath.Join(dir, ".sokrat.toml")), `language = "de"`, `files = ["chapters/abbreviation.tex"]`)

	// The new setup works with every other command, started from a subdirectory too.
	sub := filepath.Join(dir, "chapters")
	mustCode(t, sokrat(t, sub, nil, "add", "oepnv", "ÖPNV", "Öffentlicher Nahverkehr"), 0)
	mustCode(t, sokrat(t, sub, nil, "add", "eu", "EU", "Europäische Union"), 0)
	mustCode(t, sokrat(t, dir, nil, "sort", "--check"), 0)
	mustCode(t, sokrat(t, dir, nil, "doctor"), 0)
	list := read(t, filepath.Join(sub, "abbreviation.tex"))
	if strings.Index(list, `\acro{eu}`) > strings.Index(list, `\acro{oepnv}`) {
		t.Fatalf("list not sorted:\n%s", list)
	}
}

func TestInitNeverBlocksWithoutATerminal(t *testing.T) {
	t.Parallel()
	dir := project(t, nil)
	r := sokrat(t, dir, nil, "init")
	mustCode(t, r, 2)
	mustContain(t, "stderr", r.Stderr, "--file PATH or --yes")
	mustCode(t, sokrat(t, dir, nil, "init", "--yes"), 0)
	if _, err := os.Stat(filepath.Join(dir, "abbreviations.tex")); err != nil {
		t.Fatal("--yes did not create the default list")
	}
}

func TestInitRefusesToOverwriteAndToTouchForeignFiles(t *testing.T) {
	t.Parallel()
	dir := project(t, map[string]string{"plain.tex": "text\n", ".sokrat.toml": "language = \"en\"\n"})
	r := sokrat(t, dir, nil, "init", "--file", "a.tex")
	mustCode(t, r, 2)
	mustContain(t, "stderr", r.Stderr, "already exists", "--force")
	mustCode(t, sokrat(t, dir, nil, "init", "--force", "--file", "plain.tex"), 3)
	if got := read(t, filepath.Join(dir, "plain.tex")); got != "text\n" {
		t.Fatalf("plain.tex was modified: %q", got)
	}
	if got := read(t, filepath.Join(dir, ".sokrat.toml")); got != "language = \"en\"\n" {
		t.Fatalf("config changed by a refused run: %q", got)
	}
}
