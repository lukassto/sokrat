// Package initproj sets a LaTeX project up for sokrat: it makes sure the
// acronym list file exists and writes the project config that names it.
package initproj

import (
	"bytes"
	"errors"
	"fmt"
	"io/fs"
	"path/filepath"
	"strings"

	"github.com/BurntSushi/toml"

	"github.com/lukassto/latex-acronym-automatic-sorter-test/internal/acronym"
	"github.com/lukassto/latex-acronym-automatic-sorter-test/internal/config"
	"github.com/lukassto/latex-acronym-automatic-sorter-test/internal/fsx"
	"github.com/lukassto/latex-acronym-automatic-sorter-test/internal/lists"
)

// Errors the caller maps to messages and exit codes.
var (
	// ErrConfigExists means a project config is already there.
	ErrConfigExists = errors.New("config exists")
	// ErrOutside means the list path leaves the working directory.
	ErrOutside = errors.New("path outside the working directory")
	// ErrExtension means the list file has the wrong ending.
	ErrExtension = errors.New("wrong file extension")
	// ErrNotAList means the file exists but has no acronym environment.
	ErrNotAList = errors.New("file has no acronym environment")
	// ErrIsDir means the path names a directory.
	ErrIsDir = errors.New("path is a directory")
)

// Options are the choices of one init run.
type Options struct {
	// Cwd is the directory that is set up.
	Cwd string
	// File is the list file, relative to Cwd or absolute.
	File string
	// Lang is written as the language key when not empty.
	Lang  string
	Force bool
}

// Result says what happened.
type Result struct {
	// List and Config are absolute paths.
	List   string
	Config string
	// Created is true when the list file did not exist before.
	Created bool
	// Entries is the number of entries of an existing list.
	Entries int
}

// Service creates files according to a configuration.
type Service struct {
	fs  fsx.FS
	cfg *config.Config
}

// New returns a service.
func New(fsys fsx.FS, cfg *config.Config) *Service { return &Service{fs: fsys, cfg: cfg} }

// Suggest returns the lists already in the project (relative to cwd, sorted)
// and the path to offer when there are none.
func (s *Service) Suggest(cwd string) (found []string, def string, err error) {
	targets, err := lists.New(s.fs, s.cfg).Targets(cwd, nil)
	if err != nil {
		return nil, "", err
	}
	for _, t := range targets {
		if r, rerr := filepath.Rel(cwd, t); rerr == nil {
			found = append(found, r)
		}
	}
	return found, s.cfg.Init.DefaultFile, nil
}

// Run checks everything first and only then writes, so a refusal leaves the
// project untouched.
func (s *Service) Run(o Options) (Result, error) {
	cfgPath := filepath.Join(o.Cwd, s.cfg.ConfigFiles[0])
	if !o.Force {
		for _, name := range s.cfg.ConfigFiles {
			p := filepath.Join(o.Cwd, name)
			if _, err := s.fs.Stat(p); err == nil {
				return Result{Config: p}, fmt.Errorf("%w: %s", ErrConfigExists, p)
			}
		}
	}
	list, rel, err := s.resolve(o)
	if err != nil {
		return Result{}, err
	}
	res := Result{List: list, Config: cfgPath}
	existing, err := s.fs.ReadFile(list)
	switch {
	case err == nil:
		doc, perr := acronym.NewParser(s.cfg.Environment, s.cfg.DefinitionCommands).Parse(string(existing))
		if errors.Is(perr, acronym.ErrNoEnvironment) {
			return res, fmt.Errorf("%w: %s", ErrNotAList, list)
		}
		if perr != nil {
			return res, perr
		}
		res.Entries = len(doc.Entries)
	case errors.Is(err, fs.ErrNotExist):
		res.Created = true
	default:
		return res, err
	}
	if res.Created {
		if err := s.fs.MkdirAll(filepath.Dir(list)); err != nil {
			return res, err
		}
		tpl := strings.ReplaceAll(s.cfg.Init.ListTemplate, config.EnvironmentPlaceholder, s.cfg.Environment)
		if err := s.fs.WriteFile(list, []byte(tpl)); err != nil {
			return res, err
		}
	}
	text, err := s.configText(rel, o.Lang)
	if err != nil {
		return res, err
	}
	return res, s.fs.WriteFile(cfgPath, []byte(text))
}

// resolve turns the user's path into an absolute one and a slash path
// relative to cwd for the config.
func (s *Service) resolve(o Options) (abs, rel string, err error) {
	p := filepath.Clean(o.File)
	if !filepath.IsAbs(p) {
		p = filepath.Join(o.Cwd, p)
	}
	r, err := filepath.Rel(o.Cwd, p)
	if err != nil || r == ".." || strings.HasPrefix(r, ".."+string(filepath.Separator)) {
		if !o.Force {
			return "", "", fmt.Errorf("%w: %s", ErrOutside, o.File)
		}
		r = p
	}
	if !strings.HasSuffix(p, s.cfg.Init.Extension) {
		return "", "", fmt.Errorf("%w: %s", ErrExtension, o.File)
	}
	if info, serr := s.fs.Stat(p); serr == nil && info.IsDir {
		return "", "", fmt.Errorf("%w: %s", ErrIsDir, o.File)
	}
	return p, filepath.ToSlash(r), nil
}

func (s *Service) configText(rel, lang string) (string, error) {
	var body struct {
		Language string   `toml:"language,omitempty"`
		Files    []string `toml:"files"`
	}
	body.Language, body.Files = lang, []string{rel}
	var buf bytes.Buffer
	if err := toml.NewEncoder(&buf).Encode(body); err != nil {
		return "", err
	}
	return strings.TrimLeft(s.cfg.Init.ConfigHeader, "\n") + "\n" + buf.String(), nil
}
