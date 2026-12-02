// Package prompt asks one question on a terminal. It is an interface so that
// the CLI and its tests do not depend on a real terminal.
package prompt

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"os"
	"strings"

	"golang.org/x/term"
)

// Prompter asks questions.
type Prompter interface {
	// Interactive reports whether a person can answer.
	Interactive() bool
	// Ask prints question and returns the trimmed answer. An empty answer returns def.
	Ask(question, def string) (string, error)
}

// Terminal reads answers from In and writes questions to Out.
type Terminal struct {
	in  *bufio.Reader
	out io.Writer
	tty bool
}

// New returns a prompter. tty tells whether In is an interactive terminal.
func New(in io.Reader, out io.Writer, tty bool) *Terminal {
	return &Terminal{in: bufio.NewReader(in), out: out, tty: tty}
}

// Interactive implements Prompter.
func (t *Terminal) Interactive() bool { return t.tty }

// Ask implements Prompter. End of input before an answer returns def.
func (t *Terminal) Ask(question, def string) (string, error) {
	if _, err := fmt.Fprint(t.out, question); err != nil {
		return "", err
	}
	line, err := t.in.ReadString('\n')
	if err != nil && !errors.Is(err, io.EOF) {
		return "", err
	}
	if answer := strings.TrimSpace(line); answer != "" {
		return answer, nil
	}
	return def, nil
}

// IsTerminal reports whether f is an interactive terminal. A character device
// such as /dev/null is not one.
func IsTerminal(f *os.File) bool { return term.IsTerminal(int(f.Fd())) }
