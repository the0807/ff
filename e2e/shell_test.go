package e2e

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// shells maps each shell to the arguments that skip its config, and to code
// that loads ff, runs it with ARGS and reports the result.
var shells = map[string]struct {
	args []string
	code string
}{
	"bash": {[]string{"--norc", "--noprofile", "-c"}, `eval "$("$FF" init bash)"; ff ARGS; echo "rc=$? pwd=[$PWD]"`},
	"zsh":  {[]string{"-f", "-c"}, `eval "$("$FF" init zsh)"; ff ARGS; echo "rc=$? pwd=[$PWD]"`},
	"fish": {[]string{"--no-config", "-c"}, `"$FF" init fish | source; ff ARGS; echo "rc=$status pwd=[$PWD]"`},
}

// inShell runs ff through its shell function. After the test it checks that
// no temporary file is left.
func inShell(t *testing.T, shell, dir, args string, env ...string) *term {
	t.Helper()
	path, err := exec.LookPath(shell)
	if err != nil {
		if os.Getenv("FF_REQUIRE_SHELLS") == "1" {
			t.Fatal(err)
		}
		t.Skip(shell + " is not installed")
	}
	tmp := t.TempDir()
	t.Cleanup(func() {
		if left, _ := filepath.Glob(filepath.Join(tmp, "ff.*")); len(left) > 0 {
			t.Errorf("temporary files left: %q", left)
		}
	})
	s := shells[shell]
	code := strings.Replace(s.code, "ARGS", args, 1)
	return start(t, dir, append(env, "FF="+binary, "TMPDIR="+tmp), path, append(s.args, code)...)
}

func eachShell(t *testing.T, test func(t *testing.T, shell string)) {
	t.Parallel()
	for shell := range shells {
		t.Run(shell, func(t *testing.T) {
			t.Parallel()
			test(t, shell)
		})
	}
}

func TestShellEnter(t *testing.T) {
	eachShell(t, func(t *testing.T, shell string) {
		dir := tree(t, "sub dir/한글.txt")
		tm := inShell(t, shell, dir, "")
		tm.waitFor("FIND >")
		tm.send("txt")
		tm.waitFor("1/")
		tm.send(enter)
		tm.waitFor("📂 Moved to: " + dir + "/sub dir")
		tm.waitFor("rc=0 pwd=[" + dir + "/sub dir]")
		tm.wait()
	})
}

func TestShellCancel(t *testing.T) {
	eachShell(t, func(t *testing.T, shell string) {
		dir := tree(t, "sub/a.txt")
		tm := inShell(t, shell, dir, "")
		tm.waitFor("a.txt")
		tm.send(esc)
		tm.waitFor("rc=0 pwd=[" + dir + "]")
		tm.wait()
		if strings.Contains(tm.text(), "Moved to") {
			t.Error("ff moved after cancel")
		}
	})
}

func TestShellStatus(t *testing.T) {
	eachShell(t, func(t *testing.T, shell string) {
		tm := inShell(t, shell, tree(t), "abc")
		tm.waitFor("Usage: ff")
		tm.waitFor("rc=2 ")
		tm.wait()
	})
}

func TestGrepOpensEditorAtLine(t *testing.T) {
	t.Parallel()
	path := script(t, "myeditor", `echo "editor args=[$*] cd_file=[$FF_CD_FILE]"`)
	tm := inShell(t, "bash", tree(t, "a|b c.txt"), "grep", path, "EDITOR=myeditor -x")
	tm.waitFor("Type to search content...")
	tm.send("b c")
	tm.waitFor("a|b c.txt|1")
	tm.send(ctrlO)
	tm.waitFor("editor args=[-x +1 a|b c.txt] cd_file=[]")
	tm.waitFor("📄 Opened: a|b c.txt:1")
	tm.waitFor("rc=0 ")
	tm.wait()
}

func TestGuideIsNotSelectable(t *testing.T) {
	t.Parallel()
	tm := start(t, tree(t, "a.txt"), nil, binary, "grep")
	tm.waitFor("Type to search content...")
	tm.send(enter)
	tm.waitFor("GREP >")
	tm.waitFor("Type to search content...")
	tm.send(esc)
	if code := tm.wait(); code != 0 {
		t.Errorf("exit code %d, want 0", code)
	}
}

func TestBareEnter(t *testing.T) {
	t.Parallel()
	dir := tree(t, "sub/a.txt")
	out := filepath.Join(t.TempDir(), "out")
	tm := start(t, dir, []string{"FF=" + binary, "OUT=" + out, "SHELL=/bin/zsh"}, "sh", "-c", `"$FF" > "$OUT"`)
	tm.waitFor("FIND >")
	tm.send("txt")
	tm.waitFor("1/")
	tm.send(enter)
	tm.waitFor(`eval "$('` + binary + `' init zsh)"`)
	if code := tm.wait(); code != 0 {
		t.Errorf("exit code %d, want 0", code)
	}
	got, err := os.ReadFile(out)
	if err != nil || string(got) != dir+"/sub\n" {
		t.Errorf("stdout %q, %v; want %q", got, err, dir+"/sub\n")
	}
}
