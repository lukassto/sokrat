package watch

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/lukassto/latex-acronym-automatic-sorter-test/internal/config"
	"github.com/lukassto/latex-acronym-automatic-sorter-test/internal/fsx"
	"github.com/lukassto/latex-acronym-automatic-sorter-test/internal/lists"
)

// fakeClock advances virtual time and runs a hook at every tick, so a test
// can edit files "while time passes". It cancels the context after maxTicks.
type fakeClock struct {
	now      time.Time
	tick     int
	maxTicks int
	cancel   context.CancelFunc
	onTick   func(tick int)
}

func (c *fakeClock) Now() time.Time { return c.now }

func (c *fakeClock) Sleep(ctx context.Context, d time.Duration) error {
	c.tick++
	if c.tick > c.maxTicks {
		c.cancel()
		return ctx.Err()
	}
	c.now = c.now.Add(d)
	if c.onTick != nil {
		c.onTick(c.tick)
	}
	return nil
}

const (
	unsorted = "\\begin{acronym}[B]\n\t\\acro{b}[B]{Bee}\n\t\\acro{a}[A]{Ay}\n\\end{acronym}\n"
	ordered  = "\\begin{acronym}[A]\n\t\\acro{a}[A]{Ay}\n\t\\acro{b}[B]{Bee}\n\\end{acronym}\n"
)

func setup(t *testing.T) (string, *lists.Service) {
	t.Helper()
	cfg, err := config.Defaults()
	if err != nil {
		t.Fatal(err)
	}
	p := filepath.Join(t.TempDir(), "a.tex")
	if err := os.WriteFile(p, []byte(ordered), 0o644); err != nil {
		t.Fatal(err)
	}
	return p, lists.New(fsx.OS{}, cfg)
}

func edit(t *testing.T, p, content string, tick int) {
	t.Helper()
	if err := os.WriteFile(p, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
	// Different mtimes even on coarse file systems.
	at := time.Unix(1_700_000_000+int64(tick), 0)
	if err := os.Chtimes(p, at, at); err != nil {
		t.Fatal(err)
	}
}

func run(t *testing.T, p string, svc *lists.Service, maxTicks int, onTick func(int)) []Event {
	t.Helper()
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	clock := &fakeClock{now: time.Unix(0, 0), maxTicks: maxTicks, cancel: cancel, onTick: onTick}
	var events []Event
	err := Run(ctx, fsx.OS{}, svc, clock, []string{p}, Options{Delay: 5 * time.Second, Poll: time.Second},
		func(e Event) { events = append(events, e) })
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("Run returned %v", err)
	}
	return events
}

func kinds(ev []Event) []Kind {
	out := make([]Kind, len(ev))
	for i, e := range ev {
		out[i] = e.Kind
	}
	return out
}

func TestSortsOnlyAfterTheQuietTime(t *testing.T) {
	t.Parallel()
	p, svc := setup(t)
	ev := run(t, p, svc, 12, func(tick int) {
		if tick == 2 {
			edit(t, p, unsorted, tick)
		}
	})
	want := []Kind{Started, Changed, Sorted}
	if got := kinds(ev); len(got) != 3 || got[0] != want[0] || got[1] != want[1] || got[2] != want[2] {
		t.Fatalf("events %v", got)
	}
	if b, _ := os.ReadFile(p); string(b) != ordered {
		t.Fatalf("file:\n%s", b)
	}
}

func TestEachChangeRestartsTheWait(t *testing.T) {
	t.Parallel()
	p, svc := setup(t)
	// Edits at ticks 2 and 6 are less than the 5 s delay apart: one sort, after tick 6+5.
	var sortedAt int
	ev := run(t, p, svc, 20, func(tick int) {
		if tick == 2 || tick == 6 {
			edit(t, p, unsorted, tick)
		}
	})
	n := 0
	for _, e := range ev {
		if e.Kind == Sorted {
			n++
		}
	}
	if n != 1 {
		t.Fatalf("want one sort, events %v (sorted at %d)", kinds(ev), sortedAt)
	}
}

func TestOwnWriteDoesNotTriggerAgainAndBrokenFileIsReported(t *testing.T) {
	t.Parallel()
	p, svc := setup(t)
	ev := run(t, p, svc, 30, func(tick int) {
		switch tick {
		case 2:
			edit(t, p, unsorted, tick)
		case 15:
			edit(t, p, "\\begin{acronym}\nstray\n\\end{acronym}\n", tick)
		}
	})
	got := kinds(ev)
	counts := map[Kind]int{}
	for _, k := range got {
		counts[k]++
	}
	if counts[Sorted] != 1 || counts[Failed] != 1 || counts[Changed] != 2 {
		t.Fatalf("events %v", got)
	}
}

func runFiles(t *testing.T, files []string, svc *lists.Service, maxTicks int, onTick func(int)) []Event {
	t.Helper()
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	clock := &fakeClock{now: time.Unix(0, 0), maxTicks: maxTicks, cancel: cancel, onTick: onTick}
	var events []Event
	err := Run(ctx, fsx.OS{}, svc, clock, files, Options{Delay: 5 * time.Second, Poll: time.Second},
		func(e Event) { events = append(events, e) })
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("Run returned %v", err)
	}
	return events
}

func count(ev []Event, k Kind) int {
	n := 0
	for _, e := range ev {
		if e.Kind == k {
			n++
		}
	}
	return n
}

func TestUntouchedFileProducesOnlyStarted(t *testing.T) {
	t.Parallel()
	p, svc := setup(t)
	ev := runFiles(t, []string{p}, svc, 20, nil)
	if got := kinds(ev); len(got) != 1 || got[0] != Started || ev[0].Count != 1 {
		t.Fatalf("events %v", got)
	}
}

func TestAlreadySortedChangeIsReportedUnchanged(t *testing.T) {
	t.Parallel()
	p, svc := setup(t)
	ev := runFiles(t, []string{p}, svc, 12, func(tick int) {
		if tick == 2 {
			edit(t, p, ordered, tick) // same content, new mtime
		}
	})
	if count(ev, Changed) != 1 || count(ev, Unchanged) != 1 || count(ev, Sorted) != 0 {
		t.Fatalf("events %v", kinds(ev))
	}
}

func TestTwoFilesAreIndependent(t *testing.T) {
	t.Parallel()
	p1, svc := setup(t)
	p2 := filepath.Join(t.TempDir(), "b.tex")
	if err := os.WriteFile(p2, []byte(ordered), 0o644); err != nil {
		t.Fatal(err)
	}
	ev := runFiles(t, []string{p1, p2}, svc, 14, func(tick int) {
		if tick == 2 {
			edit(t, p1, unsorted, tick)
		}
	})
	sortedPaths := map[string]bool{}
	for _, e := range ev {
		if e.Kind == Sorted {
			sortedPaths[e.Path] = true
		}
	}
	if len(sortedPaths) != 1 || !sortedPaths[p1] {
		t.Fatalf("only the edited file may be sorted: %v", sortedPaths)
	}
	if b, _ := os.ReadFile(p2); string(b) != ordered {
		t.Fatal("the untouched file was rewritten")
	}
}

func TestRemovedAndRecreatedFileIsPickedUpAgain(t *testing.T) {
	t.Parallel()
	p, svc := setup(t)
	ev := runFiles(t, []string{p}, svc, 25, func(tick int) {
		switch tick {
		case 2:
			if err := os.Remove(p); err != nil {
				t.Fatal(err)
			}
		case 6:
			edit(t, p, unsorted, tick)
		}
	})
	if count(ev, Sorted) != 1 {
		t.Fatalf("events %v", kinds(ev))
	}
	if b, _ := os.ReadFile(p); string(b) != ordered {
		t.Fatalf("file:\n%s", b)
	}
}

func TestMissingFileAtStartIsWatchedWhenItAppears(t *testing.T) {
	t.Parallel()
	p, svc := setup(t)
	if err := os.Remove(p); err != nil {
		t.Fatal(err)
	}
	ev := runFiles(t, []string{p}, svc, 15, func(tick int) {
		if tick == 3 {
			edit(t, p, unsorted, tick)
		}
	})
	if count(ev, Sorted) != 1 {
		t.Fatalf("events %v", kinds(ev))
	}
}

func TestRealClockSleepStopsOnCancel(t *testing.T) {
	t.Parallel()
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if err := (RealClock{}).Sleep(ctx, time.Hour); !errors.Is(err, context.Canceled) {
		t.Fatalf("got %v", err)
	}
	if err := (RealClock{}).Sleep(context.Background(), time.Millisecond); err != nil {
		t.Fatal(err)
	}
	if (RealClock{}).Now().IsZero() {
		t.Fatal("Now is zero")
	}
}
