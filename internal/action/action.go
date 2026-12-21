// Package action opens files and works out where to change directory.
package action

import (
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/the0807/ff/internal/tools"
)

// ChooseEditor applies the user's settings. FF_EDITOR replaces every other
// choice, including VSCode, so the returned Set has no Code then.
func ChooseEditor(t tools.Set, getenv func(string) string) (tools.Set, string) {
	if editor := getenv("FF_EDITOR"); editor != "" {
		t.Code = ""
		return t, editor
	}
	return t, getenv("EDITOR")
}

// EditorArgs returns the command that opens file, at line if it is above 0.
// VSCode comes first, then editor, then vi. editor may include arguments.
func EditorArgs(t tools.Set, editor, file string, line int) []string {
	file = tools.SafePath(file)
	if t.Code != "" {
		if line > 0 {
			return []string{t.Code, "--goto", fmt.Sprintf("%s:%d", file, line)}
		}
		return []string{t.Code, file}
	}
	args := []string{"sh", "-c", editorName(t, editor) + ` "$@"`, "ff"}
	switch {
	case line > 0 && isVSCode(editor):
		return append(args, "--goto", fmt.Sprintf("%s:%d", file, line))
	case line > 0:
		return append(args, "+"+strconv.Itoa(line), file)
	}
	return append(args, file)
}

// isVSCode reports whether editor runs VSCode or a fork of it. They do not
// understand "+LINE" and would open it as a file.
func isVSCode(editor string) bool {
	command, _, _ := strings.Cut(editor, " ")
	switch filepath.Base(command) {
	case "code", "code-insiders", "codium", "cursor", "windsurf":
		return true
	}
	return false
}

func editorName(t tools.Set, editor string) string {
	switch {
	case t.Code != "":
		return "VSCode"
	case editor != "":
		return editor
	}
	return "vi"
}

// Open opens file in the user's editor and returns the exit code.
func Open(t tools.Set, editor, file string, line int, stdout, stderr io.Writer) int {
	if info, err := os.Stat(file); err != nil || info.IsDir() {
		fmt.Fprintf(stderr, "❌ Error: File not found: %s\n", file)
		return 1
	}
	args := EditorArgs(t, editor, file, line)
	cmd := exec.Command(args[0], args[1:]...)
	cmd.Stdin, cmd.Stdout = os.Stdin, stdout
	if t.Code == "" {
		cmd.Stderr = stderr
	}
	if err := cmd.Run(); err != nil {
		fmt.Fprintf(stderr, "❌ Error: Failed to open file with %s\n", editorName(t, editor))
		return 1
	}
	if line > 0 {
		file = fmt.Sprintf("%s:%d", file, line)
	}
	fmt.Fprintf(stdout, "📄 Opened: %s\n", file)
	return 0
}

// TargetDir returns the absolute path of a directory, or of the directory
// that holds a file.
func TargetDir(path string) (string, error) {
	info, err := os.Stat(path)
	if err != nil {
		return "", fmt.Errorf("Invalid selection: %s\n   Path does not exist or is not accessible", path)
	}
	if !info.IsDir() {
		path = filepath.Dir(path)
	}
	return filepath.Abs(path)
}
