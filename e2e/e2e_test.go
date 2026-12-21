// Package e2e runs the real binary in a pseudo terminal.
package e2e

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/creack/pty"
)

var binary string

func TestMain(m *testing.M) {
	os.Exit(func() int {
		dir, err := os.MkdirTemp("", "ff-e2e")
		if err != nil {
			panic(err)
		}
		defer os.RemoveAll(dir)
		binary = filepath.Join(dir, "ff")
		build := exec.Command("go", "build", "-o", binary, "..")
		build.Stderr = os.Stderr
		if err := build.Run(); err != nil {
			fmt.Fprintln(os.Stderr, "build failed:", err)
			return 1
		}
		return m.Run()
	}())
}

const (
	tab   = "\t"
	enter = "\r"
	esc   = "\x1b"
	ctrlO = "\x0f"
)

var ansi = regexp.MustCompile(`\x1b\[[0-9;?]*[a-zA-Z]|\x1b[()][A-Z0-9]|\r`)

// term is a program running in a pseudo terminal.
type term struct {
	t    *testing.T
	pty  *os.File
	cmd  *exec.Cmd
	done chan struct{}
	mu   sync.Mutex
	raw  bytes.Buffer
	seen int // output before this offset was already matched by waitFor
}

func start(t *testing.T, dir string, env []string, name string, args ...string) *term {
	t.Helper()
	cmd := exec.Command(name, args...)
	cmd.Dir = dir
	cmd.Env = append(os.Environ(), "TERM=xterm-256color", "PWD="+dir)
	cmd.Env = append(cmd.Env, env...)
	f, err := pty.StartWithSize(cmd, &pty.Winsize{Rows: 40, Cols: 160})
	if err != nil {
		t.Fatal(err)
	}
	tm := &term{t: t, pty: f, cmd: cmd, done: make(chan struct{})}
	go tm.read()
	t.Cleanup(func() {
		_ = cmd.Process.Kill()
		f.Close()
	})
	return tm
}

func (tm *term) read() {
	defer close(tm.done)
	buf := make([]byte, 4096)
	for {
		n, err := tm.pty.Read(buf)
		if n > 0 {
			tm.mu.Lock()
			tm.raw.Write(buf[:n])
			tm.mu.Unlock()
			// fzf asks where the cursor is and waits for the answer.
			for range bytes.Count(buf[:n], []byte("\x1b[6n")) {
				_, _ = io.WriteString(tm.pty, "\x1b[1;1R")
			}
		}
		if err != nil {
			return
		}
	}
}

func (tm *term) text() string {
	tm.mu.Lock()
	defer tm.mu.Unlock()
	return ansi.ReplaceAllString(tm.raw.String(), "")
}

// waitFor waits until s appears after everything matched so far.
func (tm *term) waitFor(s string) {
	tm.t.Helper()
	deadline := time.Now().Add(10 * time.Second)
	for time.Now().Before(deadline) {
		text := tm.text()
		if tm.seen <= len(text) {
			if i := strings.Index(text[tm.seen:], s); i >= 0 {
				tm.seen += i + len(s)
				return
			}
		}
		time.Sleep(10 * time.Millisecond)
	}
	tm.t.Fatalf("%q did not appear in:\n%s", s, tm.text())
}

func (tm *term) send(s string) {
	tm.t.Helper()
	if _, err := io.WriteString(tm.pty, s); err != nil {
		tm.t.Fatal(err)
	}
}

// wait returns the exit code once the program ends.
func (tm *term) wait() int {
	tm.t.Helper()
	ended := make(chan error, 1)
	go func() { ended <- tm.cmd.Wait() }()
	select {
	case err := <-ended:
		select {
		case <-tm.done:
		case <-time.After(time.Second):
		}
		var exit *exec.ExitError
		if err != nil && !errors.As(err, &exit) {
			tm.t.Fatal(err)
		}
		return tm.cmd.ProcessState.ExitCode()
	case <-time.After(10 * time.Second):
		tm.t.Fatalf("still running:\n%s", tm.text())
		return -1
	}
}

// tree creates files, each holding its own name, and returns their directory.
func tree(t *testing.T, files ...string) string {
	t.Helper()
	dir, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	for _, name := range files {
		path := filepath.Join(dir, name)
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(name+"\n"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return dir
}

// script writes an executable shell script and returns a PATH that finds it
// before the system tools.
func script(t *testing.T, name, body string) (path string) {
	t.Helper()
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, name), []byte("#!/bin/sh\n"+body), 0o755); err != nil {
		t.Fatal(err)
	}
	return "PATH=" + dir + ":/usr/bin:/bin"
}

func TestTabRoundTrip(t *testing.T) {
	t.Parallel()
	tm := start(t, tree(t, "a.txt"), nil, binary)
	tm.waitFor("FIND >")
	tm.waitFor("a.txt")
	tm.send(tab)
	tm.waitFor("GREP >")
	tm.waitFor("Type to search content...")
	tm.send(tab)
	tm.waitFor("FIND >")
	tm.waitFor("a.txt")
	tm.send(esc)
	if code := tm.wait(); code != 0 {
		t.Errorf("exit code %d, want 0", code)
	}
}

func TestGrepFindsContent(t *testing.T) {
	t.Parallel()
	tm := start(t, tree(t, "a|b c.txt", "other.txt"), nil, binary, "grep")
	tm.waitFor("Type to search content...")
	tm.send("b c")
	tm.waitFor("a|b c.txt|1")
	tm.send(esc)
	tm.wait()
}

func TestGrepPreviewKeepsSpacesInName(t *testing.T) {
	t.Parallel()
	dir := tree(t, " needle ")
	if err := os.WriteFile(filepath.Join(dir, " needle "), []byte("needle\npreview works\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	tm := start(t, dir, nil, binary, "grep")
	tm.waitFor("Type to search content...")
	tm.send("needle")
	tm.waitFor("preview works")
}

func TestTabWithNoMatches(t *testing.T) {
	t.Parallel()
	tm := start(t, tree(t, "a.txt"), nil, binary)
	tm.waitFor("a.txt")
	tm.send("zzzz")
	tm.waitFor("0/")
	tm.send(tab)
	tm.waitFor("GREP >")
}

func TestTabKeepsQuery(t *testing.T) {
	t.Parallel()
	tm := start(t, tree(t, "needle's.txt", "other.txt"), nil, binary)
	tm.waitFor("other.txt")
	tm.send("needle's")
	tm.waitFor("1/")
	tm.send(tab)
	tm.waitFor("GREP > needle's")
	tm.waitFor("needle's.txt|1: needle's.txt")
	tm.send(tab)
	tm.waitFor("FIND > needle's")
}

func TestCancelWhileLoading(t *testing.T) {
	t.Parallel()
	pidFile := filepath.Join(t.TempDir(), "pid")
	path := script(t, "fd", `echo $$ > "$PID_FILE"
while :; do echo file; sleep 0.05; done
`)
	tm := start(t, tree(t), []string{path, "PID_FILE=" + pidFile}, binary)
	tm.waitFor("file")
	begin := time.Now()
	tm.send(esc)
	tm.wait()
	if took := time.Since(begin); took > 2*time.Second {
		t.Errorf("exit took %v", took)
	}
	pid, err := os.ReadFile(pidFile)
	if err != nil {
		t.Fatal(err)
	}
	if exec.Command("kill", "-0", strings.TrimSpace(string(pid))).Run() == nil {
		t.Error("fd is still running")
	}
}

func TestIgnoresUserFzfOpts(t *testing.T) {
	t.Parallel()
	tm := start(t, tree(t, "a.txt"), []string{"FZF_DEFAULT_OPTS=--bad"}, binary)
	tm.waitFor("FIND >")
}
