// Package lists applies the configured sorting and layout to acronym files.
package lists

import (
	"errors"
	"fmt"
	"path/filepath"

	"github.com/lukassto/latex-acronym-automatic-sorter-test/internal/acronym"
	"github.com/lukassto/latex-acronym-automatic-sorter-test/internal/check"
	"github.com/lukassto/latex-acronym-automatic-sorter-test/internal/collate"
	"github.com/lukassto/latex-acronym-automatic-sorter-test/internal/config"
	"github.com/lukassto/latex-acronym-automatic-sorter-test/internal/fsx"
)

// ErrDuplicateKey means an added key already exists.
var ErrDuplicateKey = errors.New("duplicate key")

// ErrWouldCorrupt means the rendered list did not read back as written, so
// nothing was written.
var ErrWouldCorrupt = errors.New("the new list would not read back correctly")

// Result describes one processed file.
type Result struct {
	Path   string
	Before string
	After  string
	Count  int
}

// Changed reports whether processing altered the text.
func (r Result) Changed() bool { return r.Before != r.After }

// Service sorts and edits acronym files.
type Service struct {
	fs       fsx.FS
	cfg      *config.Config
	parser   *acronym.Parser
	collator *collate.Collator
	layout   acronym.Layout
}

// New builds a service from a configuration.
func New(fsys fsx.FS, cfg *config.Config) *Service {
	nl := map[string]string{"lf": "\n", "crlf": "\r\n"}[cfg.Format.Newline]
	return &Service{
		fs:     fsys,
		cfg:    cfg,
		parser: acronym.NewParser(cfg.Environment, cfg.DefinitionCommands),
		collator: collate.New(collate.Options{
			Fold:          cfg.Sort.Fold,
			CaseSensitive: cfg.Sort.CaseSensitive,
			ByKey:         cfg.Sort.By == "key",
		}),
		layout: acronym.Layout{
			Indent:       cfg.Format.Indent,
			Command:      cfg.Format.DefinitionCommand,
			Options:      cfg.Format.EnvironmentOptions,
			WidthLongest: cfg.Format.Width == "longest",
			Newline:      nl,
		},
	}
}

// Targets returns the files to work on: the given ones, else "files" from the
// config, else every scanned file below root that has an acronym environment.
func (s *Service) Targets(root string, given []string) ([]string, error) {
	if len(given) > 0 {
		return absolute(root, given), nil
	}
	if len(s.cfg.Files) > 0 {
		return absolute(root, s.cfg.Files), nil
	}
	all, err := check.Discover(s.fs, s.cfg, root)
	if err != nil {
		return nil, err
	}
	var out []string
	for _, rel := range all {
		p := filepath.Join(root, filepath.FromSlash(rel))
		data, err := s.fs.ReadFile(p)
		if err != nil {
			return nil, err
		}
		// A file with a broken list is still a target: it must fail loudly, not vanish.
		if _, err := s.parser.Parse(string(data)); !errors.Is(err, acronym.ErrNoEnvironment) {
			out = append(out, p)
		}
	}
	return out, nil
}

// Sort computes the sorted text of a file without writing it.
func (s *Service) Sort(path string) (Result, error) {
	doc, src, err := s.load(path)
	if err != nil {
		return Result{}, err
	}
	s.collator.Sort(doc.Entries)
	return Result{Path: path, Before: src, After: acronym.Render(doc, s.layout), Count: len(doc.Entries)}, nil
}

// Add computes the text of a file with one more entry, sorted.
func (s *Service) Add(path, key, short, long string) (Result, error) {
	if err := validateEntry(key, short, long); err != nil {
		return Result{}, err
	}
	doc, src, err := s.load(path)
	if err != nil {
		return Result{}, err
	}
	for _, e := range doc.Entries {
		if e.Key == key {
			return Result{}, fmt.Errorf("%w: %s", ErrDuplicateKey, key)
		}
	}
	doc.Entries = append(doc.Entries, acronym.Entry{
		Key: key, Short: short, HasShort: true, Long: long, Command: s.cfg.Format.DefinitionCommand,
	})
	s.collator.Sort(doc.Entries)
	out := acronym.Render(doc, s.layout)
	if err := s.readsBack(out, doc.Entries, key, short, long); err != nil {
		return Result{}, err
	}
	return Result{Path: path, Before: src, After: out, Count: len(doc.Entries)}, nil
}

// readsBack parses the rendered text again and checks that the list has the
// same entries and that the new one kept its exact text.
func (s *Service) readsBack(text string, want []acronym.Entry, key, short, long string) error {
	doc, err := s.parser.Parse(text)
	if err != nil || len(doc.Entries) != len(want) {
		return ErrWouldCorrupt
	}
	for _, e := range doc.Entries {
		if e.Key == key && (e.Short != short || e.Long != long) {
			return ErrWouldCorrupt
		}
	}
	return nil
}

// Write stores the result of Sort or Add.
func (s *Service) Write(r Result) error { return s.fs.WriteFile(r.Path, []byte(r.After)) }

func (s *Service) load(path string) (*acronym.Document, string, error) {
	data, err := s.fs.ReadFile(path)
	if err != nil {
		return nil, "", err
	}
	doc, err := s.parser.Parse(string(data))
	return doc, string(data), err
}

// absolute resolves relative paths against root.
func absolute(root string, paths []string) []string {
	out := make([]string, len(paths))
	for i, p := range paths {
		if filepath.IsAbs(p) {
			out[i] = p
		} else {
			out[i] = filepath.Join(root, p)
		}
	}
	return out
}
