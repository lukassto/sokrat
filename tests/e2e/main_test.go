// Package e2e runs the real sokrat binary the way a person does: in a
// directory with files, with flags and environment variables, reading its
// output and exit code. It builds the binary once for all tests.
package e2e

import (
	"bytes"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"syscall"
	"testing"
	"time"
)

// releaseVersion is stamped into the main test binary, so the update
// command can compare it with a fake release.
const releaseVersion = "0.0.1"

const modulePath = "github.com/lukassto/sokrat"

var (
	// binary is a build that reports releaseVersion.
	binary string
	// devBinary is a plain build that reports "dev".
	devBinary string
)

func TestMain(m *testing.M) {
	dir, err := os.MkdirTemp("", "sokrat-e2e-*")
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	code := run(m, dir)
	_ = os.RemoveAll(dir)
	os.Exit(code)
}

func run(m *testing.M, dir string) int {
	root, err := filepath.Abs(filepath.Join("..", ".."))
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 1
	}
	name := "sokrat"
	if runtime.GOOS == "windows" {
		name += ".exe"
	}
	binary = filepath.Join(dir, "release", name)
	devBinary = filepath.Join(dir, "dev", name)
	builds := []struct{ out, ldflags string }{
		{binary, "-X " + modulePath + "/internal/version.Version=" + releaseVersion},
		{devBinary, ""},
	}
	for _, b := range builds {
		cmd := exec.Command("go", "build", "-o", b.out, "-ldflags", b.ldflags, "./cmd/sokrat")
		cmd.Dir = root
		if out, err := cmd.CombinedOutput(); err != nil {
			fmt.Fprintf(os.Stderr, "build failed: %v\n%s", err, out)
			return 1
		}
	}
	return m.Run()
}

// result is what one run of the binary produced.
type result struct {
	Code   int
	Stdout string
	Stderr string
}

// sokrat runs the release build in dir with a clean environment plus extra
// KEY=VALUE pairs. HOME and the locale variables are set so that nothing from
// the developer's machine leaks in.
const (
	// execRetries bounds the attempts to start a binary that is still busy.
	execRetries = 20
	// execRetryWait is the pause between those attempts.
	execRetryWait = 25 * time.Millisecond
)

func sokrat(t *testing.T, dir string, env []string, args ...string) result {
	t.Helper()
	return runBinary(t, binary, dir, env, args...)
}

func runBinary(t *testing.T, bin, dir string, env []string, args ...string) result {
	t.Helper()
	var (
		out, errOut bytes.Buffer
		err         error
	)
	// A binary that was written a moment ago can still be open for writing in a
	// concurrently forked child, and Linux then refuses to execute it (ETXTBSY).
	// The condition clears within milliseconds, so retry a few times.
	for attempt := 0; attempt < execRetries; attempt++ {
		out.Reset()
		errOut.Reset()
		cmd := exec.Command(bin, args...)
		cmd.Dir = dir
		cmd.Env = cleanEnv(t, env)
		cmd.Stdout, cmd.Stderr = &out, &errOut
		err = cmd.Run()
		if !errors.Is(err, syscall.ETXTBSY) {
			break
		}
		time.Sleep(execRetryWait)
	}
	var exit *exec.ExitError
	code := 0
	switch {
	case errors.As(err, &exit):
		code = exit.ExitCode()
	case err != nil:
		t.Fatalf("running sokrat: %v", err)
	}
	return result{Code: code, Stdout: out.String(), Stderr: errOut.String()}
}

func cleanEnv(t *testing.T, extra []string) []string {
	t.Helper()
	env := []string{"HOME=" + t.TempDir(), "PATH=" + os.Getenv("PATH"), "LANG=C", "LC_ALL=C"}
	return append(env, extra...)
}
