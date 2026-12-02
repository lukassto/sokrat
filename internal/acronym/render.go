package acronym

import (
	"strings"
	"unicode/utf8"
)

// Layout is how a list is written back.
type Layout struct {
	// Indent precedes every entry.
	Indent string
	// Command is written for every entry, or the entry's own when empty.
	Command string
	// Options follows the width bracket when the file has no options of its own.
	Options string
	// WidthLongest sets the bracket after \begin to the longest short form.
	WidthLongest bool
	// Newline is the line ending to write: "\n", "\r\n" or empty to keep the file's.
	Newline string
}

// Render writes the document with the entries in their current order.
func Render(d *Document, l Layout) string {
	nl := l.Newline
	if nl == "" {
		nl = d.Newline
	}
	var b strings.Builder
	b.WriteString(options(d, l))
	b.WriteString(nl)
	for _, e := range d.Entries {
		for _, c := range e.Leading {
			b.WriteString(l.Indent + c + nl)
		}
		cmd := l.Command
		if cmd == "" {
			cmd = e.Command
		}
		b.WriteString(l.Indent + `\` + cmd + "{" + e.Key + "}")
		if e.HasShort || e.Short != e.Key {
			b.WriteString("[" + e.Short + "]")
		}
		b.WriteString("{" + e.Long + "}")
		if e.Trailing != "" {
			b.WriteString(" " + e.Trailing)
		}
		b.WriteString(nl)
	}
	// The text before and after the list stays byte for byte, even in a file
	// with mixed line endings. Only an explicit request for another line ending
	// than the file's own converts the whole file.
	before, after := d.Before, d.After
	if l.Newline != "" && l.Newline != d.Newline {
		before, after = normalise(before, nl), normalise(after, nl)
	}
	return before + normalise(b.String(), nl) + after
}

func normalise(s, nl string) string {
	s = strings.ReplaceAll(s, "\r\n", "\n")
	if nl != "\n" {
		s = strings.ReplaceAll(s, "\n", nl)
	}
	return s
}

func options(d *Document, l Layout) string {
	rest := d.Options
	if strings.HasPrefix(rest, "[") {
		if _, n, err := group(rest, '[', ']'); err == nil {
			rest = rest[n:]
		}
	}
	// Configured options apply only when the file has none of its own.
	if strings.TrimSpace(rest) == "" {
		rest = l.Options
	}
	if !l.WidthLongest {
		if strings.HasPrefix(d.Options, "[") {
			return d.Options
		}
		return rest
	}
	widest := ""
	for _, e := range d.Entries {
		if utf8.RuneCountInString(e.Short) > utf8.RuneCountInString(widest) {
			widest = e.Short
		}
	}
	if widest == "" {
		return rest
	}
	return "[" + widest + "]" + rest
}
