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
