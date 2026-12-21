// Package cli parses arguments and runs ff's commands.
package cli

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"runtime"
	"strconv"
	"time"

	"github.com/the0807/ff/internal/action"
	"github.com/the0807/ff/internal/picker"
	"github.com/the0807/ff/internal/preview"
	"github.com/the0807/ff/internal/search"
	"github.com/the0807/ff/internal/shell"
	"github.com/the0807/ff/internal/tools"
	"github.com/the0807/ff/internal/update"
)

const usage = `Usage: ff [find|grep]
       ff init <bash|zsh|fish>
       ff update

Commands:
  find      Search by file name (default)
  grep      Search by file content
  init      Print the shell function that lets ff change directory
  update    Update ff to the latest release

Options:
  -h, --help       Show this help
  -v, --version    Show the version
`

// Run executes ff and returns its exit code.
func Run(args []string, version string, stdout, stderr io.Writer) int {
	command := "find"
	if len(args) > 0 {
		command, args = args[0], args[1:]
	}

	switch {
	case (command == "--version" || command == "-v") && len(args) == 0:
		fmt.Fprintf(stdout, "ff %s\n", version)
		return 0
	case (command == "--help" || command == "-h") && len(args) == 0:
		fmt.Fprint(stdout, usage)
		return 0
	case (command == "find" || command == "grep") && len(args) == 0:
		return browse(picker.Mode(command), stdout, stderr)
	case command == "__grep" && len(args) == 1:
		if err := search.Grep(context.Background(), detect(), args[0], stdout); err != nil {
			return fail(stderr, err)
		}
		return 0
	case command == "__preview" && len(args) == 2 && args[0] == "find":
		return preview.Run(detect(), args[1], 0, stdout, stderr)
	case command == "__preview" && len(args) == 3 && args[0] == "grep":
		line, _ := strconv.Atoi(args[1])
		return preview.Run(detect(), args[2], line, stdout, stderr)
	case command == "init" && len(args) == 1:
		self, err := os.Executable()
		if err != nil {
			return fail(stderr, err)
		}
		code, err := shell.Init(args[0], self)
		if err != nil {
			break
		}
		fmt.Fprint(stdout, code)
		return 0
	case command == "update" && len(args) == 0:
		return runUpdate(version, stdout, stderr)
	}
	fmt.Fprint(stderr, usage)
	return 2
}

// detect finds the tools. The ones shipped with ff are in bin/ next to it.
func detect() tools.Set {
	bin := ""
	if self, err := os.Executable(); err == nil {
		if real, err := filepath.EvalSymlinks(self); err == nil {
			self = real
		}
		bin = filepath.Join(filepath.Dir(self), "bin")
	}
	return tools.Detect(exec.LookPath, bin)
}

func fail(stderr io.Writer, err error) int {
	fmt.Fprintf(stderr, "❌ Error: %v\n", err)
	return 1
}

func runUpdate(version string, stdout, stderr io.Writer) int {
	exe, err := os.Executable()
	if err != nil {
		return fail(stderr, err)
	}
	// Ctrl-C cancels the download, so the temporary file is removed.
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()
	updater := update.Updater{
		BaseURL: update.BaseURL,
		Current: version,
		ExePath: exe,
		GOOS:    runtime.GOOS,
		GOARCH:  runtime.GOARCH,
		Client:  &http.Client{Timeout: 5 * time.Minute},
	}
	if err := updater.Run(ctx, stdout); err != nil {
		return fail(stderr, err)
	}
	return 0
}

// browse shows the picker until the user cancels or chooses something.
func browse(mode picker.Mode, stdout, stderr io.Writer) int {
	self, err := os.Executable()
	if err != nil {
		return fail(stderr, err)
	}
	// An editor started by ff may run ff again. That one must not write to
	// the file of this shell function.
	cdFile := os.Getenv("FF_CD_FILE")
	os.Unsetenv("FF_CD_FILE")

	set := detect()
	query := ""
	for {
		result, err := picker.Pick(context.Background(), mode, self, query, set)
		if err != nil {
			return fail(stderr, err)
		}
		if result.Canceled {
			return 0
		}
		query = result.Query
		if result.Key == "tab" {
			if mode == picker.Find {
				mode = picker.Grep
			} else {
				mode = picker.Find
			}
			continue
		}
		if result.Item == "" {
			return 0
		}
		file, line := result.Item, 0
		if mode == picker.Grep {
			record, err := search.ParseRecord(result.Item)
			if err != nil {
				return fail(stderr, err)
			}
			if record.File == "" {
				continue
			}
			file, line = record.File, record.Line
		}
		if result.Key == "ctrl-o" {
			set, editor := action.ChooseEditor(set, os.Getenv)
			return action.Open(set, editor, file, line, stdout, stderr)
		}
		dir, err := action.TargetDir(file)
		if err != nil {
			return fail(stderr, err)
		}
		return changeDir(dir, cdFile, self, stdout, stderr)
	}
}

// changeDir hands dir to the shell function, or prints it if ff was started
// without the function.
func changeDir(dir, cdFile, self string, stdout, stderr io.Writer) int {
	if cdFile != "" {
		if err := os.WriteFile(cdFile, []byte(dir), 0o600); err != nil {
			return fail(stderr, err)
		}
		return 0
	}
	fmt.Fprintln(stdout, dir)
	name := filepath.Base(os.Getenv("SHELL"))
	if name != "zsh" && name != "fish" {
		name = "bash"
	}
	fmt.Fprintf(stderr, "ℹ️  To change directory with Enter, add this to your shell config:\n  %s\n", shell.Line(name, self))
	return 0
}
