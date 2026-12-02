package cli

import (
	"errors"
	"io/fs"
	"net/url"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/lukassto/latex-acronym-automatic-sorter-test/internal/lists"
)

func itoa(n int) string { return strconv.Itoa(n) }

func nonEmpty(s string) []string {
	if s == "" {
		return nil
	}
	return []string{s}
}

// keyOf extracts the key from a wrapped [lists.ErrDuplicateKey].
func keyOf(err error) string {
	if !errors.Is(err, lists.ErrDuplicateKey) {
		return ""
	}
	_, key, _ := strings.Cut(err.Error(), ": ")
	return key
}

// leadingGlobals moves --config and --lang that stand before the command
// behind it, so that "sokrat --lang de check" works like "sokrat check --lang de".
func leadingGlobals(args []string) (rest, lead []string) {
	for len(args) > 0 {
		name, _, hasValue := strings.Cut(strings.TrimLeft(args[0], "-"), "=")
		if !strings.HasPrefix(args[0], "-") || (name != "config" && name != "lang") {
			break
		}
		if hasValue || len(args) == 1 {
			lead, args = append(lead, args[0]), args[1:]
			continue
		}
		lead, args = append(lead, args[0], args[1]), args[2:]
	}
	return args, lead
}

// rel shortens a path for messages when it lies below the working directory.
func (a *app) rel(p string) string {
	if r, err := filepath.Rel(a.env.Cwd, p); err == nil && !strings.HasPrefix(r, "..") {
		return r
	}
	return p
}

// givenPaths resolves paths from the command line against the working
// directory, because that is where the person typed them.
func (a *app) givenPaths(paths []string) []string {
	out := make([]string, len(paths))
	for i, p := range paths {
		if filepath.IsAbs(p) {
			out[i] = p
		} else {
			out[i] = filepath.Join(a.env.Cwd, p)
		}
	}
	return out
}

// isWriteError reports whether err came from refusing or failing a write.
func isWriteError(err error) bool {
	var pe *fs.PathError
	return errors.As(err, &pe) && pe.Op == "write"
}

// sourceHost returns the host part of a URL for messages.
func sourceHost(raw string) string {
	u, err := url.Parse(raw)
	if err != nil || u.Host == "" {
		return raw
	}
	return u.Host
}
