package glob

import "testing"

func TestMatch(t *testing.T) {
	t.Parallel()
	m, err := New([]string{"**/*.tex"}, []string{"**/build/**", "**/*.bak.tex"})
	if err != nil {
		t.Fatal(err)
	}
	for path, want := range map[string]bool{
		"main.tex":            true,
		"chapters/a/b.tex":    true,
		"build/main.tex":      false,
		"x/build/y/z.tex":     false,
		"old.bak.tex":         false,
		"readme.md":           false,
		"chapters/a/b.tex.md": false,
	} {
		if got := m.Match(path); got != want {
			t.Errorf("%s: got %v want %v", path, got, want)
		}
	}
}

func FuzzNewNeverPanics(f *testing.F) {
	f.Add("**/*.tex", "a/b.tex")
	f.Add("[", "x")
	f.Add("", "")
	f.Fuzz(func(t *testing.T, pattern, path string) {
		m, err := New([]string{pattern}, []string{pattern})
		if err != nil {
			t.Skip()
		}
		// Included and excluded by the same pattern means nothing matches.
		if m.Match(path) {
			t.Fatalf("%q matched %q although it is also excluded", pattern, path)
		}
	})
}

func TestPatternSemantics(t *testing.T) {
	t.Parallel()
	cases := []struct {
		pattern, path string
		want          bool
	}{
		{"*.tex", "a.tex", true},
		{"*.tex", "d/a.tex", false},
		{"**/*.tex", "a.tex", true},
		{"a/**", "a/b/c", true},
		{"a?.tex", "ab.tex", true},
		{"a?.tex", "a/.tex", false},
		{"a.b", "axb", false},
		{"(x)+", "(x)+", true},
	}
	for _, c := range cases {
		m, err := New([]string{c.pattern}, nil)
		if err != nil {
			t.Fatal(err)
		}
		if got := m.Match(c.path); got != c.want {
			t.Errorf("%s vs %s: got %v want %v", c.pattern, c.path, got, c.want)
		}
	}
}

func TestNoIncludePatternMatchesNothing(t *testing.T) {
	t.Parallel()
	m, _ := New(nil, nil)
	if m.Match("a.tex") {
		t.Fatal("without include patterns nothing is selected")
	}
}
