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
	re, err := regexp.Compile(`\\(?:` + strings.Join(names, "|") + `)\*?(?:\[[^\]]*\])?[ \t]*\{([^{}]*)\}`)
	if err != nil {
		return nil, err
	}
	return &Scanner{re: re}, nil
}

// Scan returns every use in src, ignoring text after an unescaped %.
func (s *Scanner) Scan(src string) []Use {
	var out []Use
	for n, line := range strings.Split(src, "\n") {
		line = stripComment(line)
		for _, m := range s.re.FindAllStringSubmatch(line, -1) {
			for _, key := range strings.Split(m[1], ",") {
				if key = strings.TrimSpace(key); key != "" {
					out = append(out, Use{Key: key, Line: n + 1})
				}
			}
		}
	}
	return out
}

func stripComment(line string) string {
	for i := 0; i < len(line); i++ {
		switch line[i] {
		case '\\':
			i++
		case '%':
			return line[:i]
		}
	}
	return line
}
