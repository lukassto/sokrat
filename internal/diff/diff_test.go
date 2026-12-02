package diff

import (
	"strings"
	"testing"
)

func TestLines(t *testing.T) {
	t.Parallel()
	if Lines("f", "a\nb\n", "a\nb\n") != "" {
		t.Fatal("equal texts must give an empty diff")
	}
	got := Lines("f", "a\nb\nc\n", "a\nc\nb\n")
	for _, want := range []string{"--- f", "+++ f", " a", "-b", "+b"} {
		if !strings.Contains(got, want) {
			t.Errorf("missing %q in\n%s", want, got)
		}
	}
}
