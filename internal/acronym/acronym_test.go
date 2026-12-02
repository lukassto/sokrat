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

func TestParseEntryTable(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name, body            string
		key, short, long      string
		hasShort              bool
		trailing, wantCommand string
	}{
		{"no short form", `\acro{eu}{European Union}`, "eu", "eu", "European Union", false, "", "acro"},
		{"nested braces", `\acro{x}[X]{A {B {C}} D}`, "x", "X", "A {B {C}} D", true, "", "acro"},
		{"escaped braces", `\acro{x}[X]{50\% \{sic\} done}`, "x", "X", `50\% \{sic\} done`, true, "", "acro"},
		{"percent in long form", `\acro{x}[X]{100\% sure}`, "x", "X", `100\% sure`, true, "", "acro"},
		{"trailing comment", `\acro{x}[X]{Ex} % note`, "x", "X", "Ex", true, "% note", "acro"},
		{"whitespace between groups", "\\acro{x} [X]\n\t{Ex}", "x", "X", "Ex", true, "", "acro"},
		{"newacro", `\newacro{x}[X]{Ex}`, "x", "X", "Ex", true, "", "newacro"},
		{"acrodef", `\acrodef{x}[X]{Ex}`, "x", "X", "Ex", true, "", "acrodef"},
		{"bracket inside short", `\acro{x}[X[1]]{Ex}`, "x", "X[1]", "Ex", true, "", "acro"},
		{"spaces around key are trimmed", `\acro{ x }[X]{Ex}`, "x", "X", "Ex", true, "", "acro"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			doc, err := parser().Parse("\\begin{acronym}\n" + c.body + "\n\\end{acronym}\n")
			if err != nil {
				t.Fatal(err)
			}
			if len(doc.Entries) != 1 {
				t.Fatalf("entries: %+v", doc.Entries)
			}
			e := doc.Entries[0]
			if e.Key != c.key || e.Short != c.short || e.Long != c.long || e.HasShort != c.hasShort || e.Trailing != c.trailing || e.Command != c.wantCommand {
				t.Fatalf("entry: %+v", e)
			}
		})
	}
}

func TestRenderTable(t *testing.T) {
	t.Parallel()
	src := "\\begin{acronym}[X]\n\\newacro{x}[X]{Ex}\n\\acrodef{y}{Why}\n\\end{acronym}\n"
	doc, err := parser().Parse(src)
	if err != nil {
		t.Fatal(err)
	}
	cases := []struct {
		name   string
		layout Layout
		want   string
	}{
		{
			"keeps each entry's own command",
			Layout{Indent: "\t"},
			"\\begin{acronym}[X]\n\t\\newacro{x}[X]{Ex}\n\t\\acrodef{y}{Why}\n\\end{acronym}\n",
		},
		{
			"one command for all",
			Layout{Indent: "  ", Command: "acro"},
			"\\begin{acronym}[X]\n  \\acro{x}[X]{Ex}\n  \\acro{y}{Why}\n\\end{acronym}\n",
		},
		{
			"crlf requested",
			Layout{Indent: "\t", Command: "acro", Newline: "\r\n"},
			"\\begin{acronym}[X]\r\n\t\\acro{x}[X]{Ex}\r\n\t\\acro{y}{Why}\r\n\\end{acronym}\r\n",
		},
	}
	for _, c := range cases {
		if got := Render(doc, c.layout); got != c.want {
			t.Errorf("%s:\n got %q\nwant %q", c.name, got, c.want)
		}
	}
}

func TestParseKeepsTextAroundTheList(t *testing.T) {
	t.Parallel()
	src := "\\chapter*{A}\n% \\begin{acronym} in a comment\n\\begin{acronym}\n\\acro{a}[A]{Ay}\n\\end{acronym}\n\\clearpage\n"
	doc, err := parser().Parse(src)
	if err != nil {
		t.Fatal(err)
	}
	if got := Render(doc, Layout{Indent: "", Command: "acro", WidthLongest: true}); got != "\\chapter*{A}\n% \\begin{acronym} in a comment\n\\begin{acronym}[A]\n\\acro{a}[A]{Ay}\n\\end{acronym}\n\\clearpage\n" {
		t.Fatalf("got %q", got)
	}
}

func TestParseIgnoresCommentedEnd(t *testing.T) {
	t.Parallel()
	src := "\\begin{acronym}\n\\acro{a}[A]{Ay}\n% \\end{acronym}\n\\acro{b}[B]{Bee}\n\\end{acronym}\n"
	doc, err := parser().Parse(src)
	if err != nil {
		t.Fatal(err)
	}
	if len(doc.Entries) != 2 || doc.Entries[1].Leading[0] != `% \end{acronym}` {
		t.Fatalf("entries: %+v", doc.Entries)
	}
}

func TestParseErrorMentionsLine(t *testing.T) {
	t.Parallel()
	_, err := parser().Parse("\\begin{acronym}\n\\acro{a}[A]{Ay}\nbad\n\\end{acronym}\n")
	var pe *ParseError
	if !errors.As(err, &pe) || pe.Line != 3 || !strings.Contains(pe.Error(), "line 3") {
		t.Fatalf("got %v", err)
	}
}

func TestRenderEmptyListKeepsOptions(t *testing.T) {
	t.Parallel()
	doc, err := parser().Parse("\\begin{acronym}[X]\\itemsep0pt\n\\end{acronym}\n")
	if err != nil {
		t.Fatal(err)
	}
	// Nothing to measure: the width bracket is dropped, the other options stay.
	if got := Render(doc, Layout{WidthLongest: true}); got != "\\begin{acronym}\\itemsep0pt\n\\end{acronym}\n" {
		t.Fatalf("got %q", got)
	}
}

func TestRenderKeepsMixedLineEndingsOutsideTheList(t *testing.T) {
	t.Parallel()
	src := "head\r\n\\begin{acronym}\n\t\\acro{b}{B}\n\t\\acro{a}{A}\n\\end{acronym}\r\ntail\r\n"
	doc, err := parser().Parse(src)
	if err != nil {
		t.Fatal(err)
	}
	out := Render(doc, Layout{Indent: "\t", Command: "acro"})
	if !strings.HasPrefix(out, "head\r\n") || !strings.HasSuffix(out, "\\end{acronym}\r\ntail\r\n") {
		t.Fatalf("outside text changed: %q", out)
	}
}

func TestBracketGroupCountsBraces(t *testing.T) {
	t.Parallel()
	doc, err := parser().Parse("\\begin{acronym}\n\\acro{b}[{x]}]{B}\n\\end{acronym}\n")
	if err != nil || doc.Entries[0].Short != "{x]}" {
		t.Fatalf("entries=%+v err=%v", doc, err)
	}
}

func TestEntryOnBeginLineIsRefused(t *testing.T) {
	t.Parallel()
	_, err := parser().Parse("\\begin{acronym}\\acro{b}{B}\n\\acro{a}{A}\n\\end{acronym}\n")
	var pe *ParseError
	if !errors.As(err, &pe) || pe.Line != 1 {
		t.Fatalf("want ParseError on line 1, got %v", err)
	}
	if _, err := parser().Parse("\\begin{acronym}[B]\\itemsep0pt\n\\acro{b}{B}\n\\end{acronym}\n"); err != nil {
		t.Fatalf("options must stay legal: %v", err)
	}
}
