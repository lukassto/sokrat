// Package config loads the sokrat configuration: embedded defaults,
// optionally overridden by a project file found upward from a directory.
package config

import (
	_ "embed" // defaults.toml is part of the binary.
	"errors"
	"fmt"
	"io/fs"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/BurntSushi/toml"

	"github.com/lukassto/latex-acronym-automatic-sorter-test/internal/fsx"
)

//go:embed defaults.toml
var defaultsTOML []byte

// Config is the whole configuration. Every field has a default.
type Config struct {
	Language           string   `toml:"language"`
	ConfigFiles        []string `toml:"config_files"`
	Package            string   `toml:"package"`
	Files              []string `toml:"files"`
	Scan               Scan     `toml:"scan"`
	Environment        string   `toml:"environment"`
	DefinitionCommands []string `toml:"definition_commands"`
	UsageCommands      []string `toml:"usage_commands"`
	Sort               Sort     `toml:"sort"`
	Format             Format   `toml:"format"`
	Update             Update   `toml:"update"`
	Watch              Watch    `toml:"watch"`
}

// Watch controls the watch command.
type Watch struct {
	// Delay is how long a file must stay unchanged before it is sorted.
	Delay time.Duration `toml:"delay"`
	// PollInterval is how often files are checked for changes.
	PollInterval time.Duration `toml:"poll_interval"`
}

// Update says where releases come from for the update command.
type Update struct {
	Repo          string `toml:"repo"`
	APIURL        string `toml:"api_url"`
	DownloadURL   string `toml:"download_url"`
	Binary        string `toml:"binary"`
	AssetTemplate string `toml:"asset_template"`
	Checksums     string `toml:"checksums"`
}

// Scan selects the sources that are read.
type Scan struct {
	Include []string `toml:"include"`
	Exclude []string `toml:"exclude"`
}

// Sort controls the order of the list.
type Sort struct {
	By            string            `toml:"by"`
	CaseSensitive bool              `toml:"case_sensitive"`
	Fold          map[string]string `toml:"fold"`
}

// Format controls how the list is written.
type Format struct {
	Indent             string `toml:"indent"`
	DefinitionCommand  string `toml:"definition_command"`
	EnvironmentOptions string `toml:"environment_options"`
	Width              string `toml:"width"`
	Newline            string `toml:"newline"`
}

// Defaults returns the built-in configuration.
func Defaults() (*Config, error) {
	return decode(defaultsTOML, &Config{}, "defaults.toml")
}

// DefaultsTOML returns the embedded defaults text.
func DefaultsTOML() []byte { return append([]byte(nil), defaultsTOML...) }

func decode(data []byte, into *Config, name string) (*Config, error) {
	md, err := toml.Decode(string(data), into)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", name, err)
	}
	if un := md.Undecoded(); len(un) > 0 {
		return nil, fmt.Errorf("%s: unknown key %q", name, un[0].String())
	}
	return into, nil
}

// Load reads the defaults and applies the file at path on top. An empty path
// means: search for the project file upward from dir. found is the path that
// was applied, empty when only defaults are in effect.
func Load(fsys fsx.FS, dir, path string) (cfg *Config, found string, err error) {
	cfg, err = Defaults()
	if err != nil {
		return nil, "", err
	}
	if path == "" {
		path = search(fsys, dir, cfg.ConfigFiles)
	}
	if path == "" {
		return cfg, "", cfg.Validate()
	}
	data, err := fsys.ReadFile(path)
	if err != nil {
		return nil, "", err
	}
	if _, err = decode(data, cfg, path); err != nil {
		return nil, "", err
	}
	return cfg, path, cfg.Validate()
}

func search(fsys fsx.FS, dir string, names []string) string {
	dir, err := filepath.Abs(dir)
	if err != nil {
		return ""
	}
	for {
		for _, name := range names {
			p := filepath.Join(dir, name)
			if _, err := fsys.ReadFile(p); err == nil {
				return p
			} else if !errors.Is(err, fs.ErrNotExist) {
				return ""
			}
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			return ""
		}
		dir = parent
	}
}

// Validate rejects values the program cannot work with.
func (c *Config) Validate() error {
	check := func(name, v string, ok ...string) error {
		for _, o := range ok {
			if v == o {
				return nil
			}
		}
		return fmt.Errorf("%s: %q is not one of %s", name, v, strings.Join(ok, ", "))
	}
	for _, e := range []error{
		check("language", c.Language, "auto", "en", "de", "ru"),
		check("package", c.Package, "acronym"),
		check("sort.by", c.Sort.By, "short", "key"),
		check("format.width", c.Format.Width, "longest", "none"),
		check("format.newline", c.Format.Newline, "auto", "lf", "crlf"),
	} {
		if e != nil {
			return e
		}
	}
	if c.Watch.Delay < 0 || c.Watch.PollInterval <= 0 {
		return errors.New("watch.delay must not be negative and watch.poll_interval must be positive")
	}
	u := c.Update
	if u.Repo == "" || u.Binary == "" || u.AssetTemplate == "" || u.Checksums == "" {
		return errors.New("update.repo, binary, asset_template and checksums must not be empty")
	}
	for _, raw := range []string{u.APIURL, u.DownloadURL} {
		if !secureURL(raw) {
			return fmt.Errorf("update: %q must be an https URL (http only for loopback)", raw)
		}
	}
	if !slices.Contains(c.DefinitionCommands, c.Format.DefinitionCommand) {
		return fmt.Errorf("format.definition_command %q must be one of definition_commands (%s), or the next run could not read what this one wrote",
			c.Format.DefinitionCommand, strings.Join(c.DefinitionCommands, ", "))
	}
	if len(c.UsageCommands) == 0 {
		return errors.New("usage_commands must not be empty: check would report every acronym as unused")
	}
	if len(c.ConfigFiles) == 0 {
		return errors.New("config_files must not be empty")
	}
	if c.Environment == "" || len(c.DefinitionCommands) == 0 || c.Format.DefinitionCommand == "" {
		return errors.New("environment, definition_commands and format.definition_command must not be empty")
	}
	return nil
}

func secureURL(raw string) bool {
	if strings.HasPrefix(raw, "https://") {
		return true
	}
	for _, p := range []string{"http://127.0.0.1", "http://localhost", "http://[::1]"} {
		if strings.HasPrefix(raw, p) {
			return true
		}
	}
	return false
}
