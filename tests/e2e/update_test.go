package e2e

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"encoding/hex"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"runtime"
	"testing"
)

const (
	updateRepo    = "example/sokrat"
	latestVersion = "9.9.9"
	stubBinary    = "#!/bin/sh\necho stub\n"
)

func tarGz(t *testing.T, name, content string) []byte {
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
	if err := tw.Close(); err != nil {
		t.Fatal(err)
	}
	if err := zw.Close(); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

// releaseServer serves a fake release. A non-empty badSum is published in
// checksums.txt instead of the real digest.
func releaseServer(t *testing.T, tag, badSum string) *httptest.Server {
	t.Helper()
	archive := tarGz(t, "sokrat", stubBinary)
	sum := sha256.Sum256(archive)
	digest := hex.EncodeToString(sum[:])
	if badSum != "" {
		digest = badSum
	}
	asset := "sokrat_" + latestVersion + "_" + runtime.GOOS + "_" + runtime.GOARCH + ".tar.gz"
	base := "/" + updateRepo + "/releases/download/v" + latestVersion + "/"
	mux := http.NewServeMux()
	mux.HandleFunc("/repos/"+updateRepo+"/releases/latest", func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte(`{"tag_name":"` + tag + `"}`))
	})
	mux.HandleFunc(base+"checksums.txt", func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte(digest + "  " + asset + "\n"))
	})
	mux.HandleFunc(base+asset, func(w http.ResponseWriter, _ *http.Request) { _, _ = w.Write(archive) })
	srv := httptest.NewServer(mux)
	t.Cleanup(srv.Close)
	return srv
}

// installedCopy copies the release binary so that update can replace it.
func installedCopy(t *testing.T) string {
	t.Helper()
	data, err := os.ReadFile(binary)
	if err != nil {
		t.Fatal(err)
	}
	p := filepath.Join(t.TempDir(), filepath.Base(binary))
	if err := os.WriteFile(p, data, 0o755); err != nil {
		t.Fatal(err)
	}
	return p
}

func updateConfig(srv *httptest.Server) string {
	return "[update]\nrepo = \"" + updateRepo + "\"\napi_url = \"" + srv.URL + "\"\ndownload_url = \"" + srv.URL + "\"\n"
}

func TestUpdateCheckReportsNewerRelease(t *testing.T) {
	t.Parallel()
	srv := releaseServer(t, "v"+latestVersion, "")
	dir := project(t, map[string]string{".sokrat.toml": updateConfig(srv)})
	r := sokrat(t, dir, nil, "update", "--check")
	mustCode(t, r, 1)
	mustContain(t, "stdout", r.Stdout, "update available: "+releaseVersion+" -> "+latestVersion)

	same := releaseServer(t, "v"+releaseVersion, "")
	dir = project(t, map[string]string{".sokrat.toml": updateConfig(same)})
	r = sokrat(t, dir, nil, "update", "--check")
	mustCode(t, r, 0)
	mustContain(t, "stdout", r.Stdout, "is the latest release")
}

func TestUpdateReplacesTheBinaryAfterChecksum(t *testing.T) {
	t.Parallel()
	srv := releaseServer(t, "v"+latestVersion, "")
	dir := project(t, map[string]string{".sokrat.toml": updateConfig(srv)})
	exe := installedCopy(t)
	r := runBinary(t, exe, dir, nil, "update")
	mustCode(t, r, 0)
	mustContain(t, "stdout", r.Stdout, "updated "+releaseVersion+" -> "+latestVersion)
	if got := read(t, exe); got != stubBinary {
		t.Fatalf("binary was not replaced: %q", got)
	}
}

func TestUpdateWithWrongChecksumLeavesTheBinaryUntouched(t *testing.T) {
	t.Parallel()
	srv := releaseServer(t, "v"+latestVersion, "00000000000000000000000000000000000000000000000000000000000000aa")
	dir := project(t, map[string]string{".sokrat.toml": updateConfig(srv)})
	exe := installedCopy(t)
	before := read(t, exe)
	r := runBinary(t, exe, dir, nil, "update")
	mustCode(t, r, 3)
	mustContain(t, "stderr", r.Stderr, "does not match checksums.txt, nothing was changed")
	if read(t, exe) != before {
		t.Fatal("binary changed despite the checksum mismatch")
	}
}

func TestUpdateFailures(t *testing.T) {
	t.Parallel()
	dir := project(t, map[string]string{".sokrat.toml": "[update]\napi_url = \"http://127.0.0.1:1\"\n"})
	r := sokrat(t, dir, nil, "update", "--check")
	mustCode(t, r, 3)
	mustContain(t, "stderr", r.Stderr, "update failed")

	srv := releaseServer(t, "v"+latestVersion, "")
	dir = project(t, map[string]string{".sokrat.toml": updateConfig(srv)})
	r = runBinary(t, devBinary, dir, nil, "update")
	mustCode(t, r, 1)
	mustContain(t, "stderr", r.Stderr, "development build")
}
