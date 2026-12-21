package update

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"context"
	"crypto/sha256"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const newBinary = "new binary"

const asset = "ff_linux_arm64.tar.gz"

// archive packs name, content pairs.
func archive(files ...string) string {
	var buf bytes.Buffer
	gz := gzip.NewWriter(&buf)
	tw := tar.NewWriter(gz)
	for i := 0; i < len(files); i += 2 {
		_ = tw.WriteHeader(&tar.Header{Name: files[i], Mode: 0o755, Size: int64(len(files[i+1])), Typeflag: tar.TypeReg})
		_, _ = tw.Write([]byte(files[i+1]))
	}
	tw.Close()
	gz.Close()
	return buf.String()
}

var release = archive("ff", newBinary, "bin/fd", "new fd", "uninstall.sh", "new uninstall")

func sums(content, name string) string {
	return fmt.Sprintf("%x  other\n%x  %s\n", sha256.Sum256(nil), sha256.Sum256([]byte(content)), name)
}

// setup serves release v1.1.0 and installs a v1.0.0 binary. Handlers in
// override replace the normal responses.
func setup(t *testing.T, override map[string]http.HandlerFunc) (u Updater, requests *[]string) {
	t.Helper()
	const base = "/releases/download/v1.1.0/"
	routes := map[string]http.HandlerFunc{
		"/releases/latest": func(w http.ResponseWriter, r *http.Request) {
			http.Redirect(w, r, "/releases/tag/v1.1.0", http.StatusFound)
		},
		// GitHub redirects downloads to another host.
		base + asset: func(w http.ResponseWriter, r *http.Request) {
			http.Redirect(w, r, "/cdn", http.StatusFound)
		},
		"/cdn": func(w http.ResponseWriter, r *http.Request) { fmt.Fprint(w, release) },
		base + "checksums.txt": func(w http.ResponseWriter, r *http.Request) {
			fmt.Fprint(w, sums(release, asset))
		},
	}
	for path, h := range override {
		routes[path] = h
	}
	requests = new([]string)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		*requests = append(*requests, r.URL.Path)
		if h := routes[r.URL.Path]; h != nil {
			h(w, r)
			return
		}
		http.NotFound(w, r)
	}))
	t.Cleanup(server.Close)

	exe := filepath.Join(t.TempDir(), "ff")
	if err := os.WriteFile(exe, []byte("old"), 0o755); err != nil {
		t.Fatal(err)
	}
	return Updater{
		BaseURL: server.URL + "/releases", Current: "v1.0.0", ExePath: exe,
		GOOS: "linux", GOARCH: "arm64", Client: server.Client(),
	}, requests
}

func expectFile(t *testing.T, path, want string) {
	t.Helper()
	got, err := os.ReadFile(path)
	if err != nil || string(got) != want {
		t.Errorf("%s holds %q, %v; want %q", path, got, err, want)
	}
}

// expectEntries checks for leftover temporary files.
func expectEntries(t *testing.T, dir string, want ...string) {
	t.Helper()
	entries, _ := os.ReadDir(dir)
	var got []string
	for _, e := range entries {
		got = append(got, e.Name())
	}
	if strings.Join(got, " ") != strings.Join(want, " ") {
		t.Errorf("%s holds %q, want %q", dir, got, want)
	}
}

func TestUpdate(t *testing.T) {
	u, _ := setup(t, nil)
	var out bytes.Buffer
	if err := u.Run(context.Background(), &out); err != nil {
		t.Fatal(err)
	}
	if want := "✅ Updated: v1.0.0 → v1.1.0\n"; out.String() != want {
		t.Errorf("stdout %q, want %q", out.String(), want)
	}
	expectFile(t, u.ExePath, newBinary)
	dir := filepath.Dir(u.ExePath)
	expectFile(t, filepath.Join(dir, "bin/fd"), "new fd")
	expectFile(t, filepath.Join(dir, "uninstall.sh"), "new uninstall")
	expectEntries(t, dir, "bin", "ff", "uninstall.sh")
	if info, _ := os.Stat(u.ExePath); info.Mode().Perm() != 0o755 {
		t.Errorf("mode %v", info.Mode())
	}
}

func TestAlreadyLatest(t *testing.T) {
	u, requests := setup(t, nil)
	u.Current = "v1.1.0"
	var out bytes.Buffer
	if err := u.Run(context.Background(), &out); err != nil {
		t.Fatal(err)
	}
	if want := "✅ Already up to date (v1.1.0)\n"; out.String() != want {
		t.Errorf("stdout %q, want %q", out.String(), want)
	}
	if len(*requests) != 1 {
		t.Errorf("requests: %q", *requests)
	}
	expectFile(t, u.ExePath, "old")
}

func TestFailuresKeepOldBinary(t *testing.T) {
	text := func(s string) http.HandlerFunc {
		return func(w http.ResponseWriter, r *http.Request) { fmt.Fprint(w, s) }
	}
	const sumsPath = "/releases/download/v1.1.0/checksums.txt"
	cases := map[string]map[string]http.HandlerFunc{
		"checksum mismatch": {sumsPath: text(sums("something else", asset))},
		"no checksum":       {sumsPath: text(sums(release, "ff_linux_amd64.tar.gz"))},
		"checksums missing": {sumsPath: http.NotFound},
		"binary missing":    {"/cdn": http.NotFound},
		"cut off": {"/cdn": func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Length", "100")
			fmt.Fprint(w, "cut")
		}},
		"no release": {"/releases/latest": func(w http.ResponseWriter, r *http.Request) {
			http.Redirect(w, r, "/releases", http.StatusFound)
		}},
		"latest missing": {"/releases/latest": http.NotFound},
	}
	for name, override := range cases {
		t.Run(name, func(t *testing.T) {
			u, _ := setup(t, override)
			var out bytes.Buffer
			if err := u.Run(context.Background(), &out); err == nil {
				t.Error("no error")
			}
			if out.Len() != 0 {
				t.Errorf("stdout %q", out.String())
			}
			expectFile(t, u.ExePath, "old")
			expectEntries(t, filepath.Dir(u.ExePath), "ff")
		})
	}
}

func TestBadArchives(t *testing.T) {
	for name, content := range map[string]string{
		"not an archive": "plain text",
		"no ff":          archive("bin/fd", "new fd"),
		"escapes":        archive("../evil", "x", "ff", newBinary),
	} {
		t.Run(name, func(t *testing.T) {
			u, _ := setup(t, map[string]http.HandlerFunc{
				"/cdn": func(w http.ResponseWriter, r *http.Request) { fmt.Fprint(w, content) },
				"/releases/download/v1.1.0/checksums.txt": func(w http.ResponseWriter, r *http.Request) {
					fmt.Fprint(w, sums(content, asset))
				},
			})
			if err := u.Run(context.Background(), &bytes.Buffer{}); err == nil {
				t.Error("no error")
			}
			expectFile(t, u.ExePath, "old")
			expectEntries(t, filepath.Dir(u.ExePath), "ff")
			if _, err := os.Stat(filepath.Join(filepath.Dir(u.ExePath), "../evil")); err == nil {
				t.Error("wrote outside the directory")
			}
		})
	}
}

func TestDevBuild(t *testing.T) {
	u, requests := setup(t, nil)
	u.Current = "dev"
	err := u.Run(context.Background(), &bytes.Buffer{})
	if err == nil || !strings.Contains(err.Error(), "development build") {
		t.Errorf("error %v", err)
	}
	if len(*requests) != 0 {
		t.Errorf("requests: %q", *requests)
	}
}

func TestSymlink(t *testing.T) {
	u, _ := setup(t, nil)
	target, link := u.ExePath, filepath.Join(t.TempDir(), "ff")
	if err := os.Symlink(target, link); err != nil {
		t.Fatal(err)
	}
	u.ExePath = link
	if err := u.Run(context.Background(), &bytes.Buffer{}); err != nil {
		t.Fatal(err)
	}
	if got, _ := os.Readlink(link); got != target {
		t.Errorf("link points to %q", got)
	}
	expectFile(t, target, newBinary)
}
