// Package update replaces ff and the tools shipped with it with the latest
// release.
package update

import (
	"archive/tar"
	"bufio"
	"compress/gzip"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strings"
)

// BaseURL is where ff's releases are published.
const BaseURL = "https://github.com/the0807/ff/releases"

// Updater describes the installed binary and where to find new ones.
type Updater struct {
	BaseURL string
	Current string // installed version, such as "v1.0.0"
	ExePath string
	GOOS    string
	GOARCH  string
	Client  *http.Client
}

// Run installs the latest release. On error the old binary stays in place.
func (u Updater) Run(ctx context.Context, stdout io.Writer) error {
	if u.Current == "dev" {
		return errors.New("this is a development build; use install.sh to install a release")
	}
	latest, err := u.latest(ctx)
	if err != nil {
		return err
	}
	if latest == u.Current {
		fmt.Fprintf(stdout, "✅ Already up to date (%s)\n", latest)
		return nil
	}
	name := fmt.Sprintf("ff_%s_%s.tar.gz", u.GOOS, u.GOARCH)
	base := u.BaseURL + "/download/" + latest + "/"
	want, err := u.checksum(ctx, base+"checksums.txt", name)
	if err != nil {
		return err
	}
	if err := u.replace(ctx, base+name, want); err != nil {
		return err
	}
	fmt.Fprintf(stdout, "✅ Updated: %s → %s\n", u.Current, latest)
	return nil
}

// latest reads the newest version from the redirect of the "latest" page,
// which unlike the GitHub API has no strict rate limit.
func (u Updater) latest(ctx context.Context) (string, error) {
	client := *u.Client
	client.CheckRedirect = func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u.BaseURL+"/latest", nil)
	if err != nil {
		return "", err
	}
	resp, err := client.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	location, err := resp.Location()
	if err != nil || path.Base(path.Dir(location.Path)) != "tag" {
		return "", fmt.Errorf("no release found at %s", req.URL)
	}
	return path.Base(location.Path), nil
}

func (u Updater) get(ctx context.Context, url string) (io.ReadCloser, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, err
	}
	resp, err := u.Client.Do(req)
	if err != nil {
		return nil, err
	}
	if resp.StatusCode != http.StatusOK {
		resp.Body.Close()
		return nil, fmt.Errorf("download failed: %s: %s", url, resp.Status)
	}
	return resp.Body, nil
}

func (u Updater) checksum(ctx context.Context, url, name string) (string, error) {
	body, err := u.get(ctx, url)
	if err != nil {
		return "", err
	}
	defer body.Close()
	scanner := bufio.NewScanner(body)
	for scanner.Scan() {
		if fields := strings.Fields(scanner.Text()); len(fields) == 2 && fields[1] == name {
			return fields[0], nil
		}
	}
	if err := scanner.Err(); err != nil {
		return "", err
	}
	return "", fmt.Errorf("no checksum for %s", name)
}

// replace downloads the archive at url into a temporary directory next to the
// binary, then renames each file into place. ff comes last, so a failure
// leaves a working old ff that can update again.
func (u Updater) replace(ctx context.Context, url, want string) error {
	exe, err := filepath.EvalSymlinks(u.ExePath)
	if err != nil {
		return err
	}
	dir := filepath.Dir(exe)
	tmp, err := os.MkdirTemp(dir, ".ff-update-*")
	if err != nil {
		return err
	}
	defer os.RemoveAll(tmp)

	archive := filepath.Join(tmp, "archive")
	if err := u.download(ctx, url, want, archive); err != nil {
		return err
	}
	files, err := extract(archive, filepath.Join(tmp, "files"))
	if err != nil {
		return fmt.Errorf("invalid archive %s: %w", url, err)
	}
	if !slices.Contains(files, "ff") {
		return fmt.Errorf("invalid archive %s: ff is missing", url)
	}
	for _, name := range files {
		if name == "ff" {
			continue
		}
		target := filepath.Join(dir, name)
		if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
			return err
		}
		if err := os.Rename(filepath.Join(tmp, "files", name), target); err != nil {
			return err
		}
	}
	return os.Rename(filepath.Join(tmp, "files", "ff"), exe)
}

func (u Updater) download(ctx context.Context, url, want, path string) error {
	body, err := u.get(ctx, url)
	if err != nil {
		return err
	}
	defer body.Close()
	file, err := os.Create(path)
	if err != nil {
		return err
	}
	defer file.Close()
	hash := sha256.New()
	if _, err := io.Copy(io.MultiWriter(file, hash), body); err != nil {
		return fmt.Errorf("download failed: %w", err)
	}
	if got := hex.EncodeToString(hash.Sum(nil)); got != want {
		return fmt.Errorf("checksum mismatch for %s", url)
	}
	return file.Close()
}

// extract unpacks the regular files of a .tar.gz into dir and returns their
// names.
func extract(archive, dir string) ([]string, error) {
	file, err := os.Open(archive)
	if err != nil {
		return nil, err
	}
	defer file.Close()
	gz, err := gzip.NewReader(file)
	if err != nil {
		return nil, err
	}
	var names []string
	for tr := tar.NewReader(gz); ; {
		header, err := tr.Next()
		if err == io.EOF {
			return names, nil
		}
		if err != nil {
			return nil, err
		}
		if header.Typeflag != tar.TypeReg {
			continue
		}
		if !filepath.IsLocal(header.Name) {
			return nil, fmt.Errorf("unsafe path %q", header.Name)
		}
		name := filepath.Clean(header.Name)
		if err := writeFile(filepath.Join(dir, name), tr, header.FileInfo().Mode().Perm()); err != nil {
			return nil, err
		}
		names = append(names, name)
	}
}

func writeFile(path string, content io.Reader, mode os.FileMode) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	file, err := os.OpenFile(path, os.O_CREATE|os.O_EXCL|os.O_WRONLY, mode)
	if err != nil {
		return err
	}
	defer file.Close()
	if _, err := io.Copy(file, content); err != nil {
		return err
	}
	if err := file.Sync(); err != nil {
		return err
	}
	return file.Close()
}
