// Package search lists files and searches their content.
package search

import (
	"bufio"
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"os/exec"
	"strconv"
	"strings"
	"time"
	"unicode"

	"github.com/the0807/ff/internal/tools"
)

// Guide is shown in Grep mode while the query is empty.
const Guide = "Type to search content..."

// Record is one Grep result. The guide is a Record without a File.
type Record struct {
	Line    int
	File    string
	Display string
}

// String joins the fields with tabs. The picker shows only Display, so file
// names may contain any character that Display uses as a separator.
func (r Record) String() string {
	return fmt.Sprintf("%d\t%s\t%s", r.Line, r.File, r.Display)
}

// ParseRecord reverses Record.String.
func ParseRecord(s string) (Record, error) {
	parts := strings.SplitN(s, "\t", 3)
	if len(parts) != 3 {
		return Record{}, fmt.Errorf("invalid search result: %q", s)
	}
	line, err := strconv.Atoi(parts[0])
	if err != nil {
		return Record{}, fmt.Errorf("invalid search result: %q", s)
	}
	return Record{Line: line, File: parts[1], Display: parts[2]}, nil
}

// FindArgs returns the command that lists files and directories.
func FindArgs(t tools.Set) []string {
	if t.Fd != "" {
		return []string{t.Fd, ".", "--type", "f", "--type", "d", "--follow", "--color=never"}
	}
	return []string{"find", ".", "(", "-type", "d", "-name", ".?*", ")", "-prune", "-o", "-print"}
}

// Find calls emit for every file and directory until it returns false.
func Find(ctx context.Context, t tools.Set, emit func(string) bool) error {
	return lines(ctx, FindArgs(t), func(line []byte) bool { return emit(string(line)) })
}

func grepArgs(t tools.Set, query string) []string {
	if t.Rg != "" {
		return []string{t.Rg, "--line-number", "--no-heading", "--color=never", "--smart-case", "--null", "--", query}
	}
	return []string{"grep", "-Rni", "--color=never", "--null", "--", query, "."}
}

// Grep writes a Record line to w for every line that matches query.
func Grep(ctx context.Context, t tools.Set, query string, w io.Writer) error {
	if query == "" {
		_, err := fmt.Fprintln(w, Record{Display: Guide})
		return err
	}
	var writeErr error
	err := lines(ctx, grepArgs(t, query), func(line []byte) bool {
		if record, ok := parseMatch(line); ok {
			_, writeErr = fmt.Fprintln(w, record)
		}
		return writeErr == nil
	})
	return errors.Join(err, writeErr)
}

// parseMatch reads "FILE\0LINE:TEXT" and rejects other output, such as
// messages about binary files.
func parseMatch(line []byte) (Record, bool) {
	file, rest, ok := bytes.Cut(line, []byte{0})
	if !ok {
		return Record{}, false
	}
	number, text, ok := bytes.Cut(rest, []byte{':'})
	if !ok {
		return Record{}, false
	}
	n, err := strconv.Atoi(string(number))
	if err != nil {
		return Record{}, false
	}
	name := strings.TrimPrefix(string(file), "./")
	return Record{Line: n, File: name, Display: fmt.Sprintf("%s|%d: %s", name, n, displayText(text))}, true
}

const maxDisplayText = 200

// displayText makes a matched line safe to show in the list. Tabs would end
// the field, and escape codes in the file would color the list.
func displayText(line []byte) string {
	text := strings.Map(func(r rune) rune {
		if unicode.IsControl(r) {
			return ' '
		}
		return r
	}, strings.ToValidUTF8(string(line), "�"))
	text = strings.TrimSpace(text)
	if runes := []rune(text); len(runes) > maxDisplayText {
		return string(runes[:maxDisplayText]) + "…"
	}
	return text
}

// lines runs a command and calls emit for each output line until it returns
// false. A failing exit code is not an error: search tools use it for "no
// match", and an unfinished regular expression is normal while typing.
func lines(ctx context.Context, args []string, emit func([]byte) bool) error {
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()

	// Stdin stays nil: ripgrep would search a piped stdin instead of the files.
	cmd := exec.CommandContext(ctx, args[0], args[1:]...)
	cmd.WaitDelay = time.Second
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		return err
	}
	if err := cmd.Start(); err != nil {
		return err
	}
	// Killing the command does not close the pipe if a child still holds it.
	stop := context.AfterFunc(ctx, func() { stdout.Close() })
	defer stop()

	reader := bufio.NewReader(stdout)
	for {
		line, err := reader.ReadBytes('\n')
		line = bytes.TrimSuffix(line, []byte{'\n'})
		if len(line) > 0 && !emit(line) {
			break
		}
		if err != nil {
			break
		}
	}
	cancel()
	_ = cmd.Wait()
	return nil
}
