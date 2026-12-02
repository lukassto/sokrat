package collate

import (
	"testing"

	"github.com/lukassto/latex-acronym-automatic-sorter-test/internal/acronym"
	"github.com/lukassto/latex-acronym-automatic-sorter-test/internal/config"
)

func order(t *testing.T, o Options, shorts ...string) []string {
	t.Helper()
	es := make([]acronym.Entry, len(shorts))
	for i, s := range shorts {
		es[i] = acronym.Entry{Key: "k" + s, Short: s}
	}
	New(o).Sort(es)
	out := make([]string, len(es))
	for i, e := range es {
		out[i] = e.Short
	}
	return out
}

func defaultFold(t *testing.T) map[string]string {
	t.Helper()
	cfg, err := config.Defaults()
	if err != nil {
		t.Fatal(err)
	}
	return cfg.Sort.Fold
}

func eq(a, b []string) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

func TestGermanUmlautsSortWithTheirBaseLetter(t *testing.T) {
	t.Parallel()
	got := order(t, Options{Fold: defaultFold(t)}, "Zoll", "Ärzte", "Bund", "Öl", "Ofen", "Übung")
	want := []string{"Ärzte", "Bund", "Ofen", "Öl", "Übung", "Zoll"}
	if !eq(got, want) {
		t.Fatalf("got %v want %v", got, want)
	}
}

func TestCaseInsensitiveByDefault(t *testing.T) {
	t.Parallel()
	got := order(t, Options{Fold: defaultFold(t)}, "eu", "ECoJ", "Eb")
	if want := []string{"Eb", "ECoJ", "eu"}; !eq(got, want) {
		t.Fatalf("got %v want %v", got, want)
	}
}

func TestCyrillicYoSortsAsYe(t *testing.T) {
	t.Parallel()
	got := order(t, Options{Fold: defaultFold(t)}, "ЕЭС", "ёК", "ЕС")
	if want := []string{"ёК", "ЕС", "ЕЭС"}; !eq(got, want) {
		t.Fatalf("got %v want %v", got, want)
	}
}

func TestLatexAccentSpelling(t *testing.T) {
	t.Parallel()
	got := order(t, Options{Fold: defaultFold(t)}, "Bar", `{\"A}rzte`, "Arm")
	if want := []string{"Arm", `{\"A}rzte`, "Bar"}; !eq(got, want) {
		t.Fatalf("got %v want %v", got, want)
	}
}

func TestSortIsStableAndDeterministic(t *testing.T) {
	t.Parallel()
	es := []acronym.Entry{{Key: "b", Short: "X"}, {Key: "a", Short: "X"}}
	New(Options{}).Sort(es)
	if es[0].Key != "a" {
		t.Fatalf("ties must fall back to the key: %+v", es)
	}
}

func TestByKey(t *testing.T) {
	t.Parallel()
	es := []acronym.Entry{{Key: "zz", Short: "A"}, {Key: "aa", Short: "Z"}}
	New(Options{ByKey: true}).Sort(es)
	if es[0].Key != "aa" {
		t.Fatalf("got %+v", es)
	}
}

func TestCaseSensitiveKeepsUpperBeforeLower(t *testing.T) {
	t.Parallel()
	got := order(t, Options{CaseSensitive: true}, "eu", "EU", "Eb")
	if want := []string{"EU", "Eb", "eu"}; !eq(got, want) {
		t.Fatalf("got %v want %v", got, want)
	}
}

func TestEszettSortsAsSS(t *testing.T) {
	t.Parallel()
	got := order(t, Options{Fold: map[string]string{"ß": "ss"}}, "Strasse", "Straße", "Straub", "Strand")
	// "straße" folds to "strasse" and ties with "Strasse"; the plain short form breaks the tie.
	if want := []string{"Strand", "Strasse", "Straße", "Straub"}; !eq(got, want) {
		t.Fatalf("got %v want %v", got, want)
	}
}

func TestByKeyUsesFoldToo(t *testing.T) {
	t.Parallel()
	es := []acronym.Entry{{Key: "über", Short: "A"}, {Key: "ubi", Short: "B"}, {Key: "uaa", Short: "C"}}
	New(Options{ByKey: true, Fold: map[string]string{"ü": "u"}}).Sort(es)
	if es[0].Key != "uaa" || es[1].Key != "über" || es[2].Key != "ubi" {
		t.Fatalf("got %+v", es)
	}
}

func TestLongestFoldWins(t *testing.T) {
	t.Parallel()
	c := New(Options{Fold: map[string]string{`\"`: "x", `\"a`: "a"}})
	if got := c.Key(acronym.Entry{Short: `\"ab`}); got != "ab" {
		t.Fatalf("got %q", got)
	}
}

func TestKeyStripsBracesAndSpaces(t *testing.T) {
	t.Parallel()
	if got := New(Options{}).Key(acronym.Entry{Short: " {EU} "}); got != "eu" {
		t.Fatalf("got %q", got)
	}
}

func TestSortIsIdempotent(t *testing.T) {
	t.Parallel()
	es := []acronym.Entry{{Key: "b", Short: "Ä"}, {Key: "a", Short: "a"}, {Key: "c", Short: "B"}}
	c := New(Options{Fold: map[string]string{"ä": "a"}})
	c.Sort(es)
	first := append([]acronym.Entry(nil), es...)
	c.Sort(es)
	for i := range es {
		if es[i].Key != first[i].Key {
			t.Fatalf("second sort moved %s", es[i].Key)
		}
	}
}

func FuzzKeyIsStable(f *testing.F) {
	f.Add("Ärzte")
	f.Add(`{\"A}rzte`)
	f.Add("")
	c := New(Options{Fold: map[string]string{"ä": "a", `\"a`: "a", "ß": "ss"}})
	f.Fuzz(func(t *testing.T, s string) {
		e := acronym.Entry{Short: s}
		first := c.Key(e)
		if again := c.Key(e); first != again {
			t.Fatal("key is not deterministic")
		}
		es := []acronym.Entry{{Key: "1", Short: s}, {Key: "2", Short: s + "x"}}
		c.Sort(es)
		again := append([]acronym.Entry(nil), es...)
		c.Sort(again)
		if es[0].Key != again[0].Key {
			t.Fatal("sorting twice changed the order")
		}
	})
}
