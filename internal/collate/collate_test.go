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
