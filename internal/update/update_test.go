package update

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/lukassto/latex-acronym-automatic-sorter-test/internal/config"
)

func archive(t *testing.T, name, content string) []byte {
	t.Helper()
	var buf bytes.Buffer
	zw := gzip.NewWriter(&buf)
	tw := tar.NewWriter(zw)
	if err := tw.WriteHeader(&tar.Header{Name: name, Mode: 0o755, Size: int64(len(content)), Typeflag: tar.TypeReg}); err != nil {
		t.Fatal(err)
	}
	if _, err := tw.Write([]byte(content)); err != nil {
		t.Fatal(err)
	}
	_ = tw.Close()
	_ = zw.Close()
	return buf.Bytes()
}

func release(t *testing.T, tag, sumOverride string) (*httptest.Server, config.Update) {
	t.Helper()
	cfg, err := config.Defaults()
	if err != nil {
		t.Fatal(err)
	}
	arc := archive(t, "sokrat", "NEW BINARY")
	sum := sha256.Sum256(arc)
	hexsum := hex.EncodeToString(sum[:])
	if sumOverride != "" {
		hexsum = sumOverride
	}
	name := "sokrat_1.2.0_linux_amd64.tar.gz"
	mux := http.NewServeMux()
	mux.HandleFunc("/repos/"+cfg.Update.Repo+"/releases/latest", func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte(`{"tag_name":"` + tag + `"}`))
	})
	base := "/" + cfg.Update.Repo + "/releases/download/v1.2.0/"
	mux.HandleFunc(base+"checksums.txt", func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte(hexsum + "  " + name + "\n"))
	})
	mux.HandleFunc(base+name, func(w http.ResponseWriter, _ *http.Request) { _, _ = w.Write(arc) })
	srv := httptest.NewServer(mux)
	t.Cleanup(srv.Close)
	u := cfg.Update
	u.APIURL, u.DownloadURL = srv.URL, srv.URL
	return srv, u
}

func updater(srv *httptest.Server, u config.Update, current, exe string) *Updater {
	return &Updater{Cfg: u, HTTP: srv.Client(), OS: "linux", Arch: "amd64", Current: current, Exe: exe, Exec: &fakeExec{missing: true}}
}

func TestCheckComparesVersions(t *testing.T) {
	t.Parallel()
	srv, cfg := release(t, "v1.2.0", "")
	for current, newer := range map[string]bool{"1.1.9": true, "1.2.0": false, "1.10.0": false, "0.9.9": true} {
		st, err := updater(srv, cfg, current, "").Check()
		if err != nil || st.Newer != newer || st.Latest != "1.2.0" {
			t.Errorf("%s: st=%+v err=%v", current, st, err)
		}
	}
	if _, err := updater(srv, cfg, "dev", "").Check(); !errors.Is(err, ErrUnknownVersion) {
		t.Fatalf("dev build: %v", err)
	}
}

func TestApplyReplacesBinaryAfterChecksum(t *testing.T) {
	t.Parallel()
	srv, cfg := release(t, "v1.2.0", "")
	exe := filepath.Join(t.TempDir(), "sokrat")
	if err := os.WriteFile(exe, []byte("OLD"), 0o755); err != nil {
		t.Fatal(err)
	}
	u := updater(srv, cfg, "1.1.0", exe)
	st, _ := u.Check()
	if _, err := u.Apply(st); err != nil {
		t.Fatal(err)
	}
	if b, _ := os.ReadFile(exe); string(b) != "NEW BINARY" {
		t.Fatalf("binary is %q", b)
	}
}

func TestApplyRefusesWrongChecksumAndKeepsOldBinary(t *testing.T) {
	t.Parallel()
	srv, cfg := release(t, "v1.2.0", "00"+string(bytes.Repeat([]byte("a"), 62)))
	exe := filepath.Join(t.TempDir(), "sokrat")
	if err := os.WriteFile(exe, []byte("OLD"), 0o755); err != nil {
		t.Fatal(err)
	}
	u := updater(srv, cfg, "1.1.0", exe)
	st, _ := u.Check()
	if _, err := u.Apply(st); !errors.Is(err, ErrChecksum) {
		t.Fatalf("want checksum error, got %v", err)
	}
	if b, _ := os.ReadFile(exe); string(b) != "OLD" {
		t.Fatalf("binary changed: %q", b)
	}
}

func TestApplyWithoutArchiveForPlatform(t *testing.T) {
	t.Parallel()
	srv, cfg := release(t, "v1.2.0", "")
	u := updater(srv, cfg, "1.1.0", filepath.Join(t.TempDir(), "x"))
	u.OS = "plan9"
	st, _ := u.Check()
	if _, err := u.Apply(st); !errors.Is(err, ErrNoAsset) {
		t.Fatalf("got %v", err)
	}
}

func serve(t *testing.T, routes map[string]func(http.ResponseWriter)) (*httptest.Server, config.Update) {
	t.Helper()
	cfg, err := config.Defaults()
	if err != nil {
		t.Fatal(err)
	}
	mux := http.NewServeMux()
	for path, h := range routes {
		mux.HandleFunc(path, func(w http.ResponseWriter, _ *http.Request) { h(w) })
	}
	srv := httptest.NewServer(mux)
	t.Cleanup(srv.Close)
	u := cfg.Update
	u.APIURL, u.DownloadURL = srv.URL, srv.URL
	return srv, u
}

func latestPath() string {
	return "/repos/lukassto/latex-acronym-automatic-sorter-test/releases/latest"
}

func TestCheckFailures(t *testing.T) {
	t.Parallel()
	cases := map[string]func(http.ResponseWriter){
		"http 404":     func(w http.ResponseWriter) { http.Error(w, "nope", http.StatusNotFound) },
		"http 500":     func(w http.ResponseWriter) { http.Error(w, "boom", http.StatusInternalServerError) },
		"bad json":     func(w http.ResponseWriter) { _, _ = w.Write([]byte("{not json")) },
		"not semver":   func(w http.ResponseWriter) { _, _ = w.Write([]byte(`{"tag_name":"nightly"}`)) },
		"empty tag":    func(w http.ResponseWriter) { _, _ = w.Write([]byte(`{}`)) },
		"four numbers": func(w http.ResponseWriter) { _, _ = w.Write([]byte(`{"tag_name":"v1.2.3.4"}`)) },
	}
	for name, h := range cases {
		srv, cfg := serve(t, map[string]func(http.ResponseWriter){latestPath(): h})
		if _, err := updater(srv, cfg, "1.0.0", "").Check(); err == nil {
			t.Errorf("%s: expected an error", name)
		}
	}
}

func TestApplyFailures(t *testing.T) {
	t.Parallel()
	base := "/lukassto/latex-acronym-automatic-sorter-test/releases/download/v1.2.0/"
	name := "sokrat_1.2.0_linux_amd64.tar.gz"
	good := archive(t, "sokrat", "NEW")
	sum := sha256.Sum256(good)
	sums := hex.EncodeToString(sum[:]) + "  " + name + "\n"
	noBinary := archive(t, "README", "x")
	noBinarySum := sha256.Sum256(noBinary)
	huge := bytes.Repeat([]byte("a"), maxDownload+10)
	cases := map[string]map[string]func(http.ResponseWriter){
		"checksums missing": {},
		"archive missing":   {base + "checksums.txt": func(w http.ResponseWriter) { _, _ = w.Write([]byte(sums)) }},
		"archive is not gzip": {
			base + "checksums.txt": func(w http.ResponseWriter) {
				s := sha256.Sum256([]byte("junk"))
				_, _ = w.Write([]byte(hex.EncodeToString(s[:]) + "  " + name + "\n"))
			},
			base + name: func(w http.ResponseWriter) { _, _ = w.Write([]byte("junk")) },
		},
		"archive without the binary": {
			base + "checksums.txt": func(w http.ResponseWriter) {
				_, _ = w.Write([]byte(hex.EncodeToString(noBinarySum[:]) + "  " + name + "\n"))
			},
			base + name: func(w http.ResponseWriter) { _, _ = w.Write(noBinary) },
		},
		"oversized download": {
			base + "checksums.txt": func(w http.ResponseWriter) { _, _ = w.Write([]byte(sums)) },
			base + name:            func(w http.ResponseWriter) { _, _ = w.Write(huge) },
		},
	}
	for label, routes := range cases {
		srv, cfg := serve(t, routes)
		exe := filepath.Join(t.TempDir(), "sokrat")
		if err := os.WriteFile(exe, []byte("OLD"), 0o755); err != nil {
			t.Fatal(err)
		}
		u := updater(srv, cfg, "1.0.0", exe)
		if _, err := u.Apply(Status{Current: "1.0.0", Latest: "1.2.0", Newer: true}); err == nil {
			t.Errorf("%s: expected an error", label)
		}
		if b, _ := os.ReadFile(exe); string(b) != "OLD" {
			t.Errorf("%s: binary was changed: %q", label, b)
		}
	}
}

func TestChecksumLineMustMatchTheArchiveName(t *testing.T) {
	t.Parallel()
	base := "/lukassto/latex-acronym-automatic-sorter-test/releases/download/v1.2.0/"
	srv, cfg := serve(t, map[string]func(http.ResponseWriter){
		base + "checksums.txt": func(w http.ResponseWriter) {
			_, _ = w.Write([]byte("abc  sokrat_1.2.0_linux_amd64.tar.gz.sig\n\nmalformed line\n"))
		},
	})
	_, err := updater(srv, cfg, "1.0.0", filepath.Join(t.TempDir(), "x")).Apply(Status{Latest: "1.2.0"})
	if !errors.Is(err, ErrNoAsset) {
		t.Fatalf("got %v", err)
	}
}

func TestCheckPrereleaseTagWithoutV(t *testing.T) {
	t.Parallel()
	srv, cfg := serve(t, map[string]func(http.ResponseWriter){
		latestPath(): func(w http.ResponseWriter) { _, _ = w.Write([]byte(`{"tag_name":"2.0.0"}`)) },
	})
	st, err := updater(srv, cfg, "v1.9.9", "").Check()
	if err != nil || !st.Newer || st.Latest != "2.0.0" {
		t.Fatalf("st=%+v err=%v", st, err)
	}
}

// fakeExec records the provenance command instead of running it.
type fakeExec struct {
	missing bool
	fail    bool
	gotName string
	gotArgs []string
	gotFile []byte
}

func (f *fakeExec) LookPath(name string) (string, error) {
	if f.missing {
		return "", errors.New("not found")
	}
	return "/usr/bin/" + name, nil
}

func (f *fakeExec) Run(name string, args ...string) ([]byte, error) {
	f.gotName, f.gotArgs = name, args
	// The archive is handed to the tool as a file that exists during the call.
	for _, a := range args {
		if b, err := os.ReadFile(a); err == nil {
			f.gotFile = b
		}
	}
	if f.fail {
		return []byte("no matching attestation"), errors.New("exit 1")
	}
	return []byte("ok"), nil
}

func applyWith(t *testing.T, fx *fakeExec, mutate func(*config.Update)) (Outcome, string, error) {
	t.Helper()
	srv, cfg := release(t, "v1.2.0", "")
	if mutate != nil {
		mutate(&cfg)
	}
	exe := filepath.Join(t.TempDir(), "sokrat")
	if err := os.WriteFile(exe, []byte("OLD"), 0o755); err != nil {
		t.Fatal(err)
	}
	u := updater(srv, cfg, "1.1.0", exe)
	u.Exec = fx
	st, _ := u.Check()
	out, err := u.Apply(st)
	b, _ := os.ReadFile(exe)
	return out, string(b), err
}

func TestAttestationRunsWithConfiguredArguments(t *testing.T) {
	t.Parallel()
	fx := &fakeExec{}
	out, bin, err := applyWith(t, fx, nil)
	if err != nil || !out.Attested || bin != "NEW BINARY" {
		t.Fatalf("out=%+v err=%v bin=%q", out, err, bin)
	}
	joined := strings.Join(fx.gotArgs, " ")
	for _, want := range []string{"attestation verify", "--repo lukassto/latex-acronym-automatic-sorter-test", "--source-ref refs/tags/v1.2.0", "sokrat_1.2.0_linux_amd64.tar.gz"} {
		if !strings.Contains(joined, want) {
			t.Errorf("args %q lack %q", joined, want)
		}
	}
	if fx.gotName != "gh" || len(fx.gotFile) == 0 {
		t.Errorf("tool=%q archive passed=%d bytes", fx.gotName, len(fx.gotFile))
	}
}

func TestAttestationFailureAbortsAndKeepsOldBinary(t *testing.T) {
	t.Parallel()
	_, bin, err := applyWith(t, &fakeExec{fail: true}, nil)
	if !errors.Is(err, ErrAttestation) || !strings.Contains(err.Error(), "no matching attestation") || bin != "OLD" {
		t.Fatalf("err=%v bin=%q", err, bin)
	}
}

func TestMissingToolWarnsOrFailsDependingOnConfig(t *testing.T) {
	t.Parallel()
	out, bin, err := applyWith(t, &fakeExec{missing: true}, nil)
	if err != nil || out.Attested || bin != "NEW BINARY" {
		t.Fatalf("lenient: out=%+v err=%v bin=%q", out, err, bin)
	}
	_, bin, err = applyWith(t, &fakeExec{missing: true}, func(u *config.Update) { u.RequireAttestation = true })
	if !errors.Is(err, ErrNoAttestationTool) || bin != "OLD" {
		t.Fatalf("strict: err=%v bin=%q", err, bin)
	}
}

func TestChecksumFileAcceptsBinaryMarker(t *testing.T) {
	t.Parallel()
	_, cfg := release(t, "v1.2.0", "")
	arc := archive(t, "sokrat", "NEW BINARY")
	sum := sha256.Sum256(arc)
	base := "/" + cfg.Repo + "/releases/download/v1.2.0/"
	mux := http.NewServeMux()
	mux.HandleFunc(base+"checksums.txt", func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte(hex.EncodeToString(sum[:]) + " *sokrat_1.2.0_linux_amd64.tar.gz\n"))
	})
	mux.HandleFunc(base+"sokrat_1.2.0_linux_amd64.tar.gz", func(w http.ResponseWriter, _ *http.Request) { _, _ = w.Write(arc) })
	srv2 := httptest.NewServer(mux)
	t.Cleanup(srv2.Close)
	cfg.APIURL, cfg.DownloadURL = srv2.URL, srv2.URL
	exe := filepath.Join(t.TempDir(), "sokrat")
	if err := os.WriteFile(exe, []byte("OLD"), 0o755); err != nil {
		t.Fatal(err)
	}
	if _, err := updater(srv2, cfg, "1.1.0", exe).Apply(Status{Latest: "1.2.0"}); err != nil {
		t.Fatal(err)
	}
	if b, _ := os.ReadFile(exe); string(b) != "NEW BINARY" {
		t.Fatalf("binary %q", b)
	}
}

func TestRedirectToPlainHTTPHostIsRefused(t *testing.T) {
	t.Parallel()
	// The injected client follows redirects without a policy, so the updater itself must notice.
	redirector := &fakeHTTP{resp: func(req *http.Request) (*http.Response, error) {
		r := httptest.NewRecorder()
		_, _ = r.WriteString(`{"tag_name":"v9.9.9"}`)
		res := r.Result()
		u, _ := url.Parse("http://evil.example/repos/x")
		res.Request = &http.Request{URL: u}
		return res, nil
	}}
	cfg, _ := config.Defaults()
	u := &Updater{Cfg: cfg.Update, HTTP: redirector, Current: "1.0.0", Exec: &fakeExec{missing: true}}
	if _, err := u.Check(); err == nil || !strings.Contains(err.Error(), "unsafe") {
		t.Fatalf("got %v", err)
	}
}

type fakeHTTP struct {
	resp func(*http.Request) (*http.Response, error)
}

func (f *fakeHTTP) Do(req *http.Request) (*http.Response, error) { return f.resp(req) }

func TestExtractRefusesOversizedEntry(t *testing.T) {
	t.Parallel()
	big := bytes.Repeat([]byte("x"), maxDownload+1)
	if _, err := extract(archive(t, "sokrat", string(big)), "sokrat"); err == nil || !strings.Contains(err.Error(), "larger") {
		t.Fatalf("got %v", err)
	}
}
