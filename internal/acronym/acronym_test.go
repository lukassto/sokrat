package acronym

import (
	"errors"
	"strings"
	"testing"
)

func parser() *Parser { return NewParser("acronym", []string{"acro", "newacro", "acrodef"}) }

const sample = "\\chapter*{List}\n\\begin{acronym}[EU]\\itemsep0pt\n" +
	"\t% the union\n\t\\acro{eu}[EU]{European Union} % trailing\n" +
	"\t\\acro{ecoj}[ECoJ]{European Court of {Justice}}\n\\end{acronym}\n"

func TestParseAndRenderRoundTrip(t *testing.T) {
	t.Parallel()
	doc, err := parser().Parse(sample)
	if err != nil {
		t.Fatal(err)
	}
	if len(doc.Entries) != 2 || doc.Entries[1].Long != "European Court of {Justice}" {
		t.Fatalf("entries: %+v", doc.Entries)
	}
	if got := doc.Entries[0]; got.Leading[0] != "% the union" || got.Trailing != "% trailing" || got.Line != 4 {
		t.Fatalf("first entry: %+v", got)
	}
	out := Render(doc, Layout{Indent: "\t", Command: "acro"})
	// Width stays as in the file when WidthLongest is off.
	if out != sample {
		t.Fatalf("round trip changed the text:\n%s", out)
	}
}

func TestRenderSetsLongestWidthAndKeepsOptions(t *testing.T) {
	t.Parallel()
	doc, _ := parser().Parse(sample)
	out := Render(doc, Layout{Indent: "  ", Command: "acro", WidthLongest: true})
	if !strings.Contains(out, "\\begin{acronym}[ECoJ]\\itemsep0pt\n") || !strings.Contains(out, "  \\acro{eu}") {
		t.Fatalf("unexpected output:\n%s", out)
	}
}

func TestRenderConfiguredOptionsOnlyWhenFileHasNone(t *testing.T) {
	t.Parallel()
	doc, _ := parser().Parse("\\begin{acronym}\n\\acro{a}[A]{Alpha}\n\\end{acronym}\n")
	out := Render(doc, Layout{Command: "acro", WidthLongest: true, Options: `\itemsep0pt`})
	if !strings.HasPrefix(out, "\\begin{acronym}[A]\\itemsep0pt\n") {
		t.Fatalf("got %q", out)
	}
}

func TestParseKeepsCRLF(t *testing.T) {
	t.Parallel()
	src := strings.ReplaceAll(sample, "\n", "\r\n")
	doc, err := parser().Parse(src)
	if err != nil {
		t.Fatal(err)
	}
	if got := Render(doc, Layout{Indent: "\t", Command: "acro"}); got != src {
		t.Fatalf("crlf not preserved: %q", got)
	}
}

func TestParseWithoutShortForm(t *testing.T) {
	t.Parallel()
	doc, err := parser().Parse("\\begin{acronym}\n\\acro{eu}{European Union}\n\\end{acronym}\n")
	if err != nil {
		t.Fatal(err)
	}
	if e := doc.Entries[0]; e.Short != "eu" || e.HasShort {
		t.Fatalf("entry: %+v", e)
	}
}

func TestParseErrors(t *testing.T) {
	t.Parallel()
	cases := map[string]string{
		"stray text":      "\\begin{acronym}\nhello\n\\end{acronym}\n",
		"unknown command": "\\begin{acronym}\n\\foo{a}\n\\end{acronym}\n",
		"unbalanced long": "\\begin{acronym}\n\\acro{a}[A]{Alpha\n\\end{acronym}\n",
		"missing end":     "\\begin{acronym}\n\\acro{a}[A]{Alpha}\n",
		"orphan comment":  "\\begin{acronym}\n\\acro{a}[A]{Alpha}\n% lost\n\\end{acronym}\n",
		"missing key":     "\\begin{acronym}\n\\acro\n\\end{acronym}\n",
	}
	for name, src := range cases {
		if _, err := parser().Parse(src); err == nil {
			t.Errorf("%s: expected an error", name)
		} else if !errors.As(err, new(*ParseError)) {
			t.Errorf("%s: want ParseError, got %T", name, err)
		}
	}
}

func TestParseNoEnvironment(t *testing.T) {
	t.Parallel()
	for _, src := range []string{"plain text", "% \\begin{acronym}\n"} {
		if _, err := parser().Parse(src); !errors.Is(err, ErrNoEnvironment) {
			t.Errorf("%q: got %v", src, err)
		}
	}
}

func FuzzParse(f *testing.F) {
	f.Add(sample)
	f.Add("\\begin{acronym}\n\\acro{a}[\n")
	f.Fuzz(func(t *testing.T, src string) {
		doc, err := parser().Parse(src)
		if err != nil {
			return
		}
		// Whatever parses must render and parse again to the same entries.
		again, err := parser().Parse(Render(doc, Layout{Indent: "\t", Command: "acro"}))
		if err != nil || len(again.Entries) != len(doc.Entries) {
			t.Fatalf("re-parse failed: %v", err)
		}
	})
}
