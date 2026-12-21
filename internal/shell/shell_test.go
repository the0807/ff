package shell

import (
	"strings"
	"testing"
)

func TestInit(t *testing.T) {
	for _, name := range []string{"bash", "zsh", "fish"} {
		if _, err := Init(name, "/bin/ff"); err != nil {
			t.Errorf("%s: %v", name, err)
		}
	}
	if _, err := Init("tcsh", "/bin/ff"); err == nil {
		t.Error("tcsh: no error")
	}
}

func TestLine(t *testing.T) {
	for name, want := range map[string]string{
		"zsh":  `eval "$('/a b/ff' init zsh)"`,
		"bash": `eval "$('/a b/ff' init bash)"`,
		"fish": `'/a b/ff' init fish | source`,
	} {
		if got := Line(name, "/a b/ff"); got != want {
			t.Errorf("%s: got %s, want %s", name, got, want)
		}
	}
}

func TestInitQuotesSelf(t *testing.T) {
	for name, want := range map[string]string{
		"zsh":  `'/it'\''s \x/ff' "$@"`,
		"fish": `'/it\'s \\x/ff' $argv`,
	} {
		if got, _ := Init(name, `/it's \x/ff`); !strings.Contains(got, want) {
			t.Errorf("%s: missing %q in:\n%s", name, want, got)
		}
	}
}
