// Package usage finds where acronyms are used in LaTeX source.
package usage

import (
	"regexp"
	"sort"
	"strings"
)

// Use is one reference to an acronym key.
type Use struct {
	Key  string
	Line int
}

// Scanner finds uses of a configured set of commands.
type Scanner struct{ re *regexp.Regexp }

// New builds a scanner for the command names, for example "ac" and "acs".
func New(commands []string) (*Scanner, error) {
	names := make([]string, len(commands))
	for i, c := range commands {
		names[i] = regexp.QuoteMeta(c)
	}
	// Longest first so that the alternation never stops at a prefix.
	sort.Slice(names, func(i, j int) bool { return len(names[i]) > len(names[j]) })
	re, err := regexp.Compile(`\\(?:` + strings.Join(names, "|") + `)\*?(?:\[[^\]]*\])?\s*\{([^{}]*)\}`)
	if err != nil {
		return nil, err
	}
	return &Scanner{re: re}, nil
}

// Scan returns every use in src. Text after an unescaped % and the argument
// of \verb are ignored, a use may span several lines, and a command that
// follows an escaped backslash (\\ac) is text, not a use. The line is the one
// the command starts on.
func (s *Scanner) Scan(src string) []Use {
	clean := mask(src)
	var out []Use
	for _, m := range s.re.FindAllStringSubmatchIndex(clean, -1) {
		if backslashesBefore(clean, m[0])%2 == 1 {
			continue
		}
		line := 1 + strings.Count(clean[:m[0]], "\n")
		for _, key := range strings.Split(clean[m[2]:m[3]], ",") {
			if key = strings.TrimSpace(key); key != "" {
				out = append(out, Use{Key: key, Line: line})
			}
		}
	}
	return out
}

// backslashesBefore counts the backslashes that directly precede pos.
func backslashesBefore(s string, pos int) int {
	n := 0
	for pos-1-n >= 0 && s[pos-1-n] == '\\' {
		n++
	}
	return n
}

// mask blanks out comments and \verb arguments with spaces. Newlines and
// offsets stay, so positions in the result match the source.
func mask(src string) string {
	b := []byte(src)
	blank := func(from, to int) {
		for k := from; k < to; k++ {
			if b[k] != '\n' {
				b[k] = ' '
			}
		}
	}
	for i := 0; i < len(b); i++ {
		switch {
		case b[i] == '\\' && i+1 < len(b) && b[i+1] != 'v':
			i++
		case b[i] == '\\' && strings.HasPrefix(src[i:], "\\verb"):
			j := i + len("\\verb")
			if j < len(b) && b[j] == '*' {
				j++
			}
			if j >= len(b) || b[j] == '\n' || isLetter(b[j]) {
				i = j
				continue
			}
			delim := b[j]
			end := j + 1
			for end < len(b) && b[end] != delim && b[end] != '\n' {
				end++
			}
			if end < len(b) && b[end] == delim {
				blank(i, end+1)
				i = end
			} else {
				i = j
			}
		case b[i] == '\\':
		case b[i] == '%':
			end := i
			for end < len(b) && b[end] != '\n' {
				end++
			}
			blank(i, end)
			i = end
		}
	}
	return string(b)
}

func isLetter(c byte) bool { return c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' }
