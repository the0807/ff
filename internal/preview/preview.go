// Package preview shows a file or directory in the preview window.
package preview

import (
	"fmt"
	"io"
	"os"
	"os/exec"
	"strconv"

	"github.com/the0807/ff/internal/tools"
)

// Args returns the preview command, or nil if no program can show the path.
// A line above 0 is highlighted when the program supports it. FF_ICONS=1 adds
// icons to directory trees; they are off by default because they need a
// special font.
func Args(t tools.Set, path string, isDir bool, line int) []string {
	path = tools.SafePath(path)
	switch {
	case isDir && t.Eza != "":
		args := []string{t.Eza, "--tree", "--color=always", "--level=2"}
		if icons := os.Getenv("FF_ICONS"); icons != "" && icons != "0" {
			args = append(args, "--icons=always")
		}
		return append(args, path)
	case isDir && t.Tree != "":
		return []string{t.Tree, "-C", "-L", "2", path}
	case isDir:
		return nil
	case t.Bat != "":
		args := []string{t.Bat, "--style=numbers", "--color=always"}
		if line > 0 {
			args = append(args, "--highlight-line", strconv.Itoa(line))
		}
		return append(args, path)
	}
	return []string{"cat", path}
}

// Run writes the preview of path to stdout. An empty path is the Grep guide.
func Run(t tools.Set, path string, line int, stdout, stderr io.Writer) int {
	if path == "" {
		fmt.Fprintln(stdout, "Type to search...")
		return 0
	}
	info, err := os.Stat(path)
	args := Args(t, path, err == nil && info.IsDir(), line)
	if args == nil {
		fmt.Fprintf(stdout, "📂 Directory: %s\n", path)
		return 0
	}
	cmd := exec.Command(args[0], args[1:]...)
	cmd.Stdout, cmd.Stderr = stdout, stderr
	if err := cmd.Run(); err != nil {
		return 1
	}
	return 0
}
