package cli

import (
	"bytes"
	"strings"
	"testing"
)

func run(args ...string) (code int, stdout, stderr string) {
	var out, err bytes.Buffer
	code = Run(args, "v1.2.3", &out, &err)
	return code, out.String(), err.String()
}

func TestVersion(t *testing.T) {
	code, out, _ := run("--version")
	if code != 0 || out != "ff v1.2.3\n" {
		t.Errorf("code %d, stdout %q", code, out)
	}
}

func TestHelpHidesInternalCommands(t *testing.T) {
	code, out, _ := run("--help")
	if code != 0 || !strings.Contains(out, "Usage: ff") || strings.Contains(out, "__") {
		t.Errorf("code %d, stdout %q", code, out)
	}
}

func TestInvalidArgs(t *testing.T) {
	for _, args := range [][]string{{"abc"}, {"find", "extra"}, {"init"}, {"init", "tcsh"}} {
		code, out, err := run(args...)
		if code != 2 || out != "" || !strings.Contains(err, "Usage: ff") {
			t.Errorf("%v: code %d, stdout %q, stderr %q", args, code, out, err)
		}
	}
}
