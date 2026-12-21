// Package picker shows the interactive list with an embedded fzf.
package picker

import (
	"context"
	"fmt"
	"strings"

	fzf "github.com/junegunn/fzf/src"

	"github.com/the0807/ff/internal/search"
	"github.com/the0807/ff/internal/tools"
)

// Mode selects what the picker searches.
type Mode string

const (
	Find Mode = "find"
	Grep Mode = "grep"
)

// Result is what the user chose. Item is empty when nothing matched.
type Result struct {
	Query    string
	Key      string // "", "tab" or "ctrl-o"; "" means Enter
	Item     string
	Canceled bool
}

// Args returns the fzf options for a mode. fzf runs self, the path of this
// binary, to search content and to show previews. query is typed in advance.
func Args(mode Mode, self, query string) []string {
	self = "'" + strings.ReplaceAll(self, "'", `'\''`) + "'"
	args := []string{
		"--height=60%",
		"--layout=reverse",
		"--border",
		"--info=inline",
		"--pointer=>",
		"--marker=✓",
		"--ansi",
		"--expect=tab,ctrl-o",
		"--cycle",
		"--header=TAB: switch | ENTER: cd | CTRL-O: open",
		"--bind=ctrl-u:preview-up,ctrl-d:preview-down",
		"--with-shell=sh -c",
		"--preview-window=right:60%",
		"--print-query",
		"--query=" + query,
	}
	if mode == Grep {
		return append(args,
			"--prompt=📝 GREP > ",
			"--disabled",
			`--delimiter=\t`,
			"--with-nth=3",
			"--bind=start:reload:"+self+" __grep {q}",
			"--bind=change:reload:sleep 0.1; "+self+" __grep {q}",
			"--preview="+self+" __preview grep {1} {s2}",
			"--preview-window=+{1}-5",
		)
	}
	return append(args,
		"--prompt=🔍 FIND > ",
		"-i",
		"--preview="+self+" __preview find {}",
	)
}

// Pick shows the list and waits for the user's choice.
func Pick(ctx context.Context, mode Mode, self, query string, t tools.Set) (Result, error) {
	options, err := fzf.ParseOptions(false, Args(mode, self, query))
	if err != nil {
		return Result{}, err
	}
	var output []string
	options.Printer = func(s string) { output = append(output, s) }

	ctx, cancel := context.WithCancel(ctx)
	loaded := make(chan error, 1)
	if mode == Find {
		input := make(chan string)
		options.Input = input
		go func() {
			defer close(input)
			loaded <- find(ctx, t, input)
		}()
	} else {
		// fzf runs the start:reload command itself, but only without Input.
		loaded <- nil
	}

	code, err := fzf.Run(options)
	cancel()
	loadErr := <-loaded

	switch code {
	case fzf.ExitOk, fzf.ExitNoMatch:
		if loadErr != nil {
			return Result{}, loadErr
		}
		var result Result
		for i, field := range []*string{&result.Query, &result.Key, &result.Item} {
			if i < len(output) {
				*field = output[i]
			}
		}
		return result, nil
	case fzf.ExitInterrupt:
		return Result{Canceled: true}, nil
	}
	if err == nil {
		err = fmt.Errorf("fzf failed with exit code %d", code)
	}
	return Result{}, err
}

func find(ctx context.Context, t tools.Set, input chan<- string) error {
	return search.Find(ctx, t, func(s string) bool {
		select {
		case input <- s:
			return true
		case <-ctx.Done():
			return false
		}
	})
}
