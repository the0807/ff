// Package shell prints the functions that connect ff to the user's shell.
//
// A program cannot change the directory of the shell that started it. The
// function passes a temporary file in FF_CD_FILE, ff writes the chosen
// directory there, and the function changes to it.
package shell

import (
	"fmt"
	"strings"
)

// "command" skips the user's aliases, such as rm="rm -i".
const posix = `ff() {
  local tmp dir rc
  tmp="$(command mktemp "${TMPDIR:-/tmp}/ff.XXXXXX")" || return 1
  FF_CD_FILE="$tmp" SELF "$@"
  rc=$?
  dir="$(command cat "$tmp")"
  command rm -f "$tmp"
  if [ -n "$dir" ]; then
    if cd "$dir" 2>/dev/null; then
      echo "📂 Moved to: $(pwd)"
    else
      echo "❌ Error: Failed to change directory to: $dir" >&2
      return 1
    fi
  fi
  return $rc
}
`

const fish = `function ff
    set -l base $TMPDIR
    test -n "$base"; or set base /tmp
    set -l tmp (command mktemp "$base/ff.XXXXXX"); or return 1
    env FF_CD_FILE=$tmp SELF $argv
    set -l rc $status
    set -l dir (command cat $tmp)
    command rm -f $tmp
    if test -n "$dir"
        if cd "$dir" 2>/dev/null
            echo "📂 Moved to: "(pwd)
        else
            echo "❌ Error: Failed to change directory to: $dir" >&2
            return 1
        end
    end
    return $rc
end
`

// Init returns the code that defines the ff function in the named shell.
// self is the path of the ff binary.
func Init(name, self string) (string, error) {
	switch name {
	case "bash", "zsh":
		return strings.Replace(posix, "SELF", quote(name, self), 1), nil
	case "fish":
		return strings.Replace(fish, "SELF", quote(name, self), 1), nil
	}
	return "", fmt.Errorf("unsupported shell: %s", name)
}

// Line returns the line for the shell's config file that loads the function.
// It uses the full path of the binary, which is usually not on PATH.
func Line(name, self string) string {
	if name == "fish" {
		return quote(name, self) + " init fish | source"
	}
	return fmt.Sprintf(`eval "$(%s init %s)"`, quote(name, self), name)
}

func quote(shell, s string) string {
	if shell == "fish" {
		return "'" + strings.NewReplacer(`\`, `\\`, "'", `\'`).Replace(s) + "'"
	}
	return "'" + strings.ReplaceAll(s, "'", `'\''`) + "'"
}
