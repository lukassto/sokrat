package e2e

import (
	"path/filepath"
	"testing"
)

func TestMessagesInThreeLanguages(t *testing.T) {
	t.Parallel()
	dir := project(t, map[string]string{"abbr.tex": sortedList})
	cases := []struct {
		name string
		env  []string
		args []string
		want string
	}{
		{"flag de", nil, []string{"--lang", "de", "sort"}, "bereits sortiert (4 Einträge)"},
		{"flag ru", nil, []string{"sort", "--lang=ru"}, "уже отсортирован (записей: 4)"},
		{"flag en", []string{"SOKRAT_LANG=de"}, []string{"--lang", "en", "sort"}, "already sorted"},
		{"env SOKRAT_LANG", []string{"SOKRAT_LANG=ru"}, []string{"sort"}, "уже отсортирован"},
		{"LANG de", []string{"LANG=de_DE.UTF-8", "LC_ALL="}, []string{"sort"}, "bereits sortiert"},
		{"LC_ALL wins over LANG", []string{"LANG=de_DE.UTF-8", "LC_ALL=ru_RU.UTF-8"}, []string{"sort"}, "уже отсортирован"},
		{"fallback english", []string{"LANG=fr_FR.UTF-8", "LC_ALL="}, []string{"sort"}, "already sorted"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			r := sokrat(t, dir, c.env, c.args...)
			mustCode(t, r, 0)
			mustContain(t, "stdout", r.Stdout, c.want)
		})
	}
	// Language from the config file, and errors in the chosen language.
	cfg := project(t, map[string]string{".sokrat.toml": "language = \"de\"\n", "abbr.tex": sortedList})
	mustContain(t, "config language", sokrat(t, cfg, nil, "sort").Stdout, "bereits sortiert")
	r := sokrat(t, cfg, nil, "sort", "missing.tex")
	mustCode(t, r, 3)
	mustContain(t, "German error", r.Stderr, "kann nicht gelesen werden")
	r = sokrat(t, dir, nil, "sort", "--lang", "fr")
	mustCode(t, r, 2)
	mustContain(t, "bad language", r.Stderr, "unknown language: fr")
}

func TestConfigDiscovery(t *testing.T) {
	t.Parallel()
	indentOf := func(t *testing.T, dir string, env []string, args ...string) string {
		t.Helper()
		r := sokrat(t, dir, env, append([]string{"config"}, args...)...)
		mustCode(t, r, 0)
		for _, l := range splitLines(r.Stdout) {
			if len(l) > 9 && l[:9] == "  indent " {
				return l
			}
		}
		t.Fatalf("no indent line in %s", r.Stdout)
		return ""
	}
	dir := project(t, map[string]string{
		".sokrat.toml":      "[format]\nindent = \"A\"\n",
		"deep/er/x.tex":     "",
		"two/.sokrat.toml":  "[format]\nindent = \"dotted\"\n",
		"two/sokrat.toml":   "[format]\nindent = \"plain\"\n",
		"only/sokrat.toml":  "[format]\nindent = \"plainonly\"\n",
		"explicit.toml":     "[format]\nindent = \"flag\"\n",
		"env.toml":          "[format]\nindent = \"env\"\n",
		"two/inner/keep.md": "",
	})
	checks := []struct {
		name string
		cwd  string
		env  []string
		args []string
		want string
	}{
		{"dotted file in cwd", ".", nil, nil, `indent = "A"`},
		{"searched upward", "deep/er", nil, nil, `indent = "A"`},
		{"dotted wins over plain", "two", nil, nil, `indent = "dotted"`},
		{"upward finds nearest", "two/inner", nil, nil, `indent = "dotted"`},
		{"plain name", "only", nil, nil, `indent = "plainonly"`},
		{"--config", ".", nil, []string{"--config", filepath.Join(dir, "explicit.toml")}, `indent = "flag"`},
		{"SOKRAT_CONFIG", ".", []string{"SOKRAT_CONFIG=" + filepath.Join(dir, "env.toml")}, nil, `indent = "env"`},
		{"flag beats env", ".", []string{"SOKRAT_CONFIG=" + filepath.Join(dir, "env.toml")}, []string{"--config", filepath.Join(dir, "explicit.toml")}, `indent = "flag"`},
	}
	for _, c := range checks {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			if got := indentOf(t, filepath.Join(dir, filepath.FromSlash(c.cwd)), c.env, c.args...); got != "  "+c.want {
				t.Errorf("got %q want %q", got, "  "+c.want)
			}
		})
	}
}

func TestInvalidConfigIsAUsageError(t *testing.T) {
	t.Parallel()
	cases := map[string]string{
		"unknown key":      "colour = \"red\"\n",
		"unknown sub key":  "[sort]\nfoo = 1\n",
		"bad enum":         "[sort]\nby = \"length\"\n",
		"bad language":     "language = \"fr\"\n",
		"bad syntax":       "language = \n",
		"insecure api_url": "[update]\napi_url = \"http://example.com\"\n",
		"negative delay":   "[watch]\ndelay = \"-1s\"\n",
	}
	for name, toml := range cases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			dir := project(t, map[string]string{".sokrat.toml": toml, "abbr.tex": sortedList})
			for _, cmd := range []string{"sort", "check", "doctor", "config", "version"} {
				r := sokrat(t, dir, nil, cmd)
				if r.Code != 2 {
					t.Errorf("%s: exit %d, want 2\nstderr: %s", cmd, r.Code, r.Stderr)
				}
				mustContain(t, cmd+" stderr", r.Stderr, "config:")
			}
		})
	}
}

func splitLines(s string) []string {
	var out []string
	start := 0
	for i := 0; i < len(s); i++ {
		if s[i] == '\n' {
			out = append(out, s[start:i])
			start = i + 1
		}
	}
	return append(out, s[start:])
}
