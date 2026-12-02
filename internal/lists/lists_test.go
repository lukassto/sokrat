package lists

import (
	"errors"
	"os"
	"path/filepath"
	"testing"

	"github.com/lukassto/latex-acronym-automatic-sorter-test/internal/config"
	"github.com/lukassto/latex-acronym-automatic-sorter-test/internal/fsx"
)

func service(t *testing.T) *Service {
	t.Helper()
	cfg, err := config.Defaults()
	if err != nil {
		t.Fatal(err)
	}
	return New(fsx.OS{}, cfg)
}

func TestSortAndAddKeepForeignTextUntouched(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	p := filepath.Join(dir, "a.tex")
	src := "\\chapter*{X}\n\\begin{acronym}[B]\n\t\\acro{b}[B]{Bee}\n\t\\acro{a}[A]{Ay}\n\\end{acronym}\n\\clearpage\n"
	if err := os.WriteFile(p, []byte(src), 0o644); err != nil {
		t.Fatal(err)
	}
	svc := service(t)
	res, err := svc.Sort(p)
	if err != nil || !res.Changed() || res.Count != 2 {
		t.Fatalf("res=%+v err=%v", res, err)
	}
	want := "\\chapter*{X}\n\\begin{acronym}[A]\n\t\\acro{a}[A]{Ay}\n\t\\acro{b}[B]{Bee}\n\\end{acronym}\n\\clearpage\n"
	if res.After != want {
		t.Fatalf("after:\n%s", res.After)
	}
	if err := svc.Write(res); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.Add(p, "b", "B", "again"); !errors.Is(err, ErrDuplicateKey) {
		t.Fatalf("want duplicate error, got %v", err)
	}
	info, _ := os.Stat(p)
	if info.Mode().Perm() != 0o644 {
		t.Fatalf("mode changed: %v", info.Mode())
	}
}

func TestTargetsDiscoversOnlyFilesWithTheEnvironment(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	for name, c := range map[string]string{"a.tex": "\\begin{acronym}\n\\end{acronym}\n", "b.tex": "text"} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(c), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	got, err := service(t).Targets(dir, nil)
	if err != nil || len(got) != 1 || filepath.Base(got[0]) != "a.tex" {
		t.Fatalf("got %v err %v", got, err)
	}
}

func serviceWith(t *testing.T, mutate func(*config.Config)) *Service {
	t.Helper()
	cfg, err := config.Defaults()
	if err != nil {
		t.Fatal(err)
	}
	mutate(cfg)
	return New(fsx.OS{}, cfg)
}

func file(t *testing.T, content string) string {
	t.Helper()
	p := filepath.Join(t.TempDir(), "a.tex")
	if err := os.WriteFile(p, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
	return p
}

func TestSortFormatTable(t *testing.T) {
	t.Parallel()
	const lf = "\\begin{acronym}[BB]\\itemsep0pt\n  \\acro{b}[BB]{Bee}\n  \\acro{a}[A]{Ay}\n\\end{acronym}\n"
	crlf := "\\begin{acronym}[BB]\r\n  \\acro{b}[BB]{Bee}\r\n  \\acro{a}[A]{Ay}\r\n\\end{acronym}\r\n"
	cases := []struct {
		name   string
		src    string
		mutate func(*config.Config)
		want   string
	}{
		{
			"lf file keeps lf", lf, func(*config.Config) {},
			"\\begin{acronym}[BB]\\itemsep0pt\n\t\\acro{a}[A]{Ay}\n\t\\acro{b}[BB]{Bee}\n\\end{acronym}\n",
		},
		{
			"crlf file keeps crlf with newline auto", crlf, func(*config.Config) {},
			"\\begin{acronym}[BB]\r\n\t\\acro{a}[A]{Ay}\r\n\t\\acro{b}[BB]{Bee}\r\n\\end{acronym}\r\n",
		},
		{
			"newline lf converts crlf", crlf, func(c *config.Config) { c.Format.Newline = "lf" },
			"\\begin{acronym}[BB]\n\t\\acro{a}[A]{Ay}\n\t\\acro{b}[BB]{Bee}\n\\end{acronym}\n",
		},
		{
			"newline crlf converts lf", lf, func(c *config.Config) { c.Format.Newline = "crlf" },
			"\\begin{acronym}[BB]\\itemsep0pt\r\n\t\\acro{a}[A]{Ay}\r\n\t\\acro{b}[BB]{Bee}\r\n\\end{acronym}\r\n",
		},
		{
			"indent from config", lf, func(c *config.Config) { c.Format.Indent = "    " },
			"\\begin{acronym}[BB]\\itemsep0pt\n    \\acro{a}[A]{Ay}\n    \\acro{b}[BB]{Bee}\n\\end{acronym}\n",
		},
		{
			"width none keeps the bracket", "\\begin{acronym}[WIDE]\n\\acro{b}[B]{Bee}\n\\end{acronym}\n", func(c *config.Config) { c.Format.Width = "none" },
			"\\begin{acronym}[WIDE]\n\t\\acro{b}[B]{Bee}\n\\end{acronym}\n",
		},
		{
			"width longest shrinks the bracket", "\\begin{acronym}[WIDE]\n\\acro{b}[B]{Bee}\n\\end{acronym}\n", func(*config.Config) {},
			"\\begin{acronym}[B]\n\t\\acro{b}[B]{Bee}\n\\end{acronym}\n",
		},
		{
			"environment options fill an empty option list", "\\begin{acronym}\n\\acro{b}[B]{Bee}\n\\end{acronym}\n", func(c *config.Config) { c.Format.EnvironmentOptions = `\itemsep0pt` },
			"\\begin{acronym}[B]\\itemsep0pt\n\t\\acro{b}[B]{Bee}\n\\end{acronym}\n",
		},
		{
			"environment options do not replace the file's own", lf, func(c *config.Config) { c.Format.EnvironmentOptions = `\itemsep9pt` },
			"\\begin{acronym}[BB]\\itemsep0pt\n\t\\acro{a}[A]{Ay}\n\t\\acro{b}[BB]{Bee}\n\\end{acronym}\n",
		},
		{
			"definition command is rewritten", "\\begin{acronym}\n\\newacro{b}[B]{Bee}\n\\end{acronym}\n", func(c *config.Config) { c.Format.DefinitionCommand = "newacro" },
			"\\begin{acronym}[B]\n\t\\newacro{b}[B]{Bee}\n\\end{acronym}\n",
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			res, err := serviceWith(t, c.mutate).Sort(file(t, c.src))
			if err != nil {
				t.Fatal(err)
			}
			if res.After != c.want {
				t.Fatalf("got %q\nwant %q", res.After, c.want)
			}
		})
	}
}

func TestAddKeepsCommentsAndSortsEntryIn(t *testing.T) {
	t.Parallel()
	src := "\\begin{acronym}[EU]\n\t% the union\n\t\\acro{eu}[EU]{European Union} % trailing\n\t\\acro{un}[UN]{United Nations}\n\\end{acronym}\n"
	res, err := service(t).Add(file(t, src), "nato", "NATO", "North Atlantic Treaty Organization")
	if err != nil {
		t.Fatal(err)
	}
	want := "\\begin{acronym}[NATO]\n\t% the union\n\t\\acro{eu}[EU]{European Union} % trailing\n\t\\acro{nato}[NATO]{North Atlantic Treaty Organization}\n\t\\acro{un}[UN]{United Nations}\n\\end{acronym}\n"
	if res.After != want || res.Count != 3 {
		t.Fatalf("got %q count %d", res.After, res.Count)
	}
}

func TestTargetsVariants(t *testing.T) {
	t.Parallel()
	root := t.TempDir()
	svc := service(t)
	if got, _ := svc.Targets(root, []string{"x.tex", "/abs/y.tex"}); got[0] != filepath.Join(root, "x.tex") || got[1] != "/abs/y.tex" {
		t.Fatalf("given: %v", got)
	}
	cfgSvc := serviceWith(t, func(c *config.Config) { c.Files = []string{"lists/a.tex"} })
	if got, _ := cfgSvc.Targets(root, nil); len(got) != 1 || got[0] != filepath.Join(root, "lists/a.tex") {
		t.Fatalf("config files: %v", got)
	}
}

func TestTargetsKeepsBrokenListsAndSkipsPlainFiles(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	for name, c := range map[string]string{
		"ok.tex":     "\\begin{acronym}\n\\end{acronym}\n",
		"broken.tex": "\\begin{acronym}\nstray\n\\end{acronym}\n",
		"plain.tex":  "text",
	} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(c), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	got, err := service(t).Targets(dir, nil)
	if err != nil || len(got) != 2 || filepath.Base(got[0]) != "broken.tex" || filepath.Base(got[1]) != "ok.tex" {
		t.Fatalf("got %v err %v", got, err)
	}
}

func TestSortErrors(t *testing.T) {
	t.Parallel()
	svc := service(t)
	if _, err := svc.Sort(filepath.Join(t.TempDir(), "missing.tex")); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("missing: %v", err)
	}
	if _, err := svc.Sort(file(t, "plain")); err == nil {
		t.Fatal("a file without an environment must fail")
	}
}

func TestResultChanged(t *testing.T) {
	t.Parallel()
	if (Result{Before: "a", After: "a"}).Changed() || !(Result{Before: "a", After: "b"}).Changed() {
		t.Fatal("Changed is wrong")
	}
}
