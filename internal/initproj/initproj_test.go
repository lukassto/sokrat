package initproj

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/lukassto/latex-acronym-automatic-sorter-test/internal/acronym"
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

func put(t *testing.T, path, content string) {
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

func TestCreatesListAndConfigInNestedDirectory(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	res, err := service(t).Run(Options{Cwd: dir, File: "chapters/abbr.tex"})
	if err != nil || !res.Created {
		t.Fatalf("res=%+v err=%v", res, err)
	}
	list := read(t, filepath.Join(dir, "chapters", "abbr.tex"))
	if !strings.Contains(list, "\\begin{acronym}\n\\end{acronym}\n") {
		t.Fatalf("list:\n%s", list)
	}
	// The new list must be readable by the parser, so sort and add work at once.
	cfg, _ := config.Defaults()
	if _, err := acronym.NewParser(cfg.Environment, cfg.DefinitionCommands).Parse(list); err != nil {
		t.Fatal(err)
	}
	conf := read(t, filepath.Join(dir, ".sokrat.toml"))
	if !strings.Contains(conf, `files = ["chapters/abbr.tex"]`) || strings.Contains(conf, "language") {
		t.Fatalf("config:\n%s", conf)
	}
}

func TestLanguageIsWrittenWhenGiven(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	if _, err := service(t).Run(Options{Cwd: dir, File: "a.tex", Lang: "ru"}); err != nil {
		t.Fatal(err)
	}
	if conf := read(t, filepath.Join(dir, ".sokrat.toml")); !strings.Contains(conf, `language = "ru"`) {
		t.Fatalf("config:\n%s", conf)
	}
}

func TestExistingConfigIsKeptWithoutForceAndNothingIsCreated(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	put(t, filepath.Join(dir, "sokrat.toml"), "language = \"de\"\n")
	_, err := service(t).Run(Options{Cwd: dir, File: "new.tex"})
	if !errors.Is(err, ErrConfigExists) {
		t.Fatalf("got %v", err)
	}
	if _, serr := os.Stat(filepath.Join(dir, "new.tex")); serr == nil {
		t.Fatal("the list was created although init refused")
	}
	if _, err := service(t).Run(Options{Cwd: dir, File: "new.tex", Force: true}); err != nil {
		t.Fatalf("force: %v", err)
	}
	if conf := read(t, filepath.Join(dir, ".sokrat.toml")); !strings.Contains(conf, `files = ["new.tex"]`) {
		t.Fatalf("config:\n%s", conf)
	}
}

func TestExistingListIsNotTouched(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	src := "% mine\n\\begin{acronym}[EU]\n\t\\acro{eu}[EU]{European Union}\n\\end{acronym}\n"
	put(t, filepath.Join(dir, "a.tex"), src)
	res, err := service(t).Run(Options{Cwd: dir, File: "a.tex"})
	if err != nil || res.Created || res.Entries != 1 {
		t.Fatalf("res=%+v err=%v", res, err)
	}
	if got := read(t, filepath.Join(dir, "a.tex")); got != src {
		t.Fatalf("list changed:\n%s", got)
	}
}

func TestRefusals(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	put(t, filepath.Join(dir, "plain.tex"), "just text\n")
	put(t, filepath.Join(dir, "broken.tex"), "\\begin{acronym}\nstray\n\\end{acronym}\n")
	if err := os.Mkdir(filepath.Join(dir, "folder.tex"), 0o755); err != nil {
		t.Fatal(err)
	}
	cases := []struct {
		file string
		want error
	}{
		{"plain.tex", ErrNotAList},
		{"../escape.tex", ErrOutside},
		{"list.txt", ErrExtension},
		{"folder.tex", ErrIsDir},
	}
	for _, c := range cases {
		if _, err := service(t).Run(Options{Cwd: dir, File: c.file}); !errors.Is(err, c.want) {
			t.Errorf("%s: got %v want %v", c.file, err, c.want)
		}
	}
	var pe *acronym.ParseError
	if _, err := service(t).Run(Options{Cwd: dir, File: "broken.tex"}); !errors.As(err, &pe) {
		t.Errorf("broken list: got %v", err)
	}
	if got := read(t, filepath.Join(dir, "plain.tex")); got != "just text\n" {
		t.Errorf("plain.tex changed: %q", got)
	}
	if _, err := os.Stat(filepath.Join(dir, ".sokrat.toml")); err == nil {
		t.Error("a refusal must not write the config")
	}
}

func TestPathOutsideNeedsForce(t *testing.T) {
	t.Parallel()
	parent := t.TempDir()
	dir := filepath.Join(parent, "project")
	if err := os.Mkdir(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	if _, err := service(t).Run(Options{Cwd: dir, File: "../shared.tex", Force: true}); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(parent, "shared.tex")); err != nil {
		t.Fatal("the shared list was not created")
	}
}

func TestSuggestFindsListsAndOffersTheDefault(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	svc := service(t)
	found, def, err := svc.Suggest(dir)
	if err != nil || len(found) != 0 || def != "abbreviations.tex" {
		t.Fatalf("empty project: %v %q %v", found, def, err)
	}
	put(t, filepath.Join(dir, "front", "abbr.tex"), "\\begin{acronym}\n\\end{acronym}\n")
	found, _, err = svc.Suggest(dir)
	if err != nil || len(found) != 1 || found[0] != filepath.Join("front", "abbr.tex") {
		t.Fatalf("found %v err %v", found, err)
	}
}
