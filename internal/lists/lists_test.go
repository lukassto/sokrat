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
