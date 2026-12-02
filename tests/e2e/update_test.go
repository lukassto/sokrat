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
	"strconv"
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

// noTool is a provenance tool that cannot exist, so the tests never call a real gh.
const noTool = "sokrat-e2e-no-such-tool"

func updateConfig(srv *httptest.Server, extra string) string {
	return "[update]\nrepo = \"" + updateRepo + "\"\napi_url = \"" + srv.URL + "\"\ndownload_url = \"" + srv.URL + "\"\n" + extra
}

// configFile writes a config outside any project: update settings are only
// accepted from an explicit file, never from one found by the upward search.
func configFile(t *testing.T, toml string) string {
	t.Helper()
	p := filepath.Join(t.TempDir(), "update.toml")
	if err := os.WriteFile(p, []byte(toml), 0o600); err != nil {
		t.Fatal(err)
	}
	return p
}

// fakeTool writes an executable script that exits with code and returns its path.
func fakeTool(t *testing.T, code int) string {
	t.Helper()
	p := filepath.Join(t.TempDir(), "fake-gh")
	body := "#!/bin/sh\necho \"fake provenance tool: $*\"\nexit " + strconv.Itoa(code) + "\n"
	if err := os.WriteFile(p, []byte(body), 0o755); err != nil {
		t.Fatal(err)
	}
	return p
}

func TestUpdateCheckReportsNewerRelease(t *testing.T) {
	t.Parallel()
	srv := releaseServer(t, "v"+latestVersion, "")
	dir := project(t, nil)
	r := sokrat(t, dir, nil, "--config", configFile(t, updateConfig(srv, "")), "update", "--check")
	mustCode(t, r, 1)
	mustContain(t, "stdout", r.Stdout, "update available: "+releaseVersion+" -> "+latestVersion)

	same := releaseServer(t, "v"+releaseVersion, "")
	r = sokrat(t, dir, nil, "--config", configFile(t, updateConfig(same, "")), "update", "--check")
	mustCode(t, r, 0)
	mustContain(t, "stdout", r.Stdout, "is the latest release")
}

func TestUpdateReplacesTheBinaryAfterChecksum(t *testing.T) {
	t.Parallel()
	srv := releaseServer(t, "v"+latestVersion, "")
	dir := project(t, nil)
	cfg := configFile(t, updateConfig(srv, "attestation_tool = \""+noTool+"\"\n"))
	exe := installedCopy(t)
	r := runBinary(t, exe, dir, nil, "--config", cfg, "update")
	mustCode(t, r, 0)
	mustContain(t, "stdout", r.Stdout, "updated "+releaseVersion+" -> "+latestVersion)
	mustContain(t, "stdout", r.Stdout, "downloading "+latestVersion+" from 127.0.0.1")
	mustContain(t, "stderr", r.Stderr, "build provenance was NOT verified")
	if got := read(t, exe); got != stubBinary {
		t.Fatalf("binary was not replaced: %q", got)
	}
}

func TestUpdateWithWrongChecksumLeavesTheBinaryUntouched(t *testing.T) {
	t.Parallel()
	srv := releaseServer(t, "v"+latestVersion, "00000000000000000000000000000000000000000000000000000000000000aa")
	dir := project(t, nil)
	cfg := configFile(t, updateConfig(srv, "attestation_tool = \""+noTool+"\"\n"))
	exe := installedCopy(t)
	before := read(t, exe)
	r := runBinary(t, exe, dir, nil, "--config", cfg, "update")
	mustCode(t, r, 3)
	mustContain(t, "stderr", r.Stderr, "does not match checksums.txt, nothing was changed")
	if read(t, exe) != before {
		t.Fatal("binary changed despite the checksum mismatch")
	}
}

func TestUpdateFailures(t *testing.T) {
	t.Parallel()
	dir := project(t, nil)
	r := sokrat(t, dir, nil, "--config", configFile(t, "[update]\napi_url = \"http://127.0.0.1:1\"\n"), "update", "--check")
	mustCode(t, r, 3)
	mustContain(t, "stderr", r.Stderr, "update failed")

	srv := releaseServer(t, "v"+latestVersion, "")
	r = runBinary(t, devBinary, dir, nil, "--config", configFile(t, updateConfig(srv, "")), "update")
	mustCode(t, r, 1)
	mustContain(t, "stderr", r.Stderr, "development build")
}

func TestUpdateSettingsInADiscoveredProjectFileAreRefused(t *testing.T) {
	t.Parallel()
	srv := releaseServer(t, "v"+latestVersion, "")
	dir := project(t, map[string]string{".sokrat.toml": updateConfig(srv, "")})
	for _, cmd := range []string{"update", "sort", "doctor", "config"} {
		r := sokrat(t, dir, nil, cmd)
		mustCode(t, r, 2)
		mustContain(t, cmd+" stderr", r.Stderr, "Update settings are only accepted in the user config")
	}
}

func TestUpdateSettingsFromTheUserConfigAreHonoured(t *testing.T) {
	t.Parallel()
	srv := releaseServer(t, "v"+latestVersion, "")
	home := t.TempDir()
	userDir := filepath.Join(home, ".config", "sokrat")
	if err := os.MkdirAll(userDir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(userDir, "config.toml"), []byte(updateConfig(srv, "")), 0o600); err != nil {
		t.Fatal(err)
	}
	r := sokrat(t, project(t, nil), []string{"HOME=" + home}, "update", "--check")
	mustCode(t, r, 1)
	mustContain(t, "stdout", r.Stdout, "update available")
}

func TestUpdateVerifiesProvenanceWithTheConfiguredTool(t *testing.T) {
	t.Parallel()
	srv := releaseServer(t, "v"+latestVersion, "")
	dir := project(t, nil)

	ok := configFile(t, updateConfig(srv, "attestation_tool = \""+fakeTool(t, 0)+"\"\n"))
	exe := installedCopy(t)
	r := runBinary(t, exe, dir, nil, "--config", ok, "update")
	mustCode(t, r, 0)
	mustContain(t, "stdout", r.Stdout, "build provenance verified")
	if read(t, exe) != stubBinary {
		t.Fatal("binary was not replaced after a good provenance check")
	}

	bad := configFile(t, updateConfig(srv, "attestation_tool = \""+fakeTool(t, 1)+"\"\n"))
	exe = installedCopy(t)
	before := read(t, exe)
	r = runBinary(t, exe, dir, nil, "--config", bad, "update")
	mustCode(t, r, 3)
	mustContain(t, "stderr", r.Stderr, "build provenance check failed, nothing was changed")
	if read(t, exe) != before {
		t.Fatal("binary changed despite the failed provenance check")
	}
}

func TestUpdateCanRequireTheProvenanceTool(t *testing.T) {
	t.Parallel()
	srv := releaseServer(t, "v"+latestVersion, "")
	cfg := configFile(t, updateConfig(srv, "attestation_tool = \""+noTool+"\"\nrequire_attestation = true\n"))
	exe := installedCopy(t)
	before := read(t, exe)
	r := runBinary(t, exe, project(t, nil), nil, "--config", cfg, "update")
	mustCode(t, r, 3)
	mustContain(t, "stderr", r.Stderr, "is required to verify build provenance")
	if read(t, exe) != before {
		t.Fatal("binary changed although the tool is required and missing")
	}
}
