package config

import (
	"os"
	"path/filepath"
	"testing"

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
	yml := "format:\n  indent: \"  \"\nsort:\n  fold:\n    \"å\": \"a\"\n"
	if err := os.WriteFile(filepath.Join(dir, ".sokrat.yml"), []byte(yml), 0o644); err != nil {
		t.Fatal(err)
	}
	c, found, err := Load(fsx.OS{}, sub, "")
	if err != nil {
		t.Fatal(err)
	}
	if found == "" || c.Format.Indent != "  " || c.Sort.Fold["å"] != "a" || c.Sort.Fold["ä"] != "a" {
		t.Fatalf("found=%q cfg=%+v", found, c)
	}
}

func TestUnknownKeyAndBadValueAreErrors(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	for name, yml := range map[string]string{
		"unknown key": "colour: red\n",
		"bad enum":    "sort:\n  by: length\n",
		"bad lang":    "language: fr\n",
	} {
		p := filepath.Join(dir, name+".yml")
		if err := os.WriteFile(p, []byte(yml), 0o644); err != nil {
			t.Fatal(err)
		}
		if _, _, err := Load(fsx.OS{}, dir, p); err == nil {
			t.Errorf("%s: expected an error", name)
		}
	}
}
