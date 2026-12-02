package check

import (
	"errors"
	"os"
	"path/filepath"
	"testing"

	"github.com/lukassto/latex-acronym-automatic-sorter-test/internal/config"
	"github.com/lukassto/latex-acronym-automatic-sorter-test/internal/fsx"
)

const list = "\\begin{acronym}\n\t\\acro{eu}[EU]{European Union}\n\t\\acro{un}[UN]{United Nations}\n\\end{acronym}\n"

func write(t *testing.T, dir string, files map[string]string) {
	t.Helper()
	for name, content := range files {
		p := filepath.Join(dir, name)
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
}

func defaults(t *testing.T) *config.Config {
	t.Helper()
	cfg, err := config.Defaults()
	if err != nil {
		t.Fatal(err)
	}
	return cfg
}

func keys(f []Finding) []string {
	out := make([]string, len(f))
	for i, x := range f {
		out[i] = x.Key
	}
	return out
}

func equal(a, b []string) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

func TestRunReports(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name                         string
		files                        map[string]string
		unused, undefined, duplicate []string
		defined                      int
	}{
		{
			name:    "clean",
			files:   map[string]string{"a.tex": list, "main.tex": `\ac{eu} \acs{un}`},
			defined: 2,
		},
		{
			name:    "unused",
			files:   map[string]string{"a.tex": list, "main.tex": `\ac{eu}`},
			unused:  []string{"un"},
			defined: 2,
		},
		{
			name:      "undefined",
			files:     map[string]string{"a.tex": list, "main.tex": `\ac{eu} \ac{un} \ac{nato}`},
			undefined: []string{"nato"},
			defined:   2,
		},
		{
			name: "duplicate key counts once as defined use",
			files: map[string]string{
				"a.tex": list, "b.tex": "\\begin{acronym}\n\\acro{eu}[EU]{Again}\n\\end{acronym}\n",
				"main.tex": `\ac{eu} \ac{un}`,
			},
			duplicate: []string{"eu"},
			defined:   3,
		},
		{
			name:    "use in a comment does not count",
			files:   map[string]string{"a.tex": list, "main.tex": "\\ac{eu} % \\ac{un}\n"},
			unused:  []string{"un"},
			defined: 2,
		},
		{
			name:    "excluded directories are not scanned",
			files:   map[string]string{"a.tex": list, "main.tex": `\ac{eu}`, "build/x.tex": `\ac{un} \ac{ghost}`},
			unused:  []string{"un"},
			defined: 2,
		},
		{
			name:    "file without environment is only a source of uses",
			files:   map[string]string{"a.tex": list, "plain.tex": `\ac{eu} \ac{un}`},
			defined: 2,
		},
		{
			name:    "multiple keys in one use",
			files:   map[string]string{"a.tex": list, "main.tex": `\ac{eu,un}`},
			defined: 2,
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			dir := t.TempDir()
			write(t, dir, c.files)
			rep, err := Run(fsx.OS{}, defaults(t), dir, dir)
			if err != nil {
				t.Fatal(err)
			}
			if !equal(keys(rep.Unused), c.unused) || !equal(keys(rep.Undefined), c.undefined) || !equal(keys(rep.Duplicate), c.duplicate) || rep.Defined != c.defined {
				t.Fatalf("unused=%v undefined=%v duplicate=%v defined=%d", keys(rep.Unused), keys(rep.Undefined), keys(rep.Duplicate), rep.Defined)
			}
			if rep.Clean() != (c.unused == nil && c.undefined == nil && c.duplicate == nil) {
				t.Fatalf("Clean() = %v", rep.Clean())
			}
		})
	}
}

func TestRunReportsPositionsAndFirstDefinition(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	write(t, dir, map[string]string{
		"a.tex":    list,
		"b.tex":    "\\begin{acronym}\n\\acro{eu}[EU]{Again}\n\\end{acronym}\n",
		"main.tex": "text\n\\ac{ghost}\n",
	})
	rep, err := Run(fsx.OS{}, defaults(t), dir, dir)
	if err != nil {
		t.Fatal(err)
	}
	if d := rep.Duplicate[0]; d.Path != "b.tex" || d.Line != 2 || d.First != "a.tex:2" {
		t.Fatalf("duplicate: %+v", d)
	}
	if u := rep.Undefined[0]; u.Path != "main.tex" || u.Line != 2 {
		t.Fatalf("undefined: %+v", u)
	}
}

func TestRunReadsConfiguredListOutsideTheScanRoot(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	write(t, dir, map[string]string{"lists/a.tex": list, "chapters/main.tex": `\ac{eu} \ac{un}`})
	cfg := defaults(t)
	cfg.Files = []string{"lists/a.tex"}
	rep, err := Run(fsx.OS{}, cfg, filepath.Join(dir, "chapters"), dir)
	if err != nil {
		t.Fatal(err)
	}
	if !rep.Clean() || rep.Defined != 2 {
		t.Fatalf("report: %+v", rep)
	}
	// Without the config entry the list is invisible and every use is undefined.
	cfg.Files = nil
	rep, err = Run(fsx.OS{}, cfg, filepath.Join(dir, "chapters"), dir)
	if err != nil {
		t.Fatal(err)
	}
	if len(rep.Undefined) != 2 {
		t.Fatalf("want two undefined, got %+v", rep)
	}
}

func TestRunExplicitFileWithoutEnvironmentIsAnError(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	write(t, dir, map[string]string{"a.tex": "no list here", "main.tex": `\ac{eu}`})
	cfg := defaults(t)
	cfg.Files = []string{"a.tex"}
	_, err := Run(fsx.OS{}, cfg, dir, dir)
	var fe *FileError
	if !errors.As(err, &fe) || fe.Path != "a.tex" {
		t.Fatalf("want FileError for a.tex, got %v", err)
	}
}

func TestRunBrokenEnvironmentIsAFileError(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	write(t, dir, map[string]string{"a.tex": "\\begin{acronym}\nstray\n\\end{acronym}\n"})
	_, err := Run(fsx.OS{}, defaults(t), dir, dir)
	var fe *FileError
	if !errors.As(err, &fe) || fe.Path != "a.tex" || fe.Line != 2 {
		t.Fatalf("got %v", err)
	}
	if fe.Error() != "a.tex:2: "+fe.Detail {
		t.Fatalf("message: %q", fe.Error())
	}
}

func TestFileErrorWithoutLine(t *testing.T) {
	t.Parallel()
	if got := (&FileError{Path: "a.tex", Detail: "boom"}).Error(); got != "a.tex: boom" {
		t.Fatalf("got %q", got)
	}
}

func TestDiscoverIsSortedAndFiltered(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	write(t, dir, map[string]string{"b.tex": "", "a.tex": "", "c/d.tex": "", "readme.md": "", "old.bak.tex": "", ".git/x.tex": ""})
	got, err := Discover(fsx.OS{}, defaults(t), dir)
	if err != nil {
		t.Fatal(err)
	}
	if want := []string{"a.tex", "b.tex", "c/d.tex"}; !equal(got, want) {
		t.Fatalf("got %v want %v", got, want)
	}
}
