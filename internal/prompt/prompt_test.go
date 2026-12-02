package prompt

import (
	"bytes"
	"os"
	"strings"
	"testing"
)

func TestAskReturnsTheAnswerOrTheDefault(t *testing.T) {
	t.Parallel()
	cases := []struct{ name, input, want string }{
		{"answer", "chapters/a.tex\n", "chapters/a.tex"},
		{"spaces trimmed", "  a.tex  \n", "a.tex"},
		{"empty line", "\n", "def.tex"},
		{"end of input", "", "def.tex"},
		{"answer without newline", "a.tex", "a.tex"},
	}
	for _, c := range cases {
		var out bytes.Buffer
		p := New(strings.NewReader(c.input), &out, true)
		got, err := p.Ask("Path: ", "def.tex")
		if err != nil || got != c.want {
			t.Errorf("%s: got %q err %v", c.name, got, err)
		}
		if out.String() != "Path: " {
			t.Errorf("%s: question printed as %q", c.name, out.String())
		}
	}
}

func TestInteractiveFollowsTheTerminalFlag(t *testing.T) {
	t.Parallel()
	if New(strings.NewReader(""), &bytes.Buffer{}, false).Interactive() {
		t.Fatal("not a terminal must not be interactive")
	}
	if !New(strings.NewReader(""), &bytes.Buffer{}, true).Interactive() {
		t.Fatal("a terminal must be interactive")
	}
}

func TestDevNullIsNotATerminal(t *testing.T) {
	t.Parallel()
	f, err := os.Open(os.DevNull)
	if err != nil {
		t.Skip("no /dev/null")
	}
	defer func() { _ = f.Close() }()
	if IsTerminal(f) {
		t.Fatal("/dev/null is a character device but not a terminal")
	}
}
