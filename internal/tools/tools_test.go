package tools

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
)

func lookFor(names ...string) func(string) (string, error) {
	return func(name string) (string, error) {
		for _, n := range names {
			if n == name {
				return "/bin/" + n, nil
			}
		}
		return "", errors.New("not found")
	}
}

func TestDetect(t *testing.T) {
	cases := []struct {
		name  string
		found []string
		want  Set
	}{
		{"none", nil, Set{}},
		{"debian names", []string{"fdfind", "batcat"}, Set{Fd: "fdfind", Bat: "batcat"}},
		{"both names", []string{"fd", "fdfind", "bat", "batcat"}, Set{Fd: "fd", Bat: "batcat"}},
		{"rest", []string{"bat", "rg", "eza", "tree", "code"}, Set{Bat: "bat", Rg: "rg", Eza: "eza", Tree: "tree", Code: "code"}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if got := Detect(lookFor(c.found...), t.TempDir()); got != c.want {
				t.Errorf("got %+v, want %+v", got, c.want)
			}
		})
	}
}

func TestDetectBundled(t *testing.T) {
	bin := t.TempDir()
	for _, name := range []string{"fd", "rg", "bat", "eza"} {
		if err := os.WriteFile(filepath.Join(bin, name), nil, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	want := Set{Fd: bin + "/fd", Rg: bin + "/rg", Bat: bin + "/bat", Eza: bin + "/eza"}
	if got := Detect(lookFor(), bin); got != want {
		t.Errorf("nothing installed: got %+v, want %+v", got, want)
	}
	// Installed tools win, also under their Debian names.
	want = Set{Fd: "fdfind", Rg: "rg", Bat: "batcat", Eza: bin + "/eza"}
	if got := Detect(lookFor("fdfind", "rg", "batcat"), bin); got != want {
		t.Errorf("some installed: got %+v, want %+v", got, want)
	}
}

func TestSafePath(t *testing.T) {
	for in, want := range map[string]string{"-a": "./-a", "a b": "a b", "/x/-a": "/x/-a"} {
		if got := SafePath(in); got != want {
			t.Errorf("SafePath(%q) = %q, want %q", in, got, want)
		}
	}
}
