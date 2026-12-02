// Package check finds unused, undefined and duplicate acronyms in a project.
package check

import (
	"errors"
	"path/filepath"
	"sort"
	"strconv"

	"github.com/lukassto/latex-acronym-automatic-sorter-test/internal/acronym"
	"github.com/lukassto/latex-acronym-automatic-sorter-test/internal/config"
	"github.com/lukassto/latex-acronym-automatic-sorter-test/internal/fsx"
	"github.com/lukassto/latex-acronym-automatic-sorter-test/internal/glob"
	"github.com/lukassto/latex-acronym-automatic-sorter-test/internal/usage"
)

// Finding is one problem at a place in the project.
type Finding struct {
	// Path is relative to the root, with slashes.
	Path string
	Line int
	Key  string
	// First is the place of the first definition, set for duplicates.
	First string
}

// Report is the outcome of a check.
type Report struct {
	// Defined is the number of definitions that were read.
	Defined   int
	Unused    []Finding
	Undefined []Finding
	Duplicate []Finding
}

// Clean reports whether nothing was found.
func (r *Report) Clean() bool {
	return len(r.Unused)+len(r.Undefined)+len(r.Duplicate) == 0
}

// Run scans root according to cfg.
func Run(fsys fsx.FS, cfg *config.Config, root string) (*Report, error) {
	paths, err := Discover(fsys, cfg, root)
	if err != nil {
		return nil, err
	}
	parser := acronym.NewParser(cfg.Environment, cfg.DefinitionCommands)
	scanner, err := usage.New(cfg.UsageCommands)
	if err != nil {
		return nil, err
	}
	explicit := make(map[string]bool, len(cfg.Files))
	for _, f := range cfg.Files {
		explicit[filepath.ToSlash(filepath.Clean(f))] = true
	}

	rep := &Report{}
	type def struct {
		path string
		line int
	}
	defs := map[string]def{}
	var order []string
	var uses []struct {
		usage.Use
		Path string
	}
	for _, rel := range paths {
		data, err := fsys.ReadFile(filepath.Join(root, filepath.FromSlash(rel)))
		if err != nil {
			return nil, err
		}
		src := string(data)
		doc, perr := parser.Parse(src)
		switch {
		case perr == nil:
			for _, e := range doc.Entries {
				rep.Defined++
				if first, dup := defs[e.Key]; dup {
					rep.Duplicate = append(rep.Duplicate, Finding{Path: rel, Line: e.Line, Key: e.Key, First: first.path + ":" + strconv.Itoa(first.line)})
					continue
				}
				defs[e.Key] = def{rel, e.Line}
				order = append(order, e.Key)
			}
		case errors.Is(perr, acronym.ErrNoEnvironment) && !explicit[rel]:
		default:
			var pe *acronym.ParseError
			if errors.As(perr, &pe) {
				return nil, &FileError{Path: rel, Line: pe.Line, Detail: pe.Detail}
			}
			return nil, &FileError{Path: rel, Detail: perr.Error()}
		}
		for _, u := range scanner.Scan(src) {
			uses = append(uses, struct {
				usage.Use
				Path string
			}{u, rel})
		}
	}
	used := map[string]bool{}
	for _, u := range uses {
		used[u.Key] = true
		if _, ok := defs[u.Key]; !ok {
			rep.Undefined = append(rep.Undefined, Finding{Path: u.Path, Line: u.Line, Key: u.Key})
		}
	}
	for _, k := range order {
		if !used[k] {
			rep.Unused = append(rep.Unused, Finding{Path: defs[k].path, Line: defs[k].line, Key: k})
		}
	}
	sortFindings(rep.Unused)
	sortFindings(rep.Undefined)
	sortFindings(rep.Duplicate)
	return rep, nil
}

// FileError is a parse problem in a named file.
type FileError struct {
	Path   string
	Line   int
	Detail string
}

// Error implements error.
func (e *FileError) Error() string {
	if e.Line > 0 {
		return e.Path + ":" + strconv.Itoa(e.Line) + ": " + e.Detail
	}
	return e.Path + ": " + e.Detail
}

// Discover lists the source files below root that the scan settings select,
// as slash paths relative to root.
func Discover(fsys fsx.FS, cfg *config.Config, root string) ([]string, error) {
	m, err := glob.New(cfg.Scan.Include, cfg.Scan.Exclude)
	if err != nil {
		return nil, err
	}
	var out []string
	err = fsys.Walk(root, func(p string) error {
		rel, err := filepath.Rel(root, p)
		if err != nil {
			return err
		}
		rel = filepath.ToSlash(rel)
		if m.Match(rel) {
			out = append(out, rel)
		}
		return nil
	})
	sort.Strings(out)
	return out, err
}

func sortFindings(f []Finding) {
	sort.SliceStable(f, func(i, j int) bool {
		if f[i].Path != f[j].Path {
			return f[i].Path < f[j].Path
		}
		return f[i].Line < f[j].Line
	})
}
