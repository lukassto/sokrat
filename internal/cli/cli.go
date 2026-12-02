// Package cli is the command line adapter: it parses flags, calls the
// services and prints messages from the catalog. It holds no wording itself.
package cli

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"io/fs"
	"path/filepath"
	"slices"
	"time"

	"github.com/BurntSushi/toml"

	"github.com/lukassto/latex-acronym-automatic-sorter-test/internal/acronym"
	"github.com/lukassto/latex-acronym-automatic-sorter-test/internal/check"
	"github.com/lukassto/latex-acronym-automatic-sorter-test/internal/config"
	"github.com/lukassto/latex-acronym-automatic-sorter-test/internal/diff"
	"github.com/lukassto/latex-acronym-automatic-sorter-test/internal/doctor"
	"github.com/lukassto/latex-acronym-automatic-sorter-test/internal/fsx"
	"github.com/lukassto/latex-acronym-automatic-sorter-test/internal/lists"
	"github.com/lukassto/latex-acronym-automatic-sorter-test/internal/messages"
	"github.com/lukassto/latex-acronym-automatic-sorter-test/internal/prompt"
	"github.com/lukassto/latex-acronym-automatic-sorter-test/internal/update"
	"github.com/lukassto/latex-acronym-automatic-sorter-test/internal/version"
	"github.com/lukassto/latex-acronym-automatic-sorter-test/internal/watch"
)

// Exit codes, documented in docs/reference/exit-codes.md.
const (
	ExitOK       = 0
	ExitFindings = 1
	ExitUsage    = 2
	ExitIO       = 3
)

// Env is everything the CLI needs from the outside.
type Env struct {
	Args   []string
	Getenv func(string) string
	Stdout io.Writer
	Stderr io.Writer
	FS     fsx.FS
	// Cwd is the working directory.
	Cwd string
	// Ctx ends the watch command, Clock is its time source.
	Ctx   context.Context
	Clock watch.Clock
	// Prompt asks questions for the init command.
	Prompt prompt.Prompter
	// HTTP, OS, Arch and Exe serve the update command.
	HTTP update.HTTP
	// Exec runs the provenance tool of the update command.
	Exec update.Exec
	OS   string
	Arch string
	Exe  string
}

type app struct {
	env Env
	// found is the config file in use, empty for defaults.
	found string
	lang  string
	// base is the directory of the config file, else the working directory.
	base string
	cfg  *config.Config
	msg  messages.Messages
}

type common struct {
	configPath string
	lang       string
}

// Run executes one command line and returns the exit code.
func Run(env Env) int {
	a := &app{env: env}
	english, _ := messages.New("en")
	a.msg = english
	if len(env.Args) == 0 {
		fmt.Fprintln(env.Stderr, a.msg.Text("cli.usage.main"))
		return ExitUsage
	}
	args, lead := leadingGlobals(env.Args)
	if len(args) == 0 {
		fmt.Fprintln(env.Stderr, a.msg.Text("cli.usage.main"))
		return ExitUsage
	}
	cmd, rest := args[0], append(slices.Clone(lead), args[1:]...)
	switch cmd {
	case "-h", "--help", "help":
		fmt.Fprintln(env.Stdout, a.msg.Text("cli.usage.main"))
		return ExitOK
	case "sort", "add", "check", "config", "version", "doctor", "update", "watch", "init":
	default:
		fmt.Fprintln(env.Stderr, a.msg.Text("err.unknown_command", "name", cmd))
		return ExitUsage
	}

	fset := flag.NewFlagSet(cmd, flag.ContinueOnError)
	fset.SetOutput(io.Discard)
	var c common
	fset.StringVar(&c.configPath, "config", env.Getenv("SOKRAT_CONFIG"), a.msg.Text("cli.flag.config"))
	fset.StringVar(&c.lang, "lang", "", a.msg.Text("cli.flag.lang"))
	var (
		checkOnly, showDiff, updateCheck bool
		yes, force                       bool
		file, root                       string
		delay                            time.Duration
		delaySet                         bool
	)
	switch cmd {
	case "sort":
		fset.BoolVar(&checkOnly, "check", false, a.msg.Text("cli.flag.check"))
		fset.BoolVar(&showDiff, "diff", false, a.msg.Text("cli.flag.diff"))
	case "add":
		fset.StringVar(&file, "file", "", a.msg.Text("cli.flag.file"))
	case "init":
		fset.StringVar(&file, "file", "", a.msg.Text("cli.flag.init_file"))
		fset.BoolVar(&yes, "yes", false, a.msg.Text("cli.flag.yes"))
		fset.BoolVar(&force, "force", false, a.msg.Text("cli.flag.force"))
	case "watch":
		fset.DurationVar(&delay, "delay", -1, a.msg.Text("cli.flag.delay"))
	case "update":
		fset.BoolVar(&updateCheck, "check", false, a.msg.Text("cli.flag.update_check"))
	case "check":
		fset.StringVar(&root, "root", env.Cwd, a.msg.Text("cli.flag.root"))
	}
	if err := fset.Parse(rest); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			fmt.Fprintln(env.Stdout, a.msg.Text("cli.usage."+cmd))
			return ExitOK
		}
		fmt.Fprintln(env.Stderr, err)
		fmt.Fprintln(env.Stderr, a.msg.Text("cli.usage."+cmd))
		return ExitUsage
	}

	cfg, found, err := config.LoadWith(env.FS, config.Options{Dir: env.Cwd, Path: c.configPath, Getenv: env.Getenv})
	if err != nil {
		// The config could not be read, so only the flag and the environment can pick the language.
		if cat, lerr := messages.New(messages.Resolve(c.lang, "", env.Getenv)); lerr == nil {
			a.msg = cat
		}
		if errors.Is(err, config.ErrUpdateInProjectFile) {
			def, _ := config.Defaults()
			fmt.Fprintln(env.Stderr, a.msg.Text("err.update_in_project", "error", err.Error(), "user", config.UserConfigHint(def)))
			return ExitUsage
		}
		fmt.Fprintln(env.Stderr, a.msg.Text("err.config", "error", err.Error()))
		return ExitUsage
	}
	a.cfg = cfg
	a.found = found
	a.base = env.Cwd
	if found != "" {
		a.base = filepath.Dir(found)
	}
	lang := messages.Resolve(c.lang, cfg.Language, env.Getenv)
	cat, err := messages.New(lang)
	if err != nil {
		fmt.Fprintln(env.Stderr, a.msg.Text("err.bad_lang", "lang", lang))
		return ExitUsage
	}
	a.msg = cat
	a.lang = lang

	fset.Visit(func(f *flag.Flag) { delaySet = delaySet || f.Name == "delay" })
	args = fset.Args()
	switch cmd {
	case "sort":
		return a.sort(args, checkOnly, showDiff)
	case "add":
		if len(args) != 3 {
			fmt.Fprintln(env.Stderr, a.msg.Text("err.missing_args"))
			fmt.Fprintln(env.Stderr, a.msg.Text("cli.usage.add"))
			return ExitUsage
		}
		return a.add(file, args[0], args[1], args[2])
	case "check":
		return a.check(root)
	case "watch":
		if delaySet && delay < 0 {
			fmt.Fprintln(env.Stderr, a.msg.Text("err.negative_delay", "value", delay.String()))
			return ExitUsage
		}
		return a.watch(args, delay, delaySet)
	case "init":
		return a.initProject(file, c.lang, yes, force)
	case "doctor":
		return a.doctor()
	case "update":
		return a.update(updateCheck)
	case "config":
		if err := toml.NewEncoder(env.Stdout).Encode(cfg); err != nil {
			fmt.Fprintln(env.Stderr, a.msg.Text("err.write", "path", "config", "error", err.Error()))
			return ExitIO
		}
		return ExitOK
	default:
		fmt.Fprintln(env.Stdout, a.msg.Text("version.line",
			"version", version.Version, "commit", version.Commit, "date", version.Date))
		return ExitOK
	}
}

func (a *app) sort(files []string, checkOnly, showDiff bool) int {
	svc := lists.New(a.env.FS, a.cfg)
	targets, err := svc.Targets(a.base, a.givenPaths(files))
	if err != nil {
		return a.fail(err, "")
	}
	if len(targets) == 0 {
		fmt.Fprintln(a.env.Stderr, a.msg.Text("err.no_files"))
		return ExitUsage
	}
	code := ExitOK
	for _, p := range targets {
		res, err := svc.Sort(p)
		if err != nil {
			return a.fail(err, p)
		}
		switch {
		case !res.Changed():
			fmt.Fprintln(a.env.Stdout, a.msg.Text("sort.unchanged", "path", a.rel(p), "count", itoa(res.Count)))
		case checkOnly || showDiff:
			code = ExitFindings
			fmt.Fprintln(a.env.Stdout, a.msg.Text("sort.unsorted", "path", a.rel(p)))
			if showDiff {
				if d := diff.Lines(a.rel(p), res.Before, res.After); d != "" {
					fmt.Fprint(a.env.Stdout, d)
				} else {
					// Only the line endings differ, a line diff has nothing to show.
					fmt.Fprintln(a.env.Stdout, a.msg.Text("sort.newline_only"))
				}
			}
		default:
			if err := svc.Write(res); err != nil {
				return a.fail(err, p)
			}
			fmt.Fprintln(a.env.Stdout, a.msg.Text("sort.done", "path", a.rel(p), "count", itoa(res.Count)))
		}
	}
	return code
}

func (a *app) add(file, key, short, long string) int {
	svc := lists.New(a.env.FS, a.cfg)
	targets, err := svc.Targets(a.base, a.givenPaths(nonEmpty(file)))
	if err != nil {
		return a.fail(err, "")
	}
	if len(targets) != 1 {
		fmt.Fprintln(a.env.Stderr, a.msg.Text("err.no_files"))
		return ExitUsage
	}
	res, err := svc.Add(targets[0], key, short, long)
	if err != nil {
		return a.fail(err, targets[0])
	}
	if err := svc.Write(res); err != nil {
		return a.fail(err, targets[0])
	}
	fmt.Fprintln(a.env.Stdout, a.msg.Text("add.done", "path", a.rel(res.Path), "key", key, "short", short, "count", itoa(res.Count)))
	return ExitOK
}

func (a *app) check(root string) int {
	rep, err := check.Run(a.env.FS, a.cfg, root, a.base)
	if err != nil {
		return a.fail(err, root)
	}
	for _, f := range rep.Duplicate {
		fmt.Fprintln(a.env.Stdout, a.msg.Text("check.duplicate", "path", f.Path, "line", itoa(f.Line), "key", f.Key, "first", f.First))
	}
	for _, f := range rep.Undefined {
		fmt.Fprintln(a.env.Stdout, a.msg.Text("check.undefined", "path", f.Path, "line", itoa(f.Line), "key", f.Key))
	}
	for _, f := range rep.Unused {
		fmt.Fprintln(a.env.Stdout, a.msg.Text("check.unused", "path", f.Path, "line", itoa(f.Line), "key", f.Key))
	}
	if rep.Clean() {
		fmt.Fprintln(a.env.Stdout, a.msg.Text("check.ok", "count", itoa(rep.Defined)))
		return ExitOK
	}
	fmt.Fprintln(a.env.Stderr, a.msg.Text("check.summary",
		"unused", itoa(len(rep.Unused)), "undefined", itoa(len(rep.Undefined)), "duplicate", itoa(len(rep.Duplicate))))
	return ExitFindings
}

// fail prints the error in the user's language and picks the exit code.
func (a *app) fail(err error, path string) int {
	var (
		pe *acronym.ParseError
		fe *check.FileError
		ie *lists.InvalidEntryError
	)
	switch {
	case errors.As(err, &pe):
		fmt.Fprintln(a.env.Stderr, a.msg.Text("err.parse", "path", a.rel(path), "line", itoa(pe.Line), "detail", pe.Detail))
		return ExitIO
	case errors.As(err, &fe):
		fmt.Fprintln(a.env.Stderr, a.msg.Text("err.parse", "path", fe.Path, "line", itoa(fe.Line), "detail", fe.Detail))
		return ExitIO
	case errors.Is(err, acronym.ErrNoEnvironment):
		fmt.Fprintln(a.env.Stderr, a.msg.Text("err.no_environment", "path", a.rel(path)))
		return ExitIO
	case errors.Is(err, lists.ErrDuplicateKey):
		fmt.Fprintln(a.env.Stderr, a.msg.Text("err.duplicate_key", "path", a.rel(path), "key", keyOf(err)))
		return ExitUsage
	case errors.As(err, &ie):
		fmt.Fprintln(a.env.Stderr, a.msg.Text("err.invalid_entry", "field", a.msg.Text("entry.field."+ie.Field), "reason", a.msg.Text("entry.reason."+ie.Reason)))
		return ExitUsage
	case errors.Is(err, lists.ErrWouldCorrupt):
		fmt.Fprintln(a.env.Stderr, a.msg.Text("err.would_corrupt", "path", a.rel(path)))
		return ExitIO
	case isWriteError(err):
		fmt.Fprintln(a.env.Stderr, a.msg.Text("err.write", "path", a.rel(path), "error", err.Error()))
		return ExitIO
	case errors.Is(err, fs.ErrNotExist) || errors.Is(err, fs.ErrPermission):
		fmt.Fprintln(a.env.Stderr, a.msg.Text("err.read", "path", a.rel(path), "error", err.Error()))
		return ExitIO
	default:
		fmt.Fprintln(a.env.Stderr, a.msg.Text("err.write", "path", a.rel(path), "error", err.Error()))
		return ExitIO
	}
}

func (a *app) doctor() int {
	results := doctor.Run(doctor.Input{
		FS: a.env.FS, Cfg: a.cfg, ConfigPath: a.rel(a.found), Base: a.base, Lang: a.lang, Version: version.Version,
	})
	counts := map[doctor.Status]int{}
	for _, r := range results {
		counts[r.Status]++
		kv := make([]string, 0, 2*len(r.Args))
		for k, v := range r.Args {
			kv = append(kv, k, v)
		}
		line := a.msg.Text("doctor.label."+string(r.Status)) + " " + a.msg.Text("doctor."+r.Check+"."+string(r.Status), kv...)
		fmt.Fprintln(a.env.Stdout, line)
	}
	fmt.Fprintln(a.env.Stdout, a.msg.Text("doctor.summary",
		"ok", itoa(counts[doctor.OK]), "warn", itoa(counts[doctor.Warn]), "fail", itoa(counts[doctor.Fail])))
	switch {
	case counts[doctor.Fail] > 0:
		return ExitIO
	case counts[doctor.Warn] > 0:
		return ExitFindings
	}
	return ExitOK
}

func (a *app) update(checkOnly bool) int {
	u := &update.Updater{
		Cfg: a.cfg.Update, HTTP: a.env.HTTP, OS: a.env.OS, Arch: a.env.Arch, Current: version.Version, Exe: a.env.Exe, Exec: a.env.Exec,
	}
	st, err := u.Check()
	switch {
	case errors.Is(err, update.ErrUnknownVersion):
		fmt.Fprintln(a.env.Stderr, a.msg.Text("update.unknown_version", "version", version.Version, "latest", st.Latest))
		return ExitFindings
	case err != nil:
		fmt.Fprintln(a.env.Stderr, a.msg.Text("update.failed", "error", err.Error()))
		return ExitIO
	case !st.Newer:
		fmt.Fprintln(a.env.Stdout, a.msg.Text("update.current", "version", st.Current))
		return ExitOK
	case checkOnly:
		fmt.Fprintln(a.env.Stdout, a.msg.Text("update.available", "current", st.Current, "latest", st.Latest))
		return ExitFindings
	}
	fmt.Fprintln(a.env.Stdout, a.msg.Text("update.source", "host", sourceHost(a.cfg.Update.DownloadURL), "repo", a.cfg.Update.Repo, "latest", st.Latest))
	out, err := u.Apply(st)
	switch {
	case errors.Is(err, update.ErrChecksum):
		fmt.Fprintln(a.env.Stderr, a.msg.Text("update.checksum", "latest", st.Latest))
		return ExitIO
	case errors.Is(err, update.ErrNoAsset):
		fmt.Fprintln(a.env.Stderr, a.msg.Text("update.no_asset", "os", a.env.OS, "arch", a.env.Arch))
		return ExitIO
	case errors.Is(err, update.ErrAttestation):
		fmt.Fprintln(a.env.Stderr, a.msg.Text("update.attestation_failed", "error", err.Error()))
		return ExitIO
	case errors.Is(err, update.ErrNoAttestationTool):
		fmt.Fprintln(a.env.Stderr, a.msg.Text("update.no_attestation_tool", "tool", a.cfg.Update.AttestationTool))
		return ExitIO
	case err != nil:
		fmt.Fprintln(a.env.Stderr, a.msg.Text("update.failed", "error", err.Error()))
		return ExitIO
	}
	if out.Attested {
		fmt.Fprintln(a.env.Stdout, a.msg.Text("update.verified", "tool", a.cfg.Update.AttestationTool))
	} else {
		fmt.Fprintln(a.env.Stderr, a.msg.Text("update.unverified", "tool", a.cfg.Update.AttestationTool))
	}
	fmt.Fprintln(a.env.Stdout, a.msg.Text("update.done", "current", st.Current, "latest", st.Latest, "path", a.env.Exe))
	return ExitOK
}

func (a *app) watch(files []string, delay time.Duration, delaySet bool) int {
	svc := lists.New(a.env.FS, a.cfg)
	targets, err := svc.Targets(a.base, a.givenPaths(files))
	if err != nil {
		return a.fail(err, "")
	}
	if len(targets) == 0 {
		fmt.Fprintln(a.env.Stderr, a.msg.Text("err.no_files"))
		return ExitUsage
	}
	opts := watch.Options{Delay: a.cfg.Watch.Delay, Poll: a.cfg.Watch.PollInterval}
	if delaySet {
		opts.Delay = delay
	}
	emit := func(e watch.Event) {
		path := a.rel(e.Path)
		switch e.Kind {
		case watch.Started:
			fmt.Fprintln(a.env.Stdout, a.msg.Text("watch.started", "count", itoa(e.Count), "delay", opts.Delay.String()))
		case watch.Changed:
			fmt.Fprintln(a.env.Stdout, a.msg.Text("watch.changed", "path", path, "delay", opts.Delay.String()))
		case watch.Sorted:
			fmt.Fprintln(a.env.Stdout, a.msg.Text("sort.done", "path", path, "count", itoa(e.Count)))
		case watch.Unchanged:
			fmt.Fprintln(a.env.Stdout, a.msg.Text("sort.unchanged", "path", path, "count", itoa(e.Count)))
		case watch.Failed:
			fmt.Fprintln(a.env.Stderr, a.msg.Text("watch.failed", "path", path, "error", e.Err.Error()))
		}
	}
	err = watch.Run(a.env.Ctx, a.env.FS, svc, a.env.Clock, targets, opts, emit)
	fmt.Fprintln(a.env.Stdout, a.msg.Text("watch.stopped"))
	if errors.Is(err, context.Canceled) {
		return ExitOK
	}
	return ExitIO
}
