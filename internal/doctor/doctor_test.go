package doctor

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/lukassto/latex-acronym-automatic-sorter-test/internal/config"
	"github.com/lukassto/latex-acronym-automatic-sorter-test/internal/fsx"
)

func run(t *testing.T, files map[string]string, version string) map[string]Status {
	t.Helper()
	dir := t.TempDir()
	for n, c := range files {
		if err := os.WriteFile(filepath.Join(dir, n), []byte(c), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	cfg, err := config.Defaults()
	if err != nil {
		t.Fatal(err)
	}
	out := map[string]Status{}
	for _, r := range Run(Input{FS: fsx.OS{}, Cfg: cfg, Base: dir, Lang: "en", Version: version}) {
		out[r.Check+"/"+r.Args["path"]] = r.Status
	}
	return out
}

func TestHealthyProject(t *testing.T) {
	t.Parallel()
	got := run(t, map[string]string{"a.tex": "\\begin{acronym}[A]\n\t\\acro{a}[A]{Ay}\n\\end{acronym}\n"}, "1.0.0")
	if got["list_sorted/a.tex"] != OK || got["version/"] != OK || got["config/"] != Warn {
		t.Fatalf("got %v", got)
	}
}

func TestProblemsAreReported(t *testing.T) {
	t.Parallel()
	got := run(t, map[string]string{
		"bad.tex":  "\\begin{acronym}\nstray\n\\end{acronym}\n",
		"open.tex": "\\begin{acronym}[B]\n\t\\acro{b}[B]{Bee}\n\t\\acro{a}[A]{Ay}\n\\end{acronym}\n",
	}, "dev")
	if got["list_parse/bad.tex"] != Fail || got["list_sorted/open.tex"] != Warn || got["version/"] != Warn {
		t.Fatalf("got %v", got)
	}
}

func TestNoListsIsAWarning(t *testing.T) {
	t.Parallel()
	if got := run(t, map[string]string{"x.tex": "text"}, "1.0.0"); got["lists/"] != Warn {
		t.Fatalf("got %v", got)
	}
}

func TestResultsInFixedOrderWithArgs(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "a.tex"), []byte("\\begin{acronym}\n\t\\acro{a}[A]{Ay}\n\\end{acronym}\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	cfg, err := config.Defaults()
	if err != nil {
		t.Fatal(err)
	}
	res := Run(Input{FS: fsx.OS{}, Cfg: cfg, ConfigPath: ".sokrat.toml", Base: dir, Lang: "de", Version: "1.2.3"})
	var order []string
	for _, r := range res {
		order = append(order, r.Check)
	}
	want := []string{"config", "language", "version", "list_sorted"}
	if len(order) != len(want) {
		t.Fatalf("order %v", order)
	}
	for i := range want {
		if order[i] != want[i] {
			t.Fatalf("order %v", order)
		}
	}
	if res[0].Status != OK || res[0].Args["path"] != ".sokrat.toml" || res[1].Args["lang"] != "de" || res[2].Args["version"] != "1.2.3" || res[3].Args["count"] != "1" {
		t.Fatalf("results: %+v", res)
	}
}

func TestUnreadableBaseIsAScanFailure(t *testing.T) {
	t.Parallel()
	cfg, err := config.Defaults()
	if err != nil {
		t.Fatal(err)
	}
	res := Run(Input{FS: fsx.OS{}, Cfg: cfg, Base: filepath.Join(t.TempDir(), "gone"), Lang: "en", Version: "1.0.0"})
	found := false
	for _, r := range res {
		if r.Check == "scan" && r.Status == Fail && r.Args["error"] != "" {
			found = true
		}
	}
	if !found {
		t.Fatalf("results: %+v", res)
	}
}

func TestConfiguredMissingListIsReadFailure(t *testing.T) {
	t.Parallel()
	cfg, err := config.Defaults()
	if err != nil {
		t.Fatal(err)
	}
	cfg.Files = []string{"nope.tex"}
	res := Run(Input{FS: fsx.OS{}, Cfg: cfg, Base: t.TempDir(), Lang: "en", Version: "1.0.0"})
	last := res[len(res)-1]
	if last.Check != "list_read" || last.Status != Fail || last.Args["path"] != "nope.tex" {
		t.Fatalf("results: %+v", res)
	}
}
