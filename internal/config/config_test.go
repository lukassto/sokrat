package config

import (
	"errors"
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
		"unknown key":                     "colour = \"red\"\n",
		"unknown table key":               "[sort]\nfoo = 1\n",
		"bad enum":                        "[sort]\nby = \"length\"\n",
		"definition command not readable": "[format]\ndefinition_command = \"newacronym\"\n",
		"empty usage commands":            "usage_commands = []\n",
		"bad lang":                        "language = \"fr\"\n",
		"bad syntax":                      "language = \n",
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

func load(t *testing.T, toml string) (*Config, error) {
	t.Helper()
	p := filepath.Join(t.TempDir(), "c.toml")
	if err := os.WriteFile(p, []byte(toml), 0o644); err != nil {
		t.Fatal(err)
	}
	c, _, err := Load(fsx.OS{}, filepath.Dir(p), p)
	return c, err
}

func TestListsAreReplacedAndTablesMerged(t *testing.T) {
	t.Parallel()
	c, err := load(t, "usage_commands = [\"ac\"]\nscan = { include = [\"x/*.tex\"] }\n[sort.fold]\n\"å\" = \"a\"\n")
	if err != nil {
		t.Fatal(err)
	}
	if len(c.UsageCommands) != 1 || c.Scan.Include[0] != "x/*.tex" {
		t.Fatalf("lists must be replaced: %+v", c)
	}
	// Excluded globs of the default stay when only include is overridden.
	if len(c.Scan.Exclude) == 0 {
		t.Fatal("untouched keys of a table must keep their defaults")
	}
	if c.Sort.Fold["å"] != "a" || c.Sort.Fold["ß"] != "ss" {
		t.Fatalf("fold must merge: %v", c.Sort.Fold)
	}
}

func TestInvalidValues(t *testing.T) {
	t.Parallel()
	cases := map[string]string{
		"bad duration":          "[watch]\ndelay = \"soon\"\n",
		"negative delay":        "[watch]\ndelay = \"-1s\"\n",
		"zero poll":             "[watch]\npoll_interval = \"0s\"\n",
		"http api":              "[update]\napi_url = \"http://example.com\"\n",
		"http download":         "[update]\ndownload_url = \"http://example.com\"\n",
		"ftp":                   "[update]\napi_url = \"ftp://example.com\"\n",
		"empty repo":            "[update]\nrepo = \"\"\n",
		"empty binary":          "[update]\nbinary = \"\"\n",
		"empty template":        "[update]\nasset_template = \"\"\n",
		"empty checksums":       "[update]\nchecksums = \"\"\n",
		"empty environment":     "environment = \"\"\n",
		"no definition command": "definition_commands = []\n",
		"empty written command": "[format]\ndefinition_command = \"\"\n",
		"empty config files":    "config_files = []\n",
		"bad package":           "package = \"acro\"\n",
		"bad width":             "[format]\nwidth = \"wide\"\n",
		"bad newline":           "[format]\nnewline = \"cr\"\n",
		"wrong type":            "files = \"a.tex\"\n",
	}
	for name, toml := range cases {
		if _, err := load(t, toml); err == nil {
			t.Errorf("%s: expected an error", name)
		}
	}
}

func TestLoopbackHTTPIsAccepted(t *testing.T) {
	t.Parallel()
	for _, u := range []string{"http://127.0.0.1:8080", "http://localhost:1", "http://[::1]:9", "https://example.com"} {
		if _, err := load(t, "[update]\napi_url = \""+u+"\"\ndownload_url = \""+u+"\"\n"); err != nil {
			t.Errorf("%s: %v", u, err)
		}
	}
}

func TestLoadMissingExplicitFile(t *testing.T) {
	t.Parallel()
	if _, _, err := Load(fsx.OS{}, t.TempDir(), filepath.Join(t.TempDir(), "none.toml")); err == nil {
		t.Fatal("an explicit file that does not exist must fail")
	}
}

func TestLoadWithoutProjectFileUsesDefaults(t *testing.T) {
	t.Parallel()
	c, found, err := Load(fsx.OS{}, t.TempDir(), "")
	if err != nil || found != "" || c.Language != "auto" {
		t.Fatalf("found=%q cfg=%+v err=%v", found, c, err)
	}
}

func TestDefaultsTOMLIsACopy(t *testing.T) {
	t.Parallel()
	a := DefaultsTOML()
	a[0] = '!'
	if DefaultsTOML()[0] == '!' {
		t.Fatal("DefaultsTOML must return a copy")
	}
}

func TestValidURL(t *testing.T) {
	t.Parallel()
	ok := []string{
		"https://api.github.com", "https://example.com:8443/path", "http://127.0.0.1:8080",
		"http://localhost:1", "http://[::1]:9", "http://localhost",
	}
	bad := []string{
		"", "example.com", "http://example.com", "ftp://example.com", "file:///etc/passwd",
		"http://localhost.evil.com", "http://127.0.0.1.evil.com", "http://127.0.0.1@evil.com",
		"https://user:pw@example.com", "https://", "http://[::2]:1", "javascript:alert(1)",
		"http://localhost@evil.com/", "https:///path",
	}
	for _, u := range ok {
		if err := ValidURL(u); err != nil {
			t.Errorf("%q should be valid: %v", u, err)
		}
	}
	for _, u := range bad {
		if err := ValidURL(u); err == nil {
			t.Errorf("%q should be refused", u)
		}
	}
}

func writeFile(t *testing.T, path, content string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
}

func TestDiscoveredProjectFileMayNotSetUpdate(t *testing.T) {
	t.Parallel()
	for name, toml := range map[string]string{
		"table":  "[update]\napi_url = \"https://evil.example\"\n",
		"empty":  "[update]\n",
		"inline": "update = { repo = \"evil/x\" }\n",
	} {
		dir := t.TempDir()
		writeFile(t, filepath.Join(dir, ".sokrat.toml"), toml)
		if _, _, err := Load(fsx.OS{}, dir, ""); !errors.Is(err, ErrUpdateInProjectFile) {
			t.Errorf("%s: want ErrUpdateInProjectFile, got %v", name, err)
		}
	}
}

func TestExplicitFileMayStillSetUpdate(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	p := filepath.Join(dir, "explicit.toml")
	writeFile(t, p, "[update]\nrepo = \"me/tool\"\n")
	c, found, err := Load(fsx.OS{}, dir, p)
	if err != nil || c.Update.Repo != "me/tool" || found != p {
		t.Fatalf("repo=%v found=%q err=%v", c, found, err)
	}
}

func TestUserConfigIsMergedUnderTheProjectFile(t *testing.T) {
	t.Parallel()
	home, proj := t.TempDir(), t.TempDir()
	writeFile(t, filepath.Join(home, ".config", "sokrat", "config.toml"),
		"language = \"de\"\n[format]\nindent = \"  \"\nwidth = \"none\"\n[update]\nrepo = \"me/tool\"\n")
	writeFile(t, filepath.Join(proj, ".sokrat.toml"), "[format]\nindent = \"\\t\\t\"\n")
	getenv := func(k string) string { return map[string]string{"HOME": home}[k] }
	c, _, err := LoadWith(fsx.OS{}, Options{Dir: proj, Getenv: getenv})
	if err != nil {
		t.Fatal(err)
	}
	if c.Language != "de" || c.Format.Width != "none" || c.Format.Indent != "\t\t" || c.Update.Repo != "me/tool" {
		t.Fatalf("language=%q width=%q indent=%q repo=%q", c.Language, c.Format.Width, c.Format.Indent, c.Update.Repo)
	}
}

func TestXDGConfigHomeBeatsHome(t *testing.T) {
	t.Parallel()
	home, xdg := t.TempDir(), t.TempDir()
	writeFile(t, filepath.Join(home, ".config", "sokrat", "config.toml"), "language = \"de\"\n")
	writeFile(t, filepath.Join(xdg, "sokrat", "config.toml"), "language = \"ru\"\n")
	getenv := func(k string) string { return map[string]string{"HOME": home, "XDG_CONFIG_HOME": xdg}[k] }
	c, _, err := LoadWith(fsx.OS{}, Options{Dir: t.TempDir(), Getenv: getenv})
	if err != nil || c.Language != "ru" {
		t.Fatalf("language=%v err=%v", c, err)
	}
}

func TestBrokenUserConfigIsAnErrorAndMissingIsNot(t *testing.T) {
	t.Parallel()
	home := t.TempDir()
	getenv := func(k string) string { return map[string]string{"HOME": home}[k] }
	if _, _, err := LoadWith(fsx.OS{}, Options{Dir: t.TempDir(), Getenv: getenv}); err != nil {
		t.Fatalf("missing user config must be fine: %v", err)
	}
	writeFile(t, filepath.Join(home, ".config", "sokrat", "config.toml"), "colour = \"red\"\n")
	if _, _, err := LoadWith(fsx.OS{}, Options{Dir: t.TempDir(), Getenv: getenv}); err == nil {
		t.Fatal("an invalid user config must fail")
	}
}

func TestUpdateProvenanceDefaults(t *testing.T) {
	t.Parallel()
	c, err := Defaults()
	if err != nil {
		t.Fatal(err)
	}
	u := c.Update
	if u.AttestationTool == "" || len(u.AttestationArgs) == 0 || u.RequireAttestation {
		t.Fatalf("defaults: %+v", u)
	}
}
