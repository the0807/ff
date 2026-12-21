// Package cli parses arguments and runs ff's commands.
package cli

import (
	"fmt"
	"io"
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
	case (command == "find" || command == "grep" || command == "update") && len(args) == 0,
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
