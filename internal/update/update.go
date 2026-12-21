// Package update replaces the running binary with the latest release.
package update

import (
	"bufio"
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
	name := fmt.Sprintf("ff_%s_%s", u.GOOS, u.GOARCH)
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

// replace downloads url next to the binary and then renames it, so the
// binary is always either the complete old one or the complete new one.
func (u Updater) replace(ctx context.Context, url, want string) error {
	exe, err := filepath.EvalSymlinks(u.ExePath)
	if err != nil {
		return err
	}
	body, err := u.get(ctx, url)
	if err != nil {
		return err
	}
	defer body.Close()

	tmp, err := os.CreateTemp(filepath.Dir(exe), ".ff-update-*")
	if err != nil {
		return err
	}
	defer os.Remove(tmp.Name()) // fails harmlessly after the rename
	defer tmp.Close()

	hash := sha256.New()
	if _, err := io.Copy(io.MultiWriter(tmp, hash), body); err != nil {
		return fmt.Errorf("download failed: %w", err)
	}
	if got := hex.EncodeToString(hash.Sum(nil)); got != want {
		return fmt.Errorf("checksum mismatch for %s", url)
	}
	if err := tmp.Chmod(0o755); err != nil {
		return err
	}
	if err := tmp.Sync(); err != nil {
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	return os.Rename(tmp.Name(), exe)
}
