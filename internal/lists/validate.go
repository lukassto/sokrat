package lists

import (
	"fmt"
	"strings"
	"unicode"
)

// Reason codes of an [InvalidEntryError]. The CLI turns them into messages.
const (
	ReasonEmpty      = "empty"
	ReasonSeparator  = "separator"
	ReasonNewline    = "newline"
	ReasonUnbalanced = "unbalanced"
	ReasonPercent    = "percent"
)

// InvalidEntryError says which part of a new entry cannot be written safely.
type InvalidEntryError struct {
	// Field is "key", "short" or "long".
	Field  string
	Reason string
}

// Error implements error.
func (e *InvalidEntryError) Error() string {
	return fmt.Sprintf("invalid %s: %s", e.Field, e.Reason)
}

// validateEntry rejects text that would corrupt the list or change its meaning
// in LaTeX: an empty or ambiguous key, a line break in a one-line field,
// unbalanced braces or brackets, and a % that comments out the rest of the line.
func validateEntry(key, short, long string) error {
	if strings.TrimSpace(key) == "" {
		return &InvalidEntryError{"key", ReasonEmpty}
	}
	if strings.ContainsFunc(key, unicode.IsSpace) || strings.ContainsAny(key, ",") {
		reason := ReasonSeparator
		if strings.ContainsAny(key, "\r\n") {
			reason = ReasonNewline
		}
		return &InvalidEntryError{"key", reason}
	}
	if !balanced(key, false) {
		return &InvalidEntryError{"key", ReasonUnbalanced}
	}
	if strings.ContainsAny(short, "\r\n") {
		return &InvalidEntryError{"short", ReasonNewline}
	}
	if !balanced(short, true) {
		return &InvalidEntryError{"short", ReasonUnbalanced}
	}
	if !balanced(long, false) {
		return &InvalidEntryError{"long", ReasonUnbalanced}
	}
	if hasBareComment(long) {
		return &InvalidEntryError{"long", ReasonPercent}
	}
	return nil
}

// balanced reports whether braces nest properly and, with brackets set, also
// whether unbraced [ and ] pair up. A backslash escapes the next character.
func balanced(s string, brackets bool) bool {
	braces, square := 0, 0
	for i := 0; i < len(s); i++ {
		switch s[i] {
		case '\\':
			i++
		case '{':
			braces++
		case '}':
			braces--
			if braces < 0 {
				return false
			}
		case '[':
			if brackets && braces == 0 {
				square++
			}
		case ']':
			if brackets && braces == 0 {
				square--
				if square < 0 {
					return false
				}
			}
		}
	}
	return braces == 0 && square == 0
}

// hasBareComment reports an unescaped % in s.
func hasBareComment(s string) bool {
	for i := 0; i < len(s); i++ {
		switch s[i] {
		case '\\':
			i++
		case '%':
			return true
		}
	}
	return false
}
