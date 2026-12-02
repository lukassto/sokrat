// Package diff renders a small line based diff for terminal output.
package diff

import (
	"slices"
	"strings"
)

// Lines returns a unified style diff of two texts with the given labels, or
// an empty string when they are equal. Context is three lines.
func Lines(label, before, after string) string {
	a, b := split(before), split(after)
	if slices.Equal(a, b) {
		return ""
	}
	ops := lcs(a, b)
	var out strings.Builder
	out.WriteString("--- " + label + "\n+++ " + label + "\n")
	const ctx = 3
	for i := 0; i < len(ops); i++ {
		if ops[i].kind == ' ' {
			continue
		}
		start := max(i-ctx, 0)
		end := i
		for end < len(ops) {
			if ops[end].kind != ' ' {
				end++
				continue
			}
			// Stop when a run of context is longer than the window.
			run := 0
			for end+run < len(ops) && ops[end+run].kind == ' ' {
				run++
			}
			if end+run >= len(ops) || run > 2*ctx {
				end += min(run, ctx)
				break
			}
			end += run
		}
		for _, o := range ops[start:min(end, len(ops))] {
			out.WriteString(string(o.kind) + o.text + "\n")
		}
		out.WriteString("\n")
		i = end
	}
	return strings.TrimRight(out.String(), "\n") + "\n"
}

type op struct {
	kind byte
	text string
}

func split(s string) []string {
	return strings.Split(strings.TrimRight(strings.ReplaceAll(s, "\r\n", "\n"), "\n"), "\n")
}

func lcs(a, b []string) []op {
	t := make([][]int, len(a)+1)
	for i := range t {
		t[i] = make([]int, len(b)+1)
	}
	for i := len(a) - 1; i >= 0; i-- {
		for j := len(b) - 1; j >= 0; j-- {
			if a[i] == b[j] {
				t[i][j] = t[i+1][j+1] + 1
			} else {
				t[i][j] = max(t[i+1][j], t[i][j+1])
			}
		}
	}
	var ops []op
	i, j := 0, 0
	for i < len(a) && j < len(b) {
		switch {
		case a[i] == b[j]:
			ops = append(ops, op{' ', a[i]})
			i++
			j++
		case t[i+1][j] >= t[i][j+1]:
			ops = append(ops, op{'-', a[i]})
			i++
		default:
			ops = append(ops, op{'+', b[j]})
			j++
		}
	}
	for ; i < len(a); i++ {
		ops = append(ops, op{'-', a[i]})
	}
	for ; j < len(b); j++ {
		ops = append(ops, op{'+', b[j]})
	}
	return ops
}
