package preview

import (
	"bytes"
	"os"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/the0807/ff/internal/tools"
)

func TestArgs(t *testing.T) {
	all := tools.Set{Bat: "batcat", Eza: "eza", Tree: "tree"}
	cases := []struct {
		name  string
		set   tools.Set
		path  string
		isDir bool
		line  int
		want  string
	}{
		{"eza", all, "d", true, 0, "eza --tree --color=always --level=2 d"},
		{"tree", tools.Set{Tree: "tree"}, "d", true, 0, "tree -C -L 2 d"},
		{"no tree tool", tools.Set{}, "d", true, 0, ""},
		{"bat", all, "f", false, 0, "batcat --style=numbers --color=always f"},
		{"bat line", all, "f", false, 7, "batcat --style=numbers --color=always --highlight-line 7 f"},
		{"cat", tools.Set{}, "f", false, 0, "cat f"},
		{"cat ignores line", tools.Set{}, "f", false, 7, "cat f"},
		{"leading dash", tools.Set{}, "-a", false, 0, "cat ./-a"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if got := Args(c.set, c.path, c.isDir, c.line); !reflect.DeepEqual(got, strings.Fields(c.want)) &&
				!(got == nil && c.want == "") {
				t.Errorf("got %q, want %q", got, c.want)
			}
		})
	}
}

func TestIcons(t *testing.T) {
	set := tools.Set{Eza: "eza"}
	for value, want := range map[string]bool{"": false, "0": false, "1": true} {
		t.Setenv("FF_ICONS", value)
		got := slices.Contains(Args(set, "d", true, 0), "--icons=always")
		if got != want {
			t.Errorf("FF_ICONS=%q: icons %v, want %v", value, got, want)
		}
	}
}

func TestRun(t *testing.T) {
	t.Chdir(t.TempDir())
	if err := os.Mkdir("dir", 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile("a b'c.txt", []byte("hello\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	for path, want := range map[string]string{
		"dir":       "📂 Directory: dir\n",
		"":          "Type to search...\n",
		"a b'c.txt": "hello\n",
	} {
		var out, errOut bytes.Buffer
		if code := Run(tools.Set{}, path, 3, &out, &errOut); code != 0 || out.String() != want {
			t.Errorf("%q: code %d, stdout %q, stderr %q", path, code, out.String(), errOut.String())
		}
	}
}
