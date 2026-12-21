// Package cli parses arguments and runs ff's commands.
package cli

import (
	"context"
	"fmt"
	"io"
	"os"
	"os/exec"
	"strconv"

	"github.com/the0807/ff/internal/picker"
	"github.com/the0807/ff/internal/preview"
	"github.com/the0807/ff/internal/search"
	"github.com/the0807/ff/internal/tools"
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
	case command == "update" && len(args) == 0,
		command == "init" && len(args) == 1 && isShell(args[0]):
		fmt.Fprintln(stderr, "not implemented")
		return 1
	}
	fmt.Fprint(stderr, usage)
	return 2
}

func isShell(name string) bool {
	return name == "bash" || name == "zsh" || name == "fish"
}

func detect() tools.Set {
	return tools.Detect(exec.LookPath)
}

func fail(stderr io.Writer, err error) int {
	fmt.Fprintf(stderr, "❌ Error: %v\n", err)
	return 1
}

// browse shows the picker until the user cancels or chooses something.
func browse(mode picker.Mode, stdout, stderr io.Writer) int {
	self, err := os.Executable()
	if err != nil {
		return fail(stderr, err)
	}
	set := detect()
	for {
		result, err := picker.Pick(context.Background(), mode, self, set)
		if err != nil {
			return fail(stderr, err)
		}
		if result.Canceled {
			return 0
		}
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
		if mode == picker.Grep {
			record, err := search.ParseRecord(result.Item)
			if err != nil {
				return fail(stderr, err)
			}
			if record.File == "" {
				continue
			}
		}
		fmt.Fprintln(stderr, "not implemented")
		return 1
	}
}
