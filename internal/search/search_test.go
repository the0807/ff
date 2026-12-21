package search

import (
	"bytes"
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/the0807/ff/internal/tools"
)

// inDir moves the test into a new directory holding the given files.
func inDir(t *testing.T, files map[string]string) {
	t.Helper()
	dir := t.TempDir()
	for name, content := range files {
		path := filepath.Join(dir, name)
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	t.Chdir(dir)
}

func grep(t *testing.T, set tools.Set, query string) []Record {
	t.Helper()
	var out bytes.Buffer
	if err := Grep(context.Background(), set, query, &out); err != nil {
		t.Fatalf("Grep(%q): %v", query, err)
	}
	var records []Record
	for _, line := range strings.Split(strings.TrimSuffix(out.String(), "\n"), "\n") {
		if line == "" {
			continue
		}
		r, err := ParseRecord(line)
		if err != nil {
			t.Fatal(err)
		}
		records = append(records, r)
	}
	return records
}

// eachBackend runs the test with ripgrep and with plain grep.
func eachBackend(t *testing.T, test func(t *testing.T, set tools.Set)) {
	t.Run("rg", func(t *testing.T) {
		if _, err := exec.LookPath("rg"); err != nil {
			t.Skip("rg is not installed")
		}
		test(t, tools.Set{Rg: "rg"})
	})
	t.Run("grep", func(t *testing.T) { test(t, tools.Set{}) })
}

func TestFindArgs(t *testing.T) {
	want := []string{"fdfind", ".", "--type", "f", "--type", "d", "--follow", "--color=never"}
	if got := FindArgs(tools.Set{Fd: "fdfind"}); !reflect.DeepEqual(got, want) {
		t.Errorf("fd: got %q", got)
	}
	want = []string{"find", ".", "(", "-type", "d", "-name", ".?*", ")", "-prune", "-o", "-print"}
	if got := FindArgs(tools.Set{}); !reflect.DeepEqual(got, want) {
		t.Errorf("find: got %q", got)
	}
}

func TestFindFallbackSkipsHidden(t *testing.T) {
	inDir(t, map[string]string{".hid/h": "", "sub/a.txt": ""})
	var got []string
	err := Find(context.Background(), tools.Set{}, func(s string) bool { got = append(got, s); return true })
	if err != nil {
		t.Fatal(err)
	}
	slices.Sort(got)
	if want := []string{".", "./sub", "./sub/a.txt"}; !reflect.DeepEqual(got, want) {
		t.Errorf("got %q, want %q", got, want)
	}
}

func TestFindStopsWhenEmitReturnsFalse(t *testing.T) {
	inDir(t, map[string]string{"a": "", "b": "", "c": ""})
	count := 0
	if err := Find(context.Background(), tools.Set{}, func(string) bool { count++; return false }); err != nil {
		t.Fatal(err)
	}
	if count != 1 {
		t.Errorf("emit was called %d times, want 1", count)
	}
}

func TestRecordRoundTrip(t *testing.T) {
	for _, file := range []string{"a b.txt", "a|b.txt", "it's.txt", "한글.txt"} {
		want := Record{Line: 7, File: file, Display: file + "|7\tx"}
		got, err := ParseRecord(want.String())
		if err != nil || got != want {
			t.Errorf("got %+v, %v; want %+v", got, err, want)
		}
	}
	for _, bad := range []string{"", "x\ty\tz", "1\ty"} {
		if _, err := ParseRecord(bad); err == nil {
			t.Errorf("ParseRecord(%q) succeeded", bad)
		}
	}
}

func TestGrep(t *testing.T) {
	eachBackend(t, func(t *testing.T, set tools.Set) {
		inDir(t, map[string]string{"a|b.txt": "one\nneedle: 3\n", "other.txt": "nothing\n"})
		want := []Record{{Line: 2, File: "a|b.txt", Display: "a|b.txt|2: needle: 3"}}
		if got := grep(t, set, "needle"); !reflect.DeepEqual(got, want) {
			t.Errorf("got %+v, want %+v", got, want)
		}
	})
}

func TestGrepDisplay(t *testing.T) {
	eachBackend(t, func(t *testing.T, set tools.Set) {
		inDir(t, map[string]string{
			"a.go":     "\n\t func\tmain() {\r\n",
			"color.go": "\x1b[31mred main\n",
			"long.go":  "main" + strings.Repeat("가", 300) + "\n",
		})
		got := map[string]string{}
		for _, r := range grep(t, set, "main") {
			got[r.File] = r.Display
		}
		want := map[string]string{
			"a.go":     "a.go|2: func main() {",
			"color.go": "color.go|1: [31mred main",
			"long.go":  "long.go|1: main" + strings.Repeat("가", 196) + "…",
		}
		if !reflect.DeepEqual(got, want) {
			t.Errorf("got %q, want %q", got, want)
		}
	})
}

func TestGrepEmptyQuery(t *testing.T) {
	var out bytes.Buffer
	if err := Grep(context.Background(), tools.Set{}, "", &out); err != nil {
		t.Fatal(err)
	}
	if want := "0\t\tType to search content...\n"; out.String() != want {
		t.Errorf("got %q, want %q", out.String(), want)
	}
}

func TestGrepOddInput(t *testing.T) {
	eachBackend(t, func(t *testing.T, set tools.Set) {
		inDir(t, map[string]string{"a.txt": "x -foo\n", "long.txt": strings.Repeat("y", 200_000) + "target\n"})
		for query, want := range map[string]int{"-foo": 1, "absent": 0, "[": 0, "target": 1} {
			if got := grep(t, set, query); len(got) != want {
				t.Errorf("%q: got %d records, want %d", query, len(got), want)
			}
		}
	})
}
