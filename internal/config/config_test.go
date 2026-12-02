package config

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/lukassto/latex-acronym-automatic-sorter-test/internal/fsx"
)

func TestDefaultsAreValid(t *testing.T) {
	t.Parallel()
	c, err := Defaults()
	if err != nil {
		t.Fatal(err)
	}
	if err := c.Validate(); err != nil {
		t.Fatal(err)
	}
}

func TestProjectFileOverridesAndMergesFold(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	sub := filepath.Join(dir, "chapters")
	if err := os.Mkdir(sub, 0o755); err != nil {
		t.Fatal(err)
	}
	yml := "[format]\nindent = \"  \"\n[sort.fold]\n\"å\" = \"a\"\n[watch]\ndelay = \"2m\"\n"
	if err := os.WriteFile(filepath.Join(dir, ".sokrat.toml"), []byte(yml), 0o644); err != nil {
		t.Fatal(err)
	}
	c, found, err := Load(fsx.OS{}, sub, "")
	if err != nil {
		t.Fatal(err)
	}
	if found == "" || c.Format.Indent != "  " || c.Sort.Fold["å"] != "a" || c.Sort.Fold["ä"] != "a" || c.Watch.Delay != 2*time.Minute {
		t.Fatalf("found=%q cfg=%+v", found, c)
	}
}

func TestUnknownKeyAndBadValueAreErrors(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	for name, yml := range map[string]string{
		"unknown key":       "colour = \"red\"\n",
		"unknown table key": "[sort]\nfoo = 1\n",
		"bad enum":          "[sort]\nby = \"length\"\n",
		"bad lang":          "language = \"fr\"\n",
		"bad syntax":        "language = \n",
	} {
		p := filepath.Join(dir, name+".toml")
		if err := os.WriteFile(p, []byte(yml), 0o644); err != nil {
			t.Fatal(err)
		}
		if _, _, err := Load(fsx.OS{}, dir, p); err == nil {
			t.Errorf("%s: expected an error", name)
		}
	}
}

func TestDottedConfigNameWinsInOneDirectory(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	for name, lang := range map[string]string{".sokrat.toml": "de", "sokrat.toml": "ru"} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte("language = \""+lang+"\"\n"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	c, _, err := Load(fsx.OS{}, dir, "")
	if err != nil || c.Language != "de" {
		t.Fatalf("lang=%v err=%v", c.Language, err)
	}
}
