package action

import (
	"bytes"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/the0807/ff/internal/tools"
)

func TestEditorArgs(t *testing.T) {
	code := tools.Set{Code: "code"}
	cases := []struct {
		name   string
		set    tools.Set
		editor string
		file   string
		line   int
		want   []string
	}{
		{"code line", code, "vim", "a b", 12, []string{"code", "--goto", "a b:12"}},
		{"code file", code, "vim", "a b", 0, []string{"code", "a b"}},
		{"editor line", tools.Set{}, "nvim -p", "a b", 12, []string{"sh", "-c", `nvim -p "$@"`, "ff", "+12", "a b"}},
		{"editor file", tools.Set{}, "nvim", "a b", 0, []string{"sh", "-c", `nvim "$@"`, "ff", "a b"}},
		{"VSCode as editor", tools.Set{}, "code --wait", "a b", 12, []string{"sh", "-c", `code --wait "$@"`, "ff", "--goto", "a b:12"}},
		{"VSCode fork", tools.Set{}, "/opt/bin/cursor", "a", 12, []string{"sh", "-c", `/opt/bin/cursor "$@"`, "ff", "--goto", "a:12"}},
		{"VSCode as editor, no line", tools.Set{}, "code", "a", 0, []string{"sh", "-c", `code "$@"`, "ff", "a"}},
		{"default", tools.Set{}, "", "-a", 0, []string{"sh", "-c", `vi "$@"`, "ff", "./-a"}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if got := EditorArgs(c.set, c.editor, c.file, c.line); !reflect.DeepEqual(got, c.want) {
				t.Errorf("got %q, want %q", got, c.want)
			}
		})
	}
}

func TestFFEditor(t *testing.T) {
	code := tools.Set{Code: "code", Rg: "rg"}
	cases := []struct {
		name       string
		env        map[string]string
		wantSet    tools.Set
		wantEditor string
	}{
		{"FF_EDITOR wins", map[string]string{"FF_EDITOR": "nvim", "EDITOR": "vim"}, tools.Set{Rg: "rg"}, "nvim"},
		{"without it", map[string]string{"EDITOR": "vim"}, code, "vim"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			set, editor := ChooseEditor(code, func(name string) string { return c.env[name] })
			if set != c.wantSet || editor != c.wantEditor {
				t.Errorf("got %+v, %q", set, editor)
			}
		})
	}
}

func TestOpen(t *testing.T) {
	t.Chdir(t.TempDir())
	if err := os.WriteFile("a b", nil, 0o644); err != nil {
		t.Fatal(err)
	}
	cases := []struct {
		name, editor, file string
		line, code         int
		stdout, stderr     string
	}{
		{"ok", "true", "a b", 3, 0, "📄 Opened: a b:3\n", ""},
		{"no line", "true", "a b", 0, 0, "📄 Opened: a b\n", ""},
		{"editor fails", "false", "a b", 0, 1, "", "❌ Error: Failed to open file with false\n"},
		{"missing", "true", "gone", 0, 1, "", "❌ Error: File not found: gone\n"},
		{"directory", "true", ".", 0, 1, "", "❌ Error: File not found: .\n"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			var out, errOut bytes.Buffer
			code := Open(tools.Set{}, c.editor, c.file, c.line, &out, &errOut)
			if code != c.code || out.String() != c.stdout || errOut.String() != c.stderr {
				t.Errorf("code %d, stdout %q, stderr %q", code, out.String(), errOut.String())
			}
		})
	}
}

func TestTargetDir(t *testing.T) {
	dir, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	t.Chdir(dir)
	sub := filepath.Join(dir, "sub dir")
	if err := os.Mkdir(sub, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(sub, "f"), nil, 0o644); err != nil {
		t.Fatal(err)
	}
	for path, want := range map[string]string{"sub dir": sub, "./sub dir/f": sub, "sub dir/": sub, ".": dir} {
		if got, err := TargetDir(path); err != nil || got != want {
			t.Errorf("%q: got %q, %v; want %q", path, got, err, want)
		}
	}
	if _, err := TargetDir("gone"); err == nil || !strings.Contains(err.Error(), "gone") {
		t.Errorf("missing path: got error %v", err)
	}
}
