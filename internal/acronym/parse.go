package acronym

import (
	"errors"
	"fmt"
	"strings"
)

// ParseError points at a place in the source.
type ParseError struct {
	Line   int
	Detail string
}

// Error implements error.
func (e *ParseError) Error() string { return fmt.Sprintf("line %d: %s", e.Line, e.Detail) }

// ErrNoEnvironment means the file has no acronym environment.
var ErrNoEnvironment = errors.New("no acronym environment")

// Parser knows which commands define acronyms.
type Parser struct {
	env      string
	commands map[string]bool
}

// NewParser returns a parser for the environment env and the given definition commands.
func NewParser(env string, commands []string) *Parser {
	m := make(map[string]bool, len(commands))
	for _, c := range commands {
		m[c] = true
	}
	return &Parser{env: env, commands: m}
}

// Parse splits src into a [Document]. Anything it cannot read as a definition
// or a comment inside the environment is an error: sokrat never rewrites text
// it does not understand.
func (p *Parser) Parse(src string) (*Document, error) {
	begin := `\begin{` + p.env + `}`
	end := `\end{` + p.env + `}`
	bi := indexUncommented(src, begin)
	if bi < 0 {
		return nil, ErrNoEnvironment
	}
	doc := &Document{Newline: detectNewline(src)}
	afterBegin := bi + len(begin)
	doc.Before = src[:bi+len(begin)]
	// Options run to the end of the \begin line.
	eol := strings.IndexByte(src[afterBegin:], '\n')
	if eol < 0 {
		return nil, &ParseError{Line: lineAt(src, bi), Detail: "unterminated environment"}
	}
	doc.Options = strings.TrimRight(src[afterBegin:afterBegin+eol], "\r")
	if name := p.entryInOptions(doc.Options); name != "" {
		return nil, &ParseError{Line: lineAt(src, bi), Detail: `\` + name + ` on the \begin line: put every entry on its own line below it`}
	}
	bodyStart := afterBegin + eol + 1
	ei := indexUncommented(src[bodyStart:], end)
	if ei < 0 {
		return nil, &ParseError{Line: lineAt(src, bi), Detail: `missing \end{` + p.env + `}`}
	}
	ei += bodyStart
	// \end may be indented: keep the whitespace before it with the tail.
	for ei > bodyStart && (src[ei-1] == ' ' || src[ei-1] == '\t') {
		ei--
	}
	doc.After = src[ei:]
	doc.BodyLine = lineAt(src, bodyStart)
	entries, err := p.parseBody(src[bodyStart:ei], lineAt(src, bodyStart))
	if err != nil {
		return nil, err
	}
	doc.Entries = entries
	return doc, nil
}

func (p *Parser) parseBody(body string, firstLine int) ([]Entry, error) {
	var (
		entries []Entry
		pending []string
		i       int
		line    = firstLine
	)
	for i < len(body) {
		switch c := body[i]; c {
		case '\n':
			line++
			i++
		case ' ', '\t', '\r':
			i++
		case '%':
			j := strings.IndexByte(body[i:], '\n')
			if j < 0 {
				j = len(body) - i
			}
			pending = append(pending, strings.TrimRight(body[i:i+j], "\r"))
			i += j
		case '\\':
			e, n, err := p.parseEntry(body[i:], line)
			if err != nil {
				return nil, err
			}
			e.Leading, pending = pending, nil
			// A comment that follows on the same line belongs to the entry.
			rest := body[i+n:]
			k := 0
			for k < len(rest) && (rest[k] == ' ' || rest[k] == '\t') {
				k++
			}
			if k < len(rest) && rest[k] == '%' {
				j := strings.IndexByte(rest[k:], '\n')
				if j < 0 {
					j = len(rest) - k
				}
				e.Trailing = strings.TrimRight(rest[k:k+j], "\r")
				n += k + j
			}
			line += strings.Count(body[i:i+n], "\n")
			entries = append(entries, e)
			i += n
		default:
			return nil, &ParseError{Line: line, Detail: fmt.Sprintf("unexpected text %q inside the list", snippet(body[i:]))}
		}
	}
	if len(pending) > 0 {
		return nil, &ParseError{Line: line, Detail: "comment at the end of the list belongs to no entry"}
	}
	return entries, nil
}

func (p *Parser) parseEntry(s string, line int) (Entry, int, error) {
	j := 1
	for j < len(s) && isLetter(s[j]) {
		j++
	}
	name := s[1:j]
	if !p.commands[name] {
		return Entry{}, 0, &ParseError{Line: line, Detail: fmt.Sprintf("unknown command \\%s inside the list", name)}
	}
	e := Entry{Command: name, Line: line}
	key, n, err := group(s[j:], '{', '}')
	if err != nil {
		return e, 0, &ParseError{Line: line, Detail: fmt.Sprintf("\\%s: key: %v", name, err)}
	}
	e.Key = strings.TrimSpace(key)
	pos := j + n
	pos += skipSpace(s[pos:])
	if pos < len(s) && s[pos] == '[' {
		short, m, err := group(s[pos:], '[', ']')
		if err != nil {
			return e, 0, &ParseError{Line: line, Detail: fmt.Sprintf("\\%s{%s}: short form: %v", name, e.Key, err)}
		}
		e.Short, e.HasShort = short, true
		pos += m
		pos += skipSpace(s[pos:])
	} else {
		e.Short = e.Key
	}
	long, m, err := group(s[pos:], '{', '}')
	if err != nil {
		return e, 0, &ParseError{Line: line, Detail: fmt.Sprintf("\\%s{%s}: long form: %v", name, e.Key, err)}
	}
	e.Long = long
	return e, pos + m, nil
}

// group reads an open...close group at the start of s with nesting and
// backslash escapes, and returns its content and the bytes consumed. Inside a
// [...] group, braces nest too and hide brackets, so "[{x]}]" is one group.
func group(s string, open, closer byte) (string, int, error) {
	if s == "" || s[0] != open {
		return "", 0, fmt.Errorf("expected %q", string(open))
	}
	depth, braces := 0, 0
	for i := 0; i < len(s); i++ {
		c := s[i]
		switch {
		case c == '\\':
			i++
		case open == '[' && c == '{':
			braces++
		case open == '[' && c == '}' && braces > 0:
			braces--
		case open == '[' && braces > 0:
		case c == open:
			depth++
		case c == closer:
			depth--
			if depth == 0 {
				return s[1:i], i + 1, nil
			}
		}
	}
	return "", 0, fmt.Errorf("missing %q", string(closer))
}

func skipSpace(s string) int {
	i := 0
	for i < len(s) && (s[i] == ' ' || s[i] == '\t' || s[i] == '\n' || s[i] == '\r') {
		i++
	}
	return i
}

func isLetter(b byte) bool { return b >= 'a' && b <= 'z' || b >= 'A' && b <= 'Z' }

func detectNewline(s string) string {
	if i := strings.IndexByte(s, '\n'); i > 0 && s[i-1] == '\r' {
		return "\r\n"
	}
	return "\n"
}

func lineAt(s string, pos int) int { return 1 + strings.Count(s[:pos], "\n") }

func snippet(s string) string {
	if i := strings.IndexByte(s, '\n'); i >= 0 {
		s = s[:i]
	}
	if r := []rune(s); len(r) > 30 {
		return string(r[:30]) + "..."
	}
	return s
}

// indexUncommented finds needle outside of % comments, or -1.
func indexUncommented(s, needle string) int {
	off := 0
	for off <= len(s) {
		i := strings.Index(s[off:], needle)
		if i < 0 {
			return -1
		}
		i += off
		ls := strings.LastIndexByte(s[:i], '\n') + 1
		if !commentedBefore(s[ls:i]) {
			return i
		}
		off = i + len(needle)
	}
	return -1
}

func commentedBefore(prefix string) bool {
	for i := 0; i < len(prefix); i++ {
		switch prefix[i] {
		case '\\':
			i++
		case '%':
			return true
		}
	}
	return false
}

// entryInOptions returns the definition command that stands in the text after
// \begin{env}[width], or "".
func (p *Parser) entryInOptions(opts string) string {
	rest := opts
	if strings.HasPrefix(rest, "[") {
		if _, n, err := group(rest, '[', ']'); err == nil {
			rest = rest[n:]
		}
	}
	for i := 0; i+1 < len(rest); i++ {
		if rest[i] != '\\' {
			continue
		}
		j := i + 1
		for j < len(rest) && isLetter(rest[j]) {
			j++
		}
		if name := rest[i+1 : j]; p.commands[name] {
			return name
		}
		i = j - 1
	}
	return ""
}
