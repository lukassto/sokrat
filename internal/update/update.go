// Package update replaces the running binary with the latest release after
// checking the SHA-256 of the archive against the release's checksums file.
package update

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"

	"github.com/lukassto/latex-acronym-automatic-sorter-test/internal/config"
)

// Errors the caller maps to messages.
var (
	// ErrChecksum means the archive does not match checksums.txt.
	ErrChecksum = errors.New("checksum mismatch")
	// ErrNoAsset means checksums.txt lists no archive for this platform.
	ErrNoAsset = errors.New("no archive for this platform")
	// ErrUnknownVersion means the running version is not a release number.
	ErrUnknownVersion = errors.New("current version is not a release")
)

// maxDownload bounds one download in bytes.
const maxDownload = 200 << 20

// HTTP is the part of an HTTP client the updater needs.
type HTTP interface {
	Do(req *http.Request) (*http.Response, error)
}

// Updater talks to a release host.
type Updater struct {
	Cfg     config.Update
	HTTP    HTTP
	OS      string
	Arch    string
	Current string
	// Exe is the path of the binary to replace.
	Exe string
}

// Status is the result of comparing versions.
type Status struct {
	Current string
	Latest  string
	// Newer reports whether Latest is newer than Current.
	Newer bool
}

var semverRe = regexp.MustCompile(`^v?(\d+)\.(\d+)\.(\d+)$`)

// Check asks the release host for the latest version.
func (u *Updater) Check() (Status, error) {
	var rel struct {
		Tag string `json:"tag_name"`
	}
	body, err := u.get(u.Cfg.APIURL + "/repos/" + u.Cfg.Repo + "/releases/latest")
	if err != nil {
		return Status{}, err
	}
	if err := json.Unmarshal(body, &rel); err != nil {
		return Status{}, err
	}
	latest := strings.TrimPrefix(rel.Tag, "v")
	cur, ok := parse(u.Current)
	lat, ok2 := parse(latest)
	if !ok2 {
		return Status{}, fmt.Errorf("release tag %q is not a version", rel.Tag)
	}
	st := Status{Current: u.Current, Latest: latest}
	if !ok {
		return st, ErrUnknownVersion
	}
	st.Newer = lat[0] > cur[0] || lat[0] == cur[0] && (lat[1] > cur[1] || lat[1] == cur[1] && lat[2] > cur[2])
	return st, nil
}

// Apply downloads the release named by st, verifies it and replaces u.Exe.
func (u *Updater) Apply(st Status) error {
	base := u.Cfg.DownloadURL + "/" + u.Cfg.Repo + "/releases/download/v" + st.Latest + "/"
	asset := strings.NewReplacer("{name}", u.Cfg.Binary, "{version}", st.Latest, "{os}", u.OS, "{arch}", u.Arch).Replace(u.Cfg.AssetTemplate)
	sums, err := u.get(base + u.Cfg.Checksums)
	if err != nil {
		return err
	}
	want := ""
	for _, line := range strings.Split(string(sums), "\n") {
		if f := strings.Fields(line); len(f) == 2 && f[1] == asset {
			want = strings.ToLower(f[0])
		}
	}
	if want == "" {
		return fmt.Errorf("%w: %s", ErrNoAsset, asset)
	}
	archive, err := u.get(base + asset)
	if err != nil {
		return err
	}
	sum := sha256.Sum256(archive)
	if hex.EncodeToString(sum[:]) != want {
		return ErrChecksum
	}
	bin, err := extract(archive, u.Cfg.Binary)
	if err != nil {
		return err
	}
	return replace(u.Exe, bin)
}

func (u *Updater) get(url string) ([]byte, error) {
	req, err := http.NewRequest(http.MethodGet, url, http.NoBody)
	if err != nil {
		return nil, err
	}
	resp, err := u.HTTP.Do(req)
	if err != nil {
		return nil, err
	}
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("%s: HTTP %d", url, resp.StatusCode)
	}
	data, err := io.ReadAll(io.LimitReader(resp.Body, maxDownload+1))
	if err != nil {
		return nil, err
	}
	if len(data) > maxDownload {
		return nil, fmt.Errorf("%s: larger than %d bytes", url, maxDownload)
	}
	return data, nil
}

func parse(v string) ([3]int, bool) {
	m := semverRe.FindStringSubmatch(v)
	if m == nil {
		return [3]int{}, false
	}
	var out [3]int
	for i := range out {
		out[i], _ = strconv.Atoi(m[i+1])
	}
	return out, true
}

// extract returns the regular file named name from a tar.gz archive.
func extract(archive []byte, name string) ([]byte, error) {
	zr, err := gzip.NewReader(bytes.NewReader(archive))
	if err != nil {
		return nil, err
	}
	tr := tar.NewReader(zr)
	for {
		h, err := tr.Next()
		if errors.Is(err, io.EOF) {
			return nil, fmt.Errorf("archive has no %s", name)
		}
		if err != nil {
			return nil, err
		}
		if h.Typeflag == tar.TypeReg && h.Name == name {
			return io.ReadAll(io.LimitReader(tr, maxDownload))
		}
	}
}

// replace swaps the file at path for data in one rename.
func replace(path string, data []byte) error {
	tmp, err := os.CreateTemp(filepath.Dir(path), ".sokrat-update-*")
	if err != nil {
		return err
	}
	name := tmp.Name()
	_, err = tmp.Write(data)
	if err == nil {
		err = tmp.Chmod(0o755)
	}
	if cerr := tmp.Close(); err == nil {
		err = cerr
	}
	if err == nil {
		err = os.Rename(name, path)
	}
	if err != nil {
		_ = os.Remove(name)
	}
	return err
}
