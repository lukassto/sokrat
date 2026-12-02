package usage

import "testing"

func TestScan(t *testing.T) {
	t.Parallel()
	s, err := New([]string{"ac", "acs", "acl"})
	if err != nil {
		t.Fatal(err)
	}
	src := "The \\ac{eu} and \\acs*{ecoj}.\n% \\ac{commented}\n\\acl[x]{eu}, 50\\% of \\ac{a,b}\n\\acx{nope}"
	var got []string
	for _, u := range s.Scan(src) {
		got = append(got, u.Key)
	}
	want := []string{"eu", "ecoj", "eu", "a", "b"}
	if len(got) != len(want) {
		t.Fatalf("got %v want %v", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("got %v want %v", got, want)
		}
	}
}

func TestScanReportsLines(t *testing.T) {
	t.Parallel()
	s, _ := New([]string{"ac"})
	u := s.Scan("a\nb \\ac{k}")
	if len(u) != 1 || u[0].Line != 2 {
		t.Fatalf("got %+v", u)
	}
}

func FuzzScanNeverPanics(f *testing.F) {
	f.Add("\\ac{eu} % \\ac{x}\n\\acs*[opt]{a,b}")
	f.Add("\\ac{")
	f.Add("%\\")
	s, err := New([]string{"ac", "acs", "acl"})
	if err != nil {
		f.Fatal(err)
	}
	f.Fuzz(func(t *testing.T, src string) {
		for _, u := range s.Scan(src) {
			if u.Key == "" || u.Line < 1 {
				t.Fatalf("bad use %+v", u)
			}
		}
	})
}

func TestNewQuotesCommandNames(t *testing.T) {
	t.Parallel()
	s, err := New([]string{"a.c"})
	if err != nil {
		t.Fatal(err)
	}
	if got := s.Scan(`\axc{k} \a.c{k}`); len(got) != 1 {
		t.Fatalf("regex metacharacters in a command name must be literal: %+v", got)
	}
}

func TestPrefixCommandsDoNotShadowEachOther(t *testing.T) {
	t.Parallel()
	s, _ := New([]string{"ac", "acs", "acsp"})
	if got := s.Scan(`\acsp{x} \acs{y} \ac{z}`); len(got) != 3 {
		t.Fatalf("got %+v", got)
	}
}

func TestScanMultiLineVerbAndEscapedBackslash(t *testing.T) {
	t.Parallel()
	s, _ := New([]string{"ac"})
	src := "\\ac{\nf}\n\\verb|\\ac{ghost}| \\\\ac{text}\n\\ac[x]\n  {g} % \\ac{no}\n50\\% \\ac{h}"
	got := s.Scan(src)
	want := []Use{{"f", 1}, {"g", 4}, {"h", 6}}
	if len(got) != len(want) {
		t.Fatalf("got %+v want %+v", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("got %+v want %+v", got, want)
		}
	}
}
