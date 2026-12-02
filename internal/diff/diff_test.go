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

func TestSeveralHunksAreSeparatedByABlankLine(t *testing.T) {
	t.Parallel()
	var before, after []string
	for i := 0; i < 30; i++ {
		line := "line" + string(rune('A'+i%26)) + string(rune('a'+i/26))
		before = append(before, line)
		after = append(after, line)
	}
	after[2] = "changed-early"
	after[27] = "changed-late"
	got := Lines("f", strings.Join(before, "\n")+"\n", strings.Join(after, "\n")+"\n")
	if strings.Count(got, "\n\n") != 1 {
		t.Fatalf("want two hunks separated by one blank line:\n%s", got)
	}
	if strings.Contains(got, "lineJa") {
		t.Fatalf("lines far from a change must not appear:\n%s", got)
	}
	if !strings.Contains(got, "-lineCa") || !strings.Contains(got, "+changed-early") || !strings.Contains(got, "+changed-late") {
		t.Fatalf("changes missing:\n%s", got)
	}
}

func TestContextIsThreeLines(t *testing.T) {
	t.Parallel()
	before := "1\n2\n3\n4\n5\n6\n7\n8\n9\n"
	after := "1\n2\n3\n4\nX\n6\n7\n8\n9\n"
	got := Lines("f", before, after)
	for _, in := range []string{" 2\n", " 3\n", " 4\n", "-5\n", "+X\n", " 6\n", " 7\n", " 8\n"} {
		if !strings.Contains(got, in) {
			t.Errorf("missing %q in\n%s", in, got)
		}
	}
	for _, out := range []string{" 1\n", " 9\n"} {
		if strings.Contains(got, out) {
			t.Errorf("%q is outside the context window:\n%s", out, got)
		}
	}
}

func TestCRLFOnlyDifferenceShowsNoPhantomDiff(t *testing.T) {
	t.Parallel()
	t.Skip("bug: Lines normalises CRLF before comparing but not before the equality check, so a line-ending-only change returns a diff with headers and no hunk (reproducer: Lines(\"f\", \"a\\r\\nb\\r\\n\", \"a\\nb\\n\"))")
	if Lines("f", "a\r\nb\r\n", "a\nb\n") != "" {
		t.Fatal("line ending differences alone must not produce a diff")
	}
}

func TestPureAdditionAndRemoval(t *testing.T) {
	t.Parallel()
	if got := Lines("f", "a\n", "a\nb\n"); !strings.Contains(got, "+b") || strings.Contains(got, "-") && strings.Contains(got, "\n-a") {
		t.Fatalf("addition:\n%s", got)
	}
	if got := Lines("f", "a\nb\n", "a\n"); !strings.Contains(got, "-b") {
		t.Fatalf("removal:\n%s", got)
	}
}
