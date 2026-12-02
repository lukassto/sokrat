// Package doctor inspects the setup of a project and reports what it found
// as data. It prints nothing: the CLI turns the results into messages.
package doctor

import (
	"errors"
	"path/filepath"
	"strconv"

	"github.com/lukassto/latex-acronym-automatic-sorter-test/internal/acronym"
	"github.com/lukassto/latex-acronym-automatic-sorter-test/internal/config"
	"github.com/lukassto/latex-acronym-automatic-sorter-test/internal/fsx"
	"github.com/lukassto/latex-acronym-automatic-sorter-test/internal/lists"
)

// Status of one check.
type Status string

// The three outcomes.
const (
	OK   Status = "ok"
	Warn Status = "warn"
	Fail Status = "fail"
)

// Result is one finished check. Check names the message key family
// ("doctor.<check>.<status>") and Args are its placeholder values.
type Result struct {
	Check  string
	Status Status
	Args   map[string]string
}

// Input is what the checks look at.
type Input struct {
	FS fsx.FS
	// Cfg is the effective configuration and ConfigPath the file it came from, empty for defaults only.
	Cfg        *config.Config
	ConfigPath string
	// Base is the directory that relative file names in the config refer to.
	Base string
	// Lang is the resolved message language.
	Lang    string
	Version string
}

// Run executes all checks in a fixed order.
func Run(in Input) []Result {
	res := []Result{configResult(in), {Check: "language", Status: OK, Args: map[string]string{"lang": in.Lang}}}
	res = append(res, versionResult(in))
	res = append(res, listResults(in)...)
	return res
}

func configResult(in Input) Result {
	if in.ConfigPath == "" {
		return Result{Check: "config", Status: Warn}
	}
	return Result{Check: "config", Status: OK, Args: map[string]string{"path": in.ConfigPath}}
}

func versionResult(in Input) Result {
	if in.Version == "dev" {
		return Result{Check: "version", Status: Warn, Args: map[string]string{"version": in.Version}}
	}
	return Result{Check: "version", Status: OK, Args: map[string]string{"version": in.Version}}
}

func listResults(in Input) []Result {
	svc := lists.New(in.FS, in.Cfg)
	targets, err := svc.Targets(in.Base, nil)
	if err != nil {
		return []Result{{Check: "scan", Status: Fail, Args: map[string]string{"error": err.Error()}}}
	}
	if len(targets) == 0 {
		return []Result{{Check: "lists", Status: Warn}}
	}
	var out []Result
	for _, p := range targets {
		rel, relErr := filepath.Rel(in.Base, p)
		if relErr != nil {
			rel = p
		}
		args := map[string]string{"path": rel}
		res, err := svc.Sort(p)
		var pe *acronym.ParseError
		switch {
		case errors.As(err, &pe):
			args["line"], args["detail"] = itoa(pe.Line), pe.Detail
			out = append(out, Result{Check: "list_parse", Status: Fail, Args: args})
		case err != nil:
			args["error"] = err.Error()
			out = append(out, Result{Check: "list_read", Status: Fail, Args: args})
		case res.Changed():
			args["count"] = itoa(res.Count)
			out = append(out, Result{Check: "list_sorted", Status: Warn, Args: args})
		default:
			args["count"] = itoa(res.Count)
			out = append(out, Result{Check: "list_sorted", Status: OK, Args: args})
		}
	}
	return out
}

func itoa(n int) string { return strconv.Itoa(n) }
