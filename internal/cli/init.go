package cli

import (
	"errors"
	"fmt"
	"strings"

	"github.com/lukassto/latex-acronym-automatic-sorter-test/internal/initproj"
)

// initProject sets the project in the working directory up. The list file comes from
// --file, else from the answer to a question (on a terminal), else from what
// is already in the project, else from the configured default with --yes.
func (a *app) initProject(file, lang string, yes, force bool) int {
	svc := initproj.New(a.env.FS, a.cfg)
	found, def, err := svc.Suggest(a.env.Cwd)
	if err != nil {
		return a.fail(err, "")
	}
	if len(found) > 1 {
		fmt.Fprintln(a.env.Stdout, a.msg.Text("init.found_many", "count", itoa(len(found)), "path", found[0]))
	}
	if len(found) > 0 {
		def = found[0]
	}
	if file == "" {
		switch {
		case !yes && a.env.Prompt != nil && a.env.Prompt.Interactive():
			answer, err := a.env.Prompt.Ask(a.msg.Text("init.prompt_file", "default", def), def)
			if err != nil {
				return a.fail(err, "")
			}
			file = answer
		case len(found) > 0 || yes:
			file = def
		default:
			fmt.Fprintln(a.env.Stderr, a.msg.Text("err.init_no_file"))
			return ExitUsage
		}
	}
	res, err := svc.Run(initproj.Options{Cwd: a.env.Cwd, File: file, Lang: langFlag(lang), Force: force})
	if err != nil {
		return a.failInit(err, file, res.Config)
	}
	if res.Created {
		fmt.Fprintln(a.env.Stdout, a.msg.Text("init.created_list", "path", a.rel(res.List)))
	} else {
		fmt.Fprintln(a.env.Stdout, a.msg.Text("init.using_list", "path", a.rel(res.List), "count", itoa(res.Entries)))
	}
	fmt.Fprintln(a.env.Stdout, a.msg.Text("init.wrote_config", "path", a.rel(res.Config)))
	fmt.Fprintln(a.env.Stdout, a.msg.Text("init.next", "path", a.rel(res.List)))
	return ExitOK
}

// langFlag returns the language only when the person chose one explicitly.
func langFlag(lang string) string { return strings.TrimSpace(lang) }

// failInit maps init errors to messages and exit codes.
func (a *app) failInit(err error, file, cfgPath string) int {
	out := a.env.Stderr
	switch {
	case errors.Is(err, initproj.ErrConfigExists):
		fmt.Fprintln(out, a.msg.Text("err.init_config_exists", "path", a.rel(cfgPath)))
		return ExitUsage
	case errors.Is(err, initproj.ErrOutside):
		fmt.Fprintln(out, a.msg.Text("err.init_outside", "path", file))
		return ExitUsage
	case errors.Is(err, initproj.ErrExtension):
		fmt.Fprintln(out, a.msg.Text("err.init_extension", "path", file, "extension", a.cfg.Init.Extension))
		return ExitUsage
	case errors.Is(err, initproj.ErrIsDir):
		fmt.Fprintln(out, a.msg.Text("err.init_dir", "path", file))
		return ExitUsage
	case errors.Is(err, initproj.ErrNotAList):
		fmt.Fprintln(out, a.msg.Text("err.init_not_list", "path", file))
		return ExitIO
	}
	return a.fail(err, file)
}
