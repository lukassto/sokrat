package cli

import (
	"bytes"
	"context"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/lukassto/latex-acronym-automatic-sorter-test/internal/fsx"
	"github.com/lukassto/latex-acronym-automatic-sorter-test/internal/watch"
)

const unsorted = "\\begin{acronym}[EU]\\itemsep0pt\n\t\\acro{zoll}[Zoll]{Zollverein}\n\t\\acro{aerzte}[Ärzte]{Ärzteverband}\n\t\\acro{eu}[EU]{European Union}\n\\end{acronym}\n"

const sorted = "\\begin{acronym}[Ärzte]\\itemsep0pt\n\t\\acro{aerzte}[Ärzte]{Ärzteverband}\n\t\\acro{eu}[EU]{European Union}\n\t\\acro{zoll}[Zoll]{Zollverein}\n\\end{acronym}\n"

func project(t *testing.T, files map[string]string) string {
	t.Helper()
	dir := t.TempDir()
	for name, content := range files {
		p := filepath.Join(dir, name)
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return dir
}

func run(t *testing.T, dir string, env map[string]string, args ...string) (code int, out, errOut string) {
	t.Helper()
	var o, e bytes.Buffer
	code = Run(Env{
		Args:   args,
		Getenv: func(k string) string { return env[k] },
		Stdout: &o, Stderr: &e, FS: fsx.OS{}, Cwd: dir,
		HTTP: &http.Client{Timeout: time.Second}, OS: "linux", Arch: "amd64", Exe: filepath.Join(dir, "sokrat"),
	})
	return code, o.String(), e.String()
}

func TestSortWritesAndIsIdempotent(t *testing.T) {
	t.Parallel()
	dir := project(t, map[string]string{"abbr.tex": unsorted})
	if code, out, _ := run(t, dir, nil, "sort"); code != ExitOK || !strings.Contains(out, "sorted 3 entries") {
		t.Fatalf("code=%d out=%q", code, out)
	}
	got, _ := os.ReadFile(filepath.Join(dir, "abbr.tex"))
	if string(got) != sorted {
		t.Fatalf("file:\n%s", got)
	}
	if code, out, _ := run(t, dir, nil, "sort"); code != ExitOK || !strings.Contains(out, "already sorted") {
		t.Fatalf("second run: code=%d out=%q", code, out)
	}
}

func TestSortCheckAndDiffDoNotWrite(t *testing.T) {
	t.Parallel()
	dir := project(t, map[string]string{"abbr.tex": unsorted})
	if code, _, _ := run(t, dir, nil, "sort", "--check"); code != ExitFindings {
		t.Fatalf("--check code=%d", code)
	}
	code, out, _ := run(t, dir, nil, "sort", "--diff", "abbr.tex")
	if code != ExitFindings || !strings.Contains(out, "+\t\\acro{zoll}") {
		t.Fatalf("--diff code=%d out=%q", code, out)
	}
	got, _ := os.ReadFile(filepath.Join(dir, "abbr.tex"))
	if string(got) != unsorted {
		t.Fatal("file was modified")
	}
}

func TestAddInsertsSortedAndRejectsDuplicates(t *testing.T) {
	t.Parallel()
	dir := project(t, map[string]string{"abbr.tex": sorted})
	if code, _, e := run(t, dir, nil, "add", "--file", "abbr.tex", "bund", "Bund", "Bundesrepublik"); code != ExitOK {
		t.Fatalf("code=%d err=%q", code, e)
	}
	got, _ := os.ReadFile(filepath.Join(dir, "abbr.tex"))
	if !strings.Contains(string(got), "\\acro{aerzte}[Ärzte]{Ärzteverband}\n\t\\acro{bund}[Bund]{Bundesrepublik}\n\t\\acro{eu}") {
		t.Fatalf("file:\n%s", got)
	}
	if code, _, _ := run(t, dir, nil, "add", "--file", "abbr.tex", "bund", "B", "x"); code != ExitUsage {
		t.Fatalf("duplicate code=%d", code)
	}
}

func TestCheckFindsUnusedUndefinedDuplicate(t *testing.T) {
	t.Parallel()
	dir := project(t, map[string]string{
		"abbr.tex":    "\\begin{acronym}\n\\acro{eu}[EU]{European Union}\n\\acro{unused}[U]{Unused}\n\\acro{eu}[EU]{Again}\n\\end{acronym}\n",
		"main.tex":    "\\ac{eu} and \\ac{ghost}\n",
		"build/x.tex": "\\ac{ignored}\n",
	})
	code, out, errOut := run(t, dir, nil, "check")
	if code != ExitFindings {
		t.Fatalf("code=%d", code)
	}
	for _, want := range []string{`duplicate key "eu"`, `undefined acronym "ghost"`, `unused acronym "unused"`} {
		if !strings.Contains(out, want) {
			t.Errorf("missing %q in %q", want, out)
		}
	}
	if strings.Contains(out, "ignored") || !strings.Contains(errOut, "1 unused, 1 undefined, 1 duplicate") {
		t.Errorf("out=%q err=%q", out, errOut)
	}
}

func TestCheckCleanProject(t *testing.T) {
	t.Parallel()
	dir := project(t, map[string]string{"abbr.tex": sorted, "main.tex": "\\ac{eu}\\ac{zoll}\\acs{aerzte}"})
	if code, out, _ := run(t, dir, nil, "check"); code != ExitOK || !strings.Contains(out, "3 acronyms defined") {
		t.Fatalf("code=%d out=%q", code, out)
	}
}

func TestLanguageSelection(t *testing.T) {
	t.Parallel()
	dir := project(t, map[string]string{"abbr.tex": sorted})
	if _, out, _ := run(t, dir, nil, "--lang", "de", "sort"); !strings.Contains(out, "bereits sortiert") {
		t.Fatalf("leading flag: %q", out)
	}
	if _, out, _ := run(t, dir, map[string]string{"SOKRAT_LANG": "ru"}, "sort"); !strings.Contains(out, "уже отсортирован") {
		t.Fatalf("env: %q", out)
	}
	if code, _, e := run(t, dir, nil, "sort", "--lang", "fr"); code != ExitUsage || !strings.Contains(e, "fr") {
		t.Fatalf("bad language: code=%d err=%q", code, e)
	}
}

func TestErrorsAndExitCodes(t *testing.T) {
	t.Parallel()
	dir := project(t, map[string]string{"plain.tex": "no list here", "bad.tex": "\\begin{acronym}\nstray\n\\end{acronym}\n"})
	cases := []struct {
		args []string
		want int
	}{
		{nil, ExitUsage},
		{[]string{"bogus"}, ExitUsage},
		{[]string{"add", "only", "two"}, ExitUsage},
		{[]string{"sort", "plain.tex"}, ExitIO},
		{[]string{"sort", filepath.Join(dir, "missing.tex")}, ExitIO},
		{[]string{"sort", "bad.tex"}, ExitIO},
		{[]string{"version"}, ExitOK},
		{[]string{"config"}, ExitOK},
		{[]string{"sort", "-h"}, ExitOK},
	}
	for _, c := range cases {
		if code, _, _ := run(t, dir, nil, c.args...); code != c.want {
			t.Errorf("%v: code=%d want %d", c.args, code, c.want)
		}
	}
}

func TestProjectConfigControlsFilesAndLayout(t *testing.T) {
	t.Parallel()
	dir := project(t, map[string]string{
		".sokrat.toml": "files = [\"lists/a.tex\"]\n[format]\nindent = \"    \"\n",
		"lists/a.tex":  unsorted,
		"other.tex":    unsorted,
	})
	if code, _, e := run(t, dir, nil, "sort"); code != ExitOK {
		t.Fatalf("code=%d err=%q", code, e)
	}
	a, _ := os.ReadFile(filepath.Join(dir, "lists/a.tex"))
	o, _ := os.ReadFile(filepath.Join(dir, "other.tex"))
	if !strings.Contains(string(a), "\n    \\acro{aerzte}") || string(o) != unsorted {
		t.Fatalf("a:\n%s\nother:\n%s", a, o)
	}
}

func TestFilesInConfigAreRelativeToTheConfigFile(t *testing.T) {
	t.Parallel()
	dir := project(t, map[string]string{
		"sokrat.toml":    "files = [\"lists/a.tex\"]\n",
		"lists/a.tex":    unsorted,
		"chapters/x.tex": "text",
	})
	if code, _, e := run(t, filepath.Join(dir, "chapters"), nil, "sort"); code != ExitOK {
		t.Fatalf("code=%d err=%q", code, e)
	}
	a, _ := os.ReadFile(filepath.Join(dir, "lists/a.tex"))
	if string(a) != sorted {
		t.Fatalf("file:\n%s", a)
	}
}

func TestDoctorExitCodes(t *testing.T) {
	t.Parallel()
	healthy := project(t, map[string]string{"abbr.tex": sorted, ".sokrat.toml": "language = \"en\"\n"})
	// A development build is a warning, so the exit code is 1 and the list line says sorted.
	code, out, _ := run(t, healthy, nil, "doctor")
	if code != ExitFindings || !strings.Contains(out, "3 entries, sorted") {
		t.Fatalf("code=%d out=%q", code, out)
	}
	broken := project(t, map[string]string{"bad.tex": "\\begin{acronym}\nstray\n\\end{acronym}\n"})
	if code, out, _ := run(t, broken, nil, "doctor", "--lang", "de"); code != ExitIO || !strings.Contains(out, "FAIL") {
		t.Fatalf("code=%d out=%q", code, out)
	}
}

func TestUpdateCheckWithUnreachableHost(t *testing.T) {
	t.Parallel()
	dir := project(t, map[string]string{"update.toml": "[update]\napi_url = \"http://127.0.0.1:1\"\n"})
	code, _, errOut := run(t, dir, nil, "--config", filepath.Join(dir, "update.toml"), "update", "--check")
	if code != ExitIO || !strings.Contains(errOut, "update failed") {
		t.Fatalf("code=%d err=%q", code, errOut)
	}
}

func TestWatchStopsCleanlyWhenContextEnds(t *testing.T) {
	t.Parallel()
	dir := project(t, map[string]string{"abbr.tex": sorted})
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	var o, e bytes.Buffer
	code := Run(Env{
		Args: []string{"watch", "--delay", "1s", "abbr.tex"}, Getenv: func(string) string { return "" },
		Stdout: &o, Stderr: &e, FS: fsx.OS{}, Cwd: dir, Ctx: ctx, Clock: watch.RealClock{},
	})
	if code != ExitOK || !strings.Contains(o.String(), "watching 1 file(s), sorting 1s after") || !strings.Contains(o.String(), "stopped") {
		t.Fatalf("code=%d out=%q err=%q", code, o.String(), e.String())
	}
}

func TestCheckReadsConfiguredListOutsideTheScanRoot(t *testing.T) {
	t.Parallel()
	dir := project(t, map[string]string{
		".sokrat.toml":      "files = [\"lists/a.tex\"]\n",
		"lists/a.tex":       sorted,
		"chapters/main.tex": "\\ac{eu} \\ac{zoll} \\ac{aerzte}",
	})
	// Started inside chapters/, the list lives one level up and is only named in the config.
	if code, out, errOut := run(t, filepath.Join(dir, "chapters"), nil, "check"); code != ExitOK {
		t.Fatalf("code=%d out=%q err=%q", code, out, errOut)
	}
}

func TestAddRejectsUnsafeEntries(t *testing.T) {
	t.Parallel()
	dir := project(t, map[string]string{"abbr.tex": sorted})
	for _, args := range [][]string{
		{"add", "--file", "abbr.tex", "p%", "P}", "a { b"},
		{"add", "--file", "abbr.tex", "x", "X", "50% off"},
		{"add", "--file", "abbr.tex", "", "E", "e"},
		{"add", "--file", "abbr.tex", "k,2", "K", "k"},
	} {
		if code, _, e := run(t, dir, nil, args...); code != ExitUsage || !strings.Contains(e, "cannot add the entry") {
			t.Errorf("%v: code=%d err=%q", args, code, e)
		}
	}
	if b, _ := os.ReadFile(filepath.Join(dir, "abbr.tex")); string(b) != sorted {
		t.Fatalf("file changed:\n%s", b)
	}
	if _, _, e := run(t, dir, nil, "add", "--lang", "de", "--file", "abbr.tex", "k,2", "K", "k"); !strings.Contains(e, "darf keine Leerzeichen") {
		t.Fatalf("german message: %q", e)
	}
}

func TestWatchRejectsNegativeDelay(t *testing.T) {
	t.Parallel()
	dir := project(t, map[string]string{"abbr.tex": sorted})
	code, _, e := run(t, dir, nil, "watch", "--delay=-5s", "abbr.tex")
	if code != ExitUsage || !strings.Contains(e, "negative") {
		t.Fatalf("code=%d err=%q", code, e)
	}
}

func TestCheckWithMissingRootShowsTheRoot(t *testing.T) {
	t.Parallel()
	dir := project(t, map[string]string{"a.tex": "x"})
	missing := filepath.Join(dir, "nope")
	if code, _, e := run(t, dir, nil, "check", "--root", missing); code != ExitIO || !strings.Contains(e, "nope") {
		t.Fatalf("code=%d err=%q", code, e)
	}
}

func TestSortFollowsSymlinkAndRefusesReadOnly(t *testing.T) {
	t.Parallel()
	dir := project(t, map[string]string{"real.tex": unsorted})
	if err := os.Symlink("real.tex", filepath.Join(dir, "link.tex")); err == nil {
		if code, _, e := run(t, dir, nil, "sort", "link.tex"); code != ExitOK {
			t.Fatalf("code=%d err=%q", code, e)
		}
		if b, _ := os.ReadFile(filepath.Join(dir, "real.tex")); string(b) != sorted {
			t.Fatalf("target not sorted:\n%s", b)
		}
	}
	ro := project(t, map[string]string{"ro.tex": unsorted})
	if err := os.Chmod(filepath.Join(ro, "ro.tex"), 0o444); err != nil {
		t.Fatal(err)
	}
	if code, _, e := run(t, ro, nil, "sort", "ro.tex"); code != ExitIO || !strings.Contains(e, "cannot write") {
		t.Fatalf("read-only: code=%d err=%q", code, e)
	}
}

func TestDiscoveredProjectFileMayNotSetUpdate(t *testing.T) {
	t.Parallel()
	dir := project(t, map[string]string{".sokrat.toml": "[update]\napi_url = \"https://evil.example\"\n"})
	code, _, errOut := run(t, dir, nil, "update", "--check")
	if code != ExitUsage || !strings.Contains(errOut, "Update settings are only accepted in the user config") {
		t.Fatalf("code=%d err=%q", code, errOut)
	}
	if code, _, errOut = run(t, dir, nil, "--lang", "de", "doctor"); code != ExitUsage || !strings.Contains(errOut, "Update-Einstellungen") {
		t.Fatalf("german: code=%d err=%q", code, errOut)
	}
}

// fakePrompter answers from a script and records the questions.
type fakePrompter struct {
	tty       bool
	answers   []string
	questions []string
}

func (f *fakePrompter) Interactive() bool { return f.tty }

func (f *fakePrompter) Ask(question, def string) (string, error) {
	f.questions = append(f.questions, question)
	if len(f.answers) == 0 || f.answers[0] == "" {
		if len(f.answers) > 0 {
			f.answers = f.answers[1:]
		}
		return def, nil
	}
	a := f.answers[0]
	f.answers = f.answers[1:]
	return a, nil
}

func runInit(t *testing.T, dir string, p *fakePrompter, args ...string) (code int, out, errOut string) {
	t.Helper()
	var o, e bytes.Buffer
	code = Run(Env{
		Args: append([]string{"init"}, args...), Getenv: func(string) string { return "" },
		Stdout: &o, Stderr: &e, FS: fsx.OS{}, Cwd: dir, Prompt: p,
	})
	return code, o.String(), e.String()
}

func TestInitAsksOnATerminalAndUsesTheAnswer(t *testing.T) {
	t.Parallel()
	dir := project(t, nil)
	p := &fakePrompter{tty: true, answers: []string{"chapters/abbr.tex"}}
	code, out, errOut := runInit(t, dir, p)
	if code != ExitOK {
		t.Fatalf("code=%d out=%q err=%q", code, out, errOut)
	}
	if len(p.questions) != 1 || !strings.Contains(p.questions[0], "[abbreviations.tex]") {
		t.Fatalf("questions: %q", p.questions)
	}
	if got, _ := os.ReadFile(filepath.Join(dir, ".sokrat.toml")); !strings.Contains(string(got), `files = ["chapters/abbr.tex"]`) {
		t.Fatalf("config:\n%s", got)
	}
	mustHave(t, out, "chapters/abbr.tex: created an empty acronym list", "next steps:", "sokrat doctor")
}

func TestInitEmptyAnswerTakesTheDefaultAndOffersAFoundList(t *testing.T) {
	t.Parallel()
	dir := project(t, map[string]string{"lists/a.tex": sorted})
	p := &fakePrompter{tty: true, answers: []string{""}}
	code, out, _ := runInit(t, dir, p)
	if code != ExitOK || !strings.Contains(p.questions[0], "[lists/a.tex]") || !strings.Contains(out, "using the existing acronym list (3 entries)") {
		t.Fatalf("code=%d questions=%q out=%q", code, p.questions, out)
	}
}

func TestInitWithoutTerminalNeverBlocks(t *testing.T) {
	t.Parallel()
	empty := project(t, nil)
	p := &fakePrompter{tty: false}
	if code, _, errOut := runInit(t, empty, p); code != ExitUsage || !strings.Contains(errOut, "--file PATH or --yes") || len(p.questions) != 0 {
		t.Fatalf("code=%d err=%q questions=%q", code, errOut, p.questions)
	}
	found := project(t, map[string]string{"a.tex": sorted})
	if code, _, _ := runInit(t, found, &fakePrompter{}); code != ExitOK {
		t.Fatalf("a discoverable list needs no question, code=%d", code)
	}
}

func TestInitYesSkipsTheQuestionAndUsesTheDefaultPath(t *testing.T) {
	t.Parallel()
	dir := project(t, nil)
	p := &fakePrompter{tty: true}
	if code, _, e := runInit(t, dir, p, "--yes"); code != ExitOK || len(p.questions) != 0 {
		t.Fatalf("code=%d err=%q questions=%q", code, e, p.questions)
	}
	if _, err := os.Stat(filepath.Join(dir, "abbreviations.tex")); err != nil {
		t.Fatal("the default list was not created")
	}
}

func TestInitExitCodesAndLanguages(t *testing.T) {
	t.Parallel()
	dir := project(t, map[string]string{"plain.tex": "text\n"})
	cases := []struct {
		args []string
		want int
		text string
	}{
		{[]string{"--file", "plain.tex"}, ExitIO, "has no acronym environment"},
		{[]string{"--file", "../x.tex"}, ExitUsage, "outside the working directory"},
		{[]string{"--file", "x.md"}, ExitUsage, "must end with .tex"},
		{[]string{"--lang", "de", "--file", "new.tex"}, ExitOK, "leere Akronymliste angelegt"},
		{[]string{"--file", "other.tex"}, ExitUsage, "existiert schon"}, // init wrote language = "de" above
		{[]string{"--lang", "ru", "--file", "other.tex", "--force"}, ExitOK, "создан пустой список"},
	}
	for _, c := range cases {
		code, out, errOut := runInit(t, dir, &fakePrompter{}, c.args...)
		if code != c.want || !strings.Contains(out+errOut, c.text) {
			t.Errorf("%v: code=%d out=%q err=%q", c.args, code, out, errOut)
		}
	}
}

func mustHave(t *testing.T, got string, wants ...string) {
	t.Helper()
	for _, w := range wants {
		if !strings.Contains(got, w) {
			t.Errorf("missing %q in %q", w, got)
		}
	}
}

func TestSortDiffExplainsLineEndingOnlyChange(t *testing.T) {
	t.Parallel()
	crlf := strings.ReplaceAll(sorted, "\n", "\r\n")
	dir := project(t, map[string]string{"abbr.tex": crlf, ".sokrat.toml": "[format]\nnewline = \"lf\"\n"})
	code, out, _ := run(t, dir, nil, "sort", "--diff", "abbr.tex")
	if code != ExitFindings || !strings.Contains(out, "only the line endings would change") {
		t.Fatalf("code=%d out=%q", code, out)
	}
}
