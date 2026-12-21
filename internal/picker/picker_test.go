package picker

import (
	"slices"
	"testing"
)

func expectArgs(t *testing.T, got []string, want ...string) {
	t.Helper()
	for _, w := range want {
		if !slices.Contains(got, w) {
			t.Errorf("missing %q in %q", w, got)
		}
	}
}

func TestArgs(t *testing.T) {
	common := []string{
		"--height=60%", "--layout=reverse", "--border", "--info=inline", "--pointer=>", "--marker=✓", "--ansi",
		"--expect=tab,ctrl-o", "--cycle", "--header=TAB: switch | ENTER: cd | CTRL-O: open",
		"--bind=ctrl-u:preview-up,ctrl-d:preview-down", "--with-shell=sh -c", "--preview-window=right:60%", "--print-query", "--query=",
	}
	find := Args(Find, "/bin/ff", "")
	expectArgs(t, find, common...)
	expectArgs(t, find, "--prompt=🔍 FIND > ", "-i", "--preview='/bin/ff' __preview find {}")

	grep := Args(Grep, "/bin/ff", "")
	expectArgs(t, grep, common...)
	expectArgs(t, grep, "--prompt=📝 GREP > ", "--disabled", `--delimiter=\t`, "--with-nth=3",
		"--bind=start:reload:'/bin/ff' __grep {q}",
		"--bind=change:reload:sleep 0.1; '/bin/ff' __grep {q}",
		"--preview='/bin/ff' __preview grep {1} {s2}", "--preview-window=+{1}-5")
}

func TestArgsQuotesSelf(t *testing.T) {
	expectArgs(t, Args(Find, "/it's/ff", "a b"), `--preview='/it'\''s/ff' __preview find {}`, "--query=a b")
}
