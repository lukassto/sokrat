package e2e

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"testing"
	"time"
)

// lockedBuffer is written by the child process and read by the test.
type lockedBuffer struct {
	mu  sync.Mutex
	buf bytes.Buffer
}

func (b *lockedBuffer) Write(p []byte) (int, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.buf.Write(p)
}

func (b *lockedBuffer) String() string {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.buf.String()
}

// waitFor polls cond until it holds or the deadline passes.
func waitFor(t *testing.T, what string, limit time.Duration, cond func() bool) {
	t.Helper()
	deadline := time.Now().Add(limit)
	for time.Now().Before(deadline) {
		if cond() {
			return
		}
		time.Sleep(25 * time.Millisecond)
	}
	t.Fatalf("timed out waiting for %s", what)
}

func TestWatchSortsAfterQuietTimeAndStopsOnInterrupt(t *testing.T) {
	t.Parallel()
	if runtime.GOOS == "windows" {
		t.Skip("signals are not portable to windows")
	}
	cfg := "[watch]\ndelay = \"300ms\"\npoll_interval = \"50ms\"\n"
	dir := project(t, map[string]string{".sokrat.toml": cfg, "abbr.tex": sortedList})
	list := filepath.Join(dir, "abbr.tex")

	cmd := exec.Command(binary, "watch", "abbr.tex")
	cmd.Dir = dir
	cmd.Env = cleanEnv(t, nil)
	out, errOut := &lockedBuffer{}, &lockedBuffer{}
	cmd.Stdout, cmd.Stderr = out, errOut
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	done := make(chan error, 1)
	go func() { done <- cmd.Wait() }()
	t.Cleanup(func() { _ = cmd.Process.Kill() })

	waitFor(t, "watch to start", 5*time.Second, func() bool {
		return strings.Contains(out.String(), "watching 1 file(s), sorting 300ms after the last change")
	})
	// Make sure the new modification time differs from the one the watcher recorded.
	later := time.Now().Add(2 * time.Second)
	write(t, list, unsortedList)
	if err := os.Chtimes(list, later, later); err != nil {
		t.Fatal(err)
	}
	waitFor(t, "the list to be sorted", 8*time.Second, func() bool { return read(t, list) == sortedList })
	waitFor(t, "the sorted message", 5*time.Second, func() bool {
		return strings.Contains(out.String(), "abbr.tex: changed, sorting in 300ms") &&
			strings.Contains(out.String(), "abbr.tex: sorted 4 entries")
	})

	// Our own write must not trigger another sort: stay quiet for a few polls.
	time.Sleep(500 * time.Millisecond)
	if n := strings.Count(out.String(), "sorted 4 entries"); n != 1 {
		t.Fatalf("sorted %d times, want once:\n%s", n, out.String())
	}

	if err := cmd.Process.Signal(os.Interrupt); err != nil {
		t.Fatal(err)
	}
	select {
	case err := <-done:
		if err != nil {
			t.Fatalf("watch exited with %v\nstderr: %s", err, errOut.String())
		}
	case <-time.After(5 * time.Second):
		t.Fatal("watch did not stop after SIGINT")
	}
	if !strings.Contains(out.String(), "stopped") {
		t.Errorf("no stopped message:\n%s", out.String())
	}
}

func TestWatchWithoutAnyListIsAUsageError(t *testing.T) {
	t.Parallel()
	dir := project(t, map[string]string{"main.tex": "text"})
	r := sokrat(t, dir, nil, "watch")
	mustCode(t, r, 2)
	mustContain(t, "stderr", r.Stderr, "no file with an acronym list found")
}
