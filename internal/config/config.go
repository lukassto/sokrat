// Package config loads the sokrat configuration: embedded defaults,
// optionally overridden by a project file found upward from a directory.
package config

import (
	"bytes"
	_ "embed" // defaults.yml is part of the binary.
	"errors"
	"fmt"
	"io"
	"io/fs"
	"path/filepath"
	"strings"
	"time"

	"go.yaml.in/yaml/v3"

	"github.com/lukassto/latex-acronym-automatic-sorter-test/internal/fsx"
)

//go:embed defaults.yml
var defaultsYAML []byte

// Config is the whole configuration. Every field has a default.
type Config struct {
	Language           string   `yaml:"language"`
	ConfigFile         string   `yaml:"config_file"`
	Package            string   `yaml:"package"`
	Files              []string `yaml:"files"`
	Scan               Scan     `yaml:"scan"`
	Environment        string   `yaml:"environment"`
	DefinitionCommands []string `yaml:"definition_commands"`
	UsageCommands      []string `yaml:"usage_commands"`
	Sort               Sort     `yaml:"sort"`
	Format             Format   `yaml:"format"`
	Update             Update   `yaml:"update"`
	Watch              Watch    `yaml:"watch"`
}

// Watch controls the watch command.
type Watch struct {
	// Delay is how long a file must stay unchanged before it is sorted.
	Delay time.Duration `yaml:"delay"`
	// PollInterval is how often files are checked for changes.
	PollInterval time.Duration `yaml:"poll_interval"`
}

// Update says where releases come from for the update command.
type Update struct {
	Repo          string `yaml:"repo"`
	APIURL        string `yaml:"api_url"`
	DownloadURL   string `yaml:"download_url"`
	Binary        string `yaml:"binary"`
	AssetTemplate string `yaml:"asset_template"`
	Checksums     string `yaml:"checksums"`
}

// Scan selects the sources that are read.
type Scan struct {
	Include []string `yaml:"include"`
	Exclude []string `yaml:"exclude"`
}

// Sort controls the order of the list.
type Sort struct {
	By            string            `yaml:"by"`
	CaseSensitive bool              `yaml:"case_sensitive"`
	Fold          map[string]string `yaml:"fold"`
}

// Format controls how the list is written.
type Format struct {
	Indent             string `yaml:"indent"`
	DefinitionCommand  string `yaml:"definition_command"`
	EnvironmentOptions string `yaml:"environment_options"`
	Width              string `yaml:"width"`
	Newline            string `yaml:"newline"`
}

// Defaults returns the built-in configuration.
func Defaults() (*Config, error) {
	return decode(defaultsYAML, &Config{}, "defaults.yml")
}

// DefaultsYAML returns the embedded defaults text.
func DefaultsYAML() []byte { return append([]byte(nil), defaultsYAML...) }

func decode(data []byte, into *Config, name string) (*Config, error) {
	dec := yaml.NewDecoder(bytes.NewReader(data))
	dec.KnownFields(true)
	if err := dec.Decode(into); err != nil && !errors.Is(err, io.EOF) {
		return nil, fmt.Errorf("%s: %w", name, err)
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
		path = search(fsys, dir, cfg.ConfigFile)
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

func search(fsys fsx.FS, dir, name string) string {
	dir, err := filepath.Abs(dir)
	if err != nil {
		return ""
	}
	for {
		p := filepath.Join(dir, name)
		if _, err := fsys.ReadFile(p); err == nil {
			return p
		} else if !errors.Is(err, fs.ErrNotExist) {
			return ""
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
