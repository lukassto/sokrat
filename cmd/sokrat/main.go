// Command sokrat sorts and checks the acronym list of a LaTeX project.
package main

import (
	"context"
	"errors"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"runtime"
	"syscall"
	"time"

	"github.com/lukassto/latex-acronym-automatic-sorter-test/internal/cli"
	"github.com/lukassto/latex-acronym-automatic-sorter-test/internal/config"
	"github.com/lukassto/latex-acronym-automatic-sorter-test/internal/fsx"
	"github.com/lukassto/latex-acronym-automatic-sorter-test/internal/prompt"
	"github.com/lukassto/latex-acronym-automatic-sorter-test/internal/update"
	"github.com/lukassto/latex-acronym-automatic-sorter-test/internal/watch"
)

// httpTimeout bounds every request of the update command.
const httpTimeout = 60 * time.Second

// maxRedirects bounds how many redirects the update client follows.
const maxRedirects = 5

// safeRedirect refuses redirects that leave https (except to loopback).
func safeRedirect(req *http.Request, via []*http.Request) error {
	if len(via) >= maxRedirects {
		return errors.New("too many redirects")
	}
	return config.ValidURL(req.URL.String())
}

func main() {
	cwd, err := os.Getwd()
	if err != nil {
		cwd = "."
	}
	exe, err := os.Executable()
	if err == nil {
		if resolved, rerr := filepath.EvalSymlinks(exe); rerr == nil {
			exe = resolved
		}
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	code := cli.Run(cli.Env{
		Args:   os.Args[1:],
		Getenv: os.Getenv,
		Stdout: os.Stdout,
		Stderr: os.Stderr,
		FS:     fsx.OS{},
		Cwd:    cwd,
		HTTP:   &http.Client{Timeout: httpTimeout, CheckRedirect: safeRedirect},
		Exec:   update.OSExec{},
		OS:     runtime.GOOS,
		Arch:   runtime.GOARCH,
		Exe:    exe,
		Ctx:    ctx,
		Prompt: prompt.New(os.Stdin, os.Stdout, prompt.IsTerminal(os.Stdin)),
		Clock:  watch.RealClock{},
	})
	stop()
	os.Exit(code)
}
