package lists

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
)

func TestValidateEntry(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name             string
		key, short, long string
		field, reason    string // empty means valid
	}{
		{"plain", "eu", "EU", "European Union", "", ""},
		{"escaped percent", "x", "X", `50\% off`, "", ""},
		{"braced short with bracket", "k", "{x]}", "L", "", ""},
		{"empty key", "", "E", "e", "key", ReasonEmpty},
		{"blank key", "  ", "E", "e", "key", ReasonEmpty},
		{"comma in key", "k,2", "K", "k", "key", ReasonSeparator},
		{"space in key", "k 2", "K", "k", "key", ReasonSeparator},
		{"newline in key", "k\n2", "K", "k", "key", ReasonNewline},
		{"brace in key", "p{", "P", "p", "key", ReasonUnbalanced},
		{"newline in short", "k", "A\nB", "l", "short", ReasonNewline},
		{"closing bracket in short", "k", "P]", "l", "short", ReasonUnbalanced},
		{"unbalanced brace in long", "k", "K", "a { b", "long", ReasonUnbalanced},
		{"extra closing brace in long", "k", "K", "a } b", "long", ReasonUnbalanced},
		{"bare percent in long", "x", "X", "50% off", "long", ReasonPercent},
	}
	for _, c := range cases {
		err := validateEntry(c.key, c.short, c.long)
		var ie *InvalidEntryError
		switch {
		case c.field == "" && err != nil:
			t.Errorf("%s: unexpected %v", c.name, err)
		case c.field != "" && (!errors.As(err, &ie) || ie.Field != c.field || ie.Reason != c.reason):
			t.Errorf("%s: got %v want %s/%s", c.name, err, c.field, c.reason)
		}
	}
}

func TestAddRejectsInvalidEntryWithoutTouchingTheFile(t *testing.T) {
	t.Parallel()
	p := filepath.Join(t.TempDir(), "a.tex")
	src := "\\begin{acronym}\n\t\\acro{a}[A]{Ay}\n\\end{acronym}\n"
	if err := os.WriteFile(p, []byte(src), 0o644); err != nil {
		t.Fatal(err)
	}
	var ie *InvalidEntryError
	if _, err := service(t).Add(p, "p%", "P}", "a { b"); !errors.As(err, &ie) {
		t.Fatalf("want InvalidEntryError, got %v", err)
	}
	if b, _ := os.ReadFile(p); string(b) != src {
		t.Fatalf("file changed: %q", b)
	}
}

func TestAddedEntryReadsBack(t *testing.T) {
	t.Parallel()
	p := filepath.Join(t.TempDir(), "a.tex")
	if err := os.WriteFile(p, []byte("\\begin{acronym}\n\t\\acro{a}[A]{Ay}\n\\end{acronym}\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	res, err := service(t).Add(p, "b", "B", `Bee {\"u}ber 50\%`)
	if err != nil || res.Count != 2 {
		t.Fatalf("res=%+v err=%v", res, err)
	}
}
