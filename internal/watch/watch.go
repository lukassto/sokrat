// Package watch sorts acronym files after they have been quiet for a while.
// It polls modification times, so it needs no operating system hooks and no
// extra dependency, and it runs only while the command is in the foreground.
package watch

import (
	"context"
	"time"

	"github.com/lukassto/latex-acronym-automatic-sorter-test/internal/fsx"
	"github.com/lukassto/latex-acronym-automatic-sorter-test/internal/lists"
)

// Kind of event.
type Kind string

// Event kinds.
const (
	// Started is sent once with the number of watched files.
	Started Kind = "started"
	// Changed means a file changed and the wait began or restarted.
	Changed Kind = "changed"
	// Sorted means a file was rewritten.
	Sorted Kind = "sorted"
	// Unchanged means the wait ended and the file was already in order.
	Unchanged Kind = "unchanged"
	// Failed means the file could not be read or parsed; the next change retries.
	Failed Kind = "failed"
)

// Event reports progress to the caller.
type Event struct {
	Kind  Kind
	Path  string
	Count int
	Err   error
}

// Clock is time as the watcher sees it.
type Clock interface {
	Now() time.Time
	// Sleep waits for d or until ctx ends, in which case it returns the context error.
	Sleep(ctx context.Context, d time.Duration) error
}

// Options are the timings.
type Options struct {
	Delay time.Duration
	Poll  time.Duration
}

// Run watches files until ctx ends and returns the context error.
func Run(ctx context.Context, fsys fsx.FS, svc *lists.Service, clock Clock, files []string, o Options, emit func(Event)) error {
	seen := make(map[string]fsx.Info, len(files))
	for _, f := range files {
		if info, err := fsys.Stat(f); err == nil {
			seen[f] = info
		}
	}
	emit(Event{Kind: Started, Count: len(files)})
	due := map[string]time.Time{}
	for {
		if err := clock.Sleep(ctx, o.Poll); err != nil {
			return err
		}
		now := clock.Now()
		for _, f := range files {
			info, err := fsys.Stat(f)
			if err != nil || info == seen[f] {
				continue
			}
			seen[f] = info
			due[f] = now.Add(o.Delay)
			emit(Event{Kind: Changed, Path: f})
		}
		for _, f := range files {
			at, ok := due[f]
			if !ok || now.Before(at) {
				continue
			}
			delete(due, f)
			sortOne(fsys, svc, f, seen, emit)
		}
	}
}

func sortOne(fsys fsx.FS, svc *lists.Service, f string, seen map[string]fsx.Info, emit func(Event)) {
	before, statErr := fsys.Stat(f)
	res, err := svc.Sort(f)
	if err != nil {
		emit(Event{Kind: Failed, Path: f, Err: err})
		return
	}
	if !res.Changed() {
		emit(Event{Kind: Unchanged, Path: f, Count: res.Count})
		return
	}
	// The person may have saved while we were sorting. Writing now would throw
	// that save away, so skip: seen still holds the old stat, the next poll
	// sees the change and starts a new wait.
	if now, err := fsys.Stat(f); statErr != nil || err != nil || now != before {
		return
	}
	if err := svc.Write(res); err != nil {
		emit(Event{Kind: Failed, Path: f, Err: err})
		return
	}
	// Our own write must not count as a change by the user.
	if info, err := fsys.Stat(f); err == nil {
		seen[f] = info
	}
	emit(Event{Kind: Sorted, Path: f, Count: res.Count})
}

// RealClock uses the system clock.
type RealClock struct{}

// Now implements Clock.
func (RealClock) Now() time.Time { return time.Now() }

// Sleep implements Clock.
func (RealClock) Sleep(ctx context.Context, d time.Duration) error {
	t := time.NewTimer(d)
	defer t.Stop()
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-t.C:
		return nil
	}
}
