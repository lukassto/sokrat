// Package config loads the sokrat configuration: embedded defaults,
// optionally overridden by a project file found upward from a directory.
package config

import (
	_ "embed" // defaults.toml is part of the binary.
	"errors"
	"fmt"
	"io/fs"
	"net/url"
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
	UserConfigHome     string   `toml:"user_config_home"`
	UserConfigFile     string   `toml:"user_config_file"`
	Package            string   `toml:"package"`
	Files              []string `toml:"files"`
	Scan               Scan     `toml:"scan"`
	Environment        string   `toml:"environment"`
	DefinitionCommands []string `toml:"definition_commands"`
	UsageCommands      []string `toml:"usage_commands"`
	Sort               Sort     `toml:"sort"`
	Format             Format   `toml:"format"`
	Update             Update   `toml:"update"`
	Init               Init     `toml:"init"`
	Watch              Watch    `toml:"watch"`
}

// Watch controls the watch command.
type Watch struct {
	// Delay is how long a file must stay unchanged before it is sorted.
	Delay time.Duration `toml:"delay"`
	// PollInterval is how often files are checked for changes.
	PollInterval time.Duration `toml:"poll_interval"`
}

// Init holds what `sokrat init` writes.
type Init struct {
	// Extension is the required file name ending of the list file.
	Extension string `toml:"extension"`
	// DefaultFile is the path offered when no list is found.
	DefaultFile string `toml:"default_file"`
	// ListTemplate is the content of a new list file; <environment> is replaced.
	ListTemplate string `toml:"list_template"`
	// ConfigHeader is the comment block at the top of a new project config.
	ConfigHeader string `toml:"config_header"`
}

// Update says where releases come from for the update command.
type Update struct {
	Repo          string `toml:"repo"`
	APIURL        string `toml:"api_url"`
	DownloadURL   string `toml:"download_url"`
	Binary        string `toml:"binary"`
	AssetTemplate string `toml:"asset_template"`
	Checksums     string `toml:"checksums"`
	// AttestationTool is the program that verifies build provenance.
	AttestationTool string `toml:"attestation_tool"`
	// AttestationArgs are its arguments; {file}, {repo} and {version} are filled in.
	AttestationArgs []string `toml:"attestation_args"`
	// RequireAttestation turns a missing AttestationTool into an error.
	RequireAttestation bool `toml:"require_attestation"`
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

// ErrUpdateInProjectFile means a config file found by the upward search sets
// the [update] table. That table decides where binaries are downloaded from,
// so an untrusted project must not control it.
var ErrUpdateInProjectFile = errors.New("the [update] table is not allowed in a discovered project config")

// Options says where to look for configuration files.
type Options struct {
	// Dir is where the upward search for the project file starts.
	Dir string
	// Path names a config file explicitly (from --config or SOKRAT_CONFIG).
	// An explicit file may set [update]; a discovered one may not.
	Path string
	// Getenv looks up environment variables (XDG_CONFIG_HOME and HOME). Nil means no user config.
	Getenv func(string) string
}

// Load reads the defaults and applies the project file on top, without a
// user-level config. See [LoadWith].
func Load(fsys fsx.FS, dir, path string) (cfg *Config, found string, err error) {
	return LoadWith(fsys, Options{Dir: dir, Path: path})
}

// LoadWith reads the defaults, then the user-level config, then the explicit
// or discovered project file. found is the project file that was applied,
// empty when there is none.
func LoadWith(fsys fsx.FS, o Options) (cfg *Config, found string, err error) {
	cfg, err = Defaults()
	if err != nil {
		return nil, "", err
	}
	if user := userConfigPath(cfg, o.Getenv); user != "" {
		if data, rerr := fsys.ReadFile(user); rerr == nil {
			if _, err = decode(data, cfg, user); err != nil {
				return nil, "", err
			}
		} else if !errors.Is(rerr, fs.ErrNotExist) {
			return nil, "", rerr
		}
	}
	path, explicit := o.Path, o.Path != ""
	if !explicit {
		path = search(fsys, o.Dir, cfg.ConfigFiles)
	}
	if path == "" {
		return cfg, "", cfg.Validate()
	}
	data, err := fsys.ReadFile(path)
	if err != nil {
		return nil, "", err
	}
	md, err := toml.Decode(string(data), cfg)
	if err != nil {
		return nil, "", fmt.Errorf("%s: %w", path, err)
	}
	if un := md.Undecoded(); len(un) > 0 {
		return nil, "", fmt.Errorf("%s: unknown key %q", path, un[0].String())
	}
	if !explicit && md.IsDefined("update") {
		return nil, "", fmt.Errorf("%s: %w", path, ErrUpdateInProjectFile)
	}
	return cfg, path, cfg.Validate()
}

// UserConfigHint returns where the user-level config lives, for messages.
func UserConfigHint(cfg *Config) string {
	return filepath.Join(cfg.UserConfigHome, cfg.UserConfigFile)
}

func userConfigPath(cfg *Config, getenv func(string) string) string {
	if getenv == nil || cfg.UserConfigFile == "" {
		return ""
	}
	if xdg := getenv("XDG_CONFIG_HOME"); xdg != "" {
		return filepath.Join(xdg, cfg.UserConfigFile)
	}
	if home := getenv("HOME"); home != "" {
		return filepath.Join(home, cfg.UserConfigHome, cfg.UserConfigFile)
	}
	return ""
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
	if u.Repo == "" || u.Binary == "" || u.AssetTemplate == "" || u.Checksums == "" || u.AttestationTool == "" || len(u.AttestationArgs) == 0 {
		return errors.New("update.repo, binary, asset_template, checksums, attestation_tool and attestation_args must not be empty")
	}
	for _, raw := range []string{u.APIURL, u.DownloadURL} {
		if err := ValidURL(raw); err != nil {
			return fmt.Errorf("update: %w", err)
		}
	}
	if !slices.Contains(c.DefinitionCommands, c.Format.DefinitionCommand) {
		return fmt.Errorf("format.definition_command %q must be one of definition_commands (%s), or the next run could not read what this one wrote",
			c.Format.DefinitionCommand, strings.Join(c.DefinitionCommands, ", "))
	}
	if len(c.UsageCommands) == 0 {
		return errors.New("usage_commands must not be empty: check would report every acronym as unused")
	}
	if err := c.Init.validate(); err != nil {
		return err
	}
	if len(c.ConfigFiles) == 0 {
		return errors.New("config_files must not be empty")
	}
	if c.Environment == "" || len(c.DefinitionCommands) == 0 || c.Format.DefinitionCommand == "" {
		return errors.New("environment, definition_commands and format.definition_command must not be empty")
	}
	return nil
}

// loopbackHosts are the only hosts that may use plain http. This is a
// security invariant, not a preference, so it is not configurable.
var loopbackHosts = map[string]bool{"127.0.0.1": true, "localhost": true, "::1": true}

// ValidURL accepts an https URL with a host, or an http URL whose host is
// exactly a loopback name. User info, other schemes and empty hosts are refused.
func ValidURL(raw string) error {
	u, err := url.Parse(raw)
	if err != nil {
		return fmt.Errorf("%q: %w", raw, err)
	}
	switch {
	case u.Host == "" || u.Hostname() == "":
		return fmt.Errorf("%q has no host", raw)
	case u.User != nil:
		return fmt.Errorf("%q must not contain user info", raw)
	case u.Scheme == "https":
		return nil
	case u.Scheme == "http" && loopbackHosts[u.Hostname()]:
		return nil
	}
	return fmt.Errorf("%q must be an https URL (http only for loopback)", raw)
}

func (i Init) validate() error {
	if !strings.HasPrefix(i.Extension, ".") || len(i.Extension) < 2 {
		return errors.New("init.extension must start with a dot, for example \".tex\"")
	}
	if !strings.HasSuffix(i.DefaultFile, i.Extension) {
		return errors.New("init.default_file must end with init.extension")
	}
	if !strings.Contains(i.ListTemplate, EnvironmentPlaceholder) {
		return errors.New("init.list_template must contain " + EnvironmentPlaceholder)
	}
	if i.ConfigHeader == "" {
		return errors.New("init.config_header must not be empty")
	}
	return nil
}

// EnvironmentPlaceholder is replaced by the environment name in init.list_template.
const EnvironmentPlaceholder = "<environment>"
