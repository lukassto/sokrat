// Package glob matches slash separated paths against patterns with * (within
// one segment), ** (across segments) and ?.
package glob

import (
	"regexp"
	"strings"
)

// Matcher tests paths against include and exclude patterns.
type Matcher struct {
	include []*regexp.Regexp
	exclude []*regexp.Regexp
}

// New compiles the patterns.
func New(include, exclude []string) (*Matcher, error) {
	m := &Matcher{}
	for _, p := range include {
		re, err := compile(p)
		if err != nil {
			return nil, err
		}
		m.include = append(m.include, re)
	}
	for _, p := range exclude {
		re, err := compile(p)
		if err != nil {
			return nil, err
		}
		m.exclude = append(m.exclude, re)
	}
	return m, nil
}

// Match reports whether path is included and not excluded. path uses slashes
// and is relative to the scan root.
func (m *Matcher) Match(path string) bool {
	hit := false
	for _, re := range m.include {
		if re.MatchString(path) {
			hit = true
			break
		}
	}
	if !hit {
		return false
	}
	for _, re := range m.exclude {
		if re.MatchString(path) {
			return false
		}
	}
	return true
}

func compile(pattern string) (*regexp.Regexp, error) {
	var b strings.Builder
	b.WriteString("^")
	for i := 0; i < len(pattern); i++ {
		switch c := pattern[i]; c {
		case '*':
			if i+1 < len(pattern) && pattern[i+1] == '*' {
				i++
				if i+1 < len(pattern) && pattern[i+1] == '/' {
					i++
					b.WriteString("(?:.*/)?")
				} else {
					b.WriteString(".*")
				}
			} else {
				b.WriteString("[^/]*")
			}
		case '?':
			b.WriteString("[^/]")
		default:
			b.WriteString(regexp.QuoteMeta(string(c)))
		}
	}
	b.WriteString("$")
	return regexp.Compile(b.String())
}
