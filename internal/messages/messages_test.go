package messages

import (
	"slices"
	"testing"
)

func TestCatalogsHaveSameKeysAndPlaceholders(t *testing.T) {
	t.Parallel()
	enKeys, err := Keys("en")
	if err != nil {
		t.Fatal(err)
	}
	for _, lang := range Languages[1:] {
		keys, err := Keys(lang)
		if err != nil {
			t.Fatal(err)
		}
		if !slices.Equal(enKeys, keys) {
			t.Errorf("%s: keys differ from en", lang)
		}
		for _, k := range enKeys {
			en, _ := Placeholders("en", k)
			got, _ := Placeholders(lang, k)
			if !slices.Equal(en, got) {
				t.Errorf("%s: %s: placeholders %v want %v", lang, k, got, en)
			}
		}
	}
}

func TestTextFillsPlaceholdersOnce(t *testing.T) {
	t.Parallel()
	c, err := New("en")
	if err != nil {
		t.Fatal(err)
	}
	got := c.Text("sort.done", "path", "{count}", "count", "3")
	if got != "{count}: sorted 3 entries" {
		t.Fatalf("got %q", got)
	}
	if got := c.Text("no.such.key"); got != "[missing message key] no.such.key" {
		t.Fatalf("got %q", got)
	}
}

func TestResolve(t *testing.T) {
	t.Parallel()
	env := func(m map[string]string) func(string) string { return func(k string) string { return m[k] } }
	cases := []struct {
		name               string
		explicit, cfg, got string
		env                map[string]string
	}{
		{"flag wins", "ru", "de", "ru", map[string]string{"SOKRAT_LANG": "de"}},
		{"env over config", "", "de", "ru", map[string]string{"SOKRAT_LANG": "ru"}},
		{"config", "", "de", "de", nil},
		{"locale", "", "auto", "de", map[string]string{"LANG": "de_DE.UTF-8"}},
		{"fallback", "", "auto", "en", map[string]string{"LANG": "fr_FR.UTF-8"}},
	}
	for _, c := range cases {
		if got := Resolve(c.explicit, c.cfg, env(c.env)); got != c.got {
			t.Errorf("%s: got %s want %s", c.name, got, c.got)
		}
	}
}
