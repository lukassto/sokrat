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
	"os"
	"path/filepath"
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
	return &Updater{Cfg: u, HTTP: srv.Client(), OS: "linux", Arch: "amd64", Current: current, Exe: exe}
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
	if err := u.Apply(st); err != nil {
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
	if err := u.Apply(st); !errors.Is(err, ErrChecksum) {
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
	if err := u.Apply(st); !errors.Is(err, ErrNoAsset) {
		t.Fatalf("got %v", err)
	}
}
