// Package collate orders acronyms by a configurable, locale independent key.
package collate

import (
	"sort"
	"strings"

	"github.com/lukassto/latex-acronym-automatic-sorter-test/internal/acronym"
)

// Collator builds sort keys. The zero value is not usable, use [New].
type Collator struct {
	replacer      *strings.Replacer
	caseSensitive bool
	byKey         bool
}

type pair struct{ from, to string }

// Options are the sorting settings.
type Options struct {
	// Fold maps source spellings to the text they sort as.
	Fold map[string]string
	// CaseSensitive keeps upper case before lower case when true.
	CaseSensitive bool
	// ByKey sorts by the label instead of the short form.
	ByKey bool
}

// New returns a collator for the options.
func New(o Options) *Collator {
	c := &Collator{caseSensitive: o.CaseSensitive, byKey: o.ByKey}
	pairs := make([]pair, 0, len(o.Fold))
	for from, to := range o.Fold {
		pairs = append(pairs, pair{from, to})
	}
	// Longest source first so that a long spelling wins over its prefix.
	sort.Slice(pairs, func(i, j int) bool {
		if len(pairs[i].from) != len(pairs[j].from) {
			return len(pairs[i].from) > len(pairs[j].from)
		}
		return pairs[i].from < pairs[j].from
	})
	args := make([]string, 0, len(pairs)*4)
	for _, p := range pairs {
		args = append(args, p.from, p.to)
		if !o.CaseSensitive {
			// Fold both cases of a letter to the same target.
			args = append(args, strings.ToUpper(p.from), p.to)
		}
	}
	c.replacer = strings.NewReplacer(args...)
	return c
}

// Key returns the text an entry sorts by.
func (c *Collator) Key(e acronym.Entry) string {
	s := e.Short
	if c.byKey {
		s = e.Key
	}
	s = c.replacer.Replace(s)
	s = strings.Trim(s, "{} ")
	if !c.caseSensitive {
		s = strings.ToLower(s)
	}
	return s
}

// Sort orders entries in place. Ties fall back to the plain short form and
// then to the key, so the result is deterministic.
func (c *Collator) Sort(entries []acronym.Entry) {
	keys := make(map[int]string, len(entries))
	idx := make([]int, len(entries))
	for i := range entries {
		idx[i] = i
		keys[i] = c.Key(entries[i])
	}
	sort.SliceStable(idx, func(a, b int) bool {
		ka, kb := keys[idx[a]], keys[idx[b]]
		if ka != kb {
			return ka < kb
		}
		ea, eb := entries[idx[a]], entries[idx[b]]
		if ea.Short != eb.Short {
			return ea.Short < eb.Short
		}
		return ea.Key < eb.Key
	})
	out := make([]acronym.Entry, len(entries))
	for i, j := range idx {
		out[i] = entries[j]
	}
	copy(entries, out)
}
