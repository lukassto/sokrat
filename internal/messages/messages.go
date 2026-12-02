// Package messages is the one home of the wording people read. The texts live
// in embedded en.yml, de.yml and ru.yml. A template contains placeholders
// written {name}; values are inserted as given and never expanded again.
package messages

import (
	_ "embed" // The catalogs are part of the binary.
	"fmt"
	"regexp"
	"sort"
	"strings"

	"go.yaml.in/yaml/v3"
)

//go:embed en.yml
var enYAML []byte

//go:embed de.yml
var deYAML []byte

//go:embed ru.yml
var ruYAML []byte

// Languages are the supported language codes, the first is the fallback.
var Languages = []string{"en", "de", "ru"}

// Messages looks up wording. Consumers depend on this interface.
type Messages interface {
	// Text renders the template for key with name/value pairs. An unknown key
	// renders as "[missing message key] key", never as a panic.
	Text(key string, kv ...string) string
}

// Catalog is a loaded language with English as fallback.
type Catalog struct {
	lang     map[string]string
	fallback map[string]string
}

var placeholderRe = regexp.MustCompile(`\{([a-z][a-z0-9_]*)\}`)

// New returns the catalog for a language code in [Languages].
func New(lang string) (*Catalog, error) {
	en, err := parse(enYAML)
	if err != nil {
		return nil, err
	}
	if lang == "en" {
		return &Catalog{lang: en, fallback: en}, nil
	}
	raw, ok := map[string][]byte{"de": deYAML, "ru": ruYAML}[lang]
	if !ok {
		return nil, fmt.Errorf("unknown language %q", lang)
	}
	l, err := parse(raw)
	if err != nil {
		return nil, err
	}
	return &Catalog{lang: l, fallback: en}, nil
}

func parse(data []byte) (map[string]string, error) {
	m := map[string]string{}
	if err := yaml.Unmarshal(data, &m); err != nil {
		return nil, err
	}
	return m, nil
}

// Keys returns the sorted keys of a language, for tests.
func Keys(lang string) ([]string, error) {
	c, err := New(lang)
	if err != nil {
		return nil, err
	}
	keys := make([]string, 0, len(c.lang))
	for k := range c.lang {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return keys, nil
}

// Text implements [Messages].
func (c *Catalog) Text(key string, kv ...string) string {
	tpl, ok := c.lang[key]
	if !ok {
		tpl, ok = c.fallback[key]
	}
	if !ok {
		return "[missing message key] " + key
	}
	vals := make(map[string]string, len(kv)/2)
	for i := 0; i+1 < len(kv); i += 2 {
		vals[kv[i]] = kv[i+1]
	}
	// One pass over the template: inserted values are never scanned again.
	return strings.TrimRight(placeholderRe.ReplaceAllStringFunc(tpl, func(m string) string {
		if v, ok := vals[m[1:len(m)-1]]; ok {
			return v
		}
		return m
	}), "\n")
}

// Placeholders returns the sorted placeholder names of key in a language.
func Placeholders(lang, key string) ([]string, error) {
	c, err := New(lang)
	if err != nil {
		return nil, err
	}
	seen := map[string]bool{}
	for _, m := range placeholderRe.FindAllStringSubmatch(c.lang[key], -1) {
		seen[m[1]] = true
	}
	out := make([]string, 0, len(seen))
	for k := range seen {
		out = append(out, k)
	}
	sort.Strings(out)
	return out, nil
}

// Resolve picks the language: the explicit choice, then the config value,
// then the locale variables, then English. env is a lookup like os.Getenv.
func Resolve(explicit, configured string, env func(string) string) string {
	for _, v := range []string{explicit, env("SOKRAT_LANG"), configured} {
		if v != "" && v != "auto" {
			return v
		}
	}
	for _, name := range []string{"LC_ALL", "LC_MESSAGES", "LANG"} {
		v := strings.ToLower(env(name))
		for _, l := range Languages {
			if strings.HasPrefix(v, l) {
				return l
			}
		}
	}
	return Languages[0]
}
