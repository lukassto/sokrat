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
